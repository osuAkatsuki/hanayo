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

// Every email costs money, and people can enter somebody else's address.
const (
	dailyPerAccountAndKind = 3
	dailyInTotal           = 1000
)

var ErrTooMany = errors.New("too many emails were sent today")

type Kind string

const (
	PasswordReset Kind = "password_reset"
	EmailChanged  Kind = "email_changed"
	DataExported  Kind = "data_exported"
)

// Send returns ErrTooMany if a limit is reached.
func Send(kind Kind, userID int, address string, subject string, html string) error {
	sent, err := limits.Count(fmt.Sprintf("hanayo:emails:%s:%d", kind, userID), 24*time.Hour)
	if err != nil {
		return err
	}
	if sent > dailyPerAccountAndKind {
		return ErrTooMany
	}

	total, err := limits.Count("hanayo:emails:total", 24*time.Hour)
	if err != nil {
		return err
	}
	if total > dailyInTotal {
		slog.Error("The website's daily email limit is reached", "kind", kind, "limit", dailyInTotal)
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
			slog.Error("Failed to send a notice", "kind", kind, "user_id", userID, "error", err.Error())
		}
	}()
}
