// Package mail sends all of the website's emails, so that their number is limited.
package mail

import (
	"errors"
	"fmt"
	"time"

	"golang.org/x/exp/slog"
	"gopkg.in/mailgun/mailgun-go.v1"

	"github.com/osuAkatsuki/hanayo/app/states/services"
	settingsState "github.com/osuAkatsuki/hanayo/app/states/settings"
	"github.com/osuAkatsuki/hanayo/app/usecases/limits"
)

// PasswordResetWindow is also how long the link in such an email works. So while a
// player gets no new emails, the last link they got still works.
const PasswordResetWindow = 30 * time.Minute

// Every email costs money, and people can enter somebody else's address. The kinds
// are limited separately, so that nobody can use up the notices to an owner by
// requesting password resets.
const dailyPerKind = 1000

type Kind struct {
	name       string
	perAccount int64
	window     time.Duration
}

var (
	PasswordReset = Kind{"password_reset", 3, PasswordResetWindow}
	EmailChanged  = Kind{"email_changed", 3, 24 * time.Hour}
	DataExported  = Kind{"data_exported", 3, 24 * time.Hour}
)

var ErrTooMany = errors.New("too many emails were sent")

// Send returns ErrTooMany if a limit is reached.
func Send(kind Kind, userID int, address string, subject string, html string) error {
	sent, err := limits.Count(fmt.Sprintf("hanayo:emails:%s:%d", kind.name, userID), kind.window)
	if err != nil {
		return err
	}
	if sent > kind.perAccount {
		return ErrTooMany
	}

	total, err := limits.Count("hanayo:emails:"+kind.name+":total", 24*time.Hour)
	if err != nil {
		return err
	}
	if total > dailyPerKind {
		slog.Error("The daily limit for a kind of email is reached", "kind", kind.name, "limit", dailyPerKind)
		return ErrTooMany
	}

	message := mailgun.NewMessage(
		"Akatsuki <"+settingsState.GetSettings().MAILGUN_FROM+">", subject, html, address)
	message.SetHtml(html)
	_, _, err = services.MG.Send(message)
	return err
}

// Notify sends an email without waiting for it. If that fails, it's only logged.
func Notify(kind Kind, userID int, address string, subject string, html string) {
	go func() {
		if err := Send(kind, userID, address, subject, html); err != nil {
			slog.Error("Failed to send a notice", "kind", kind.name, "user_id", userID, "error", err.Error())
		}
	}()
}
