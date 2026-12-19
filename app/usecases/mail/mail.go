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

// Every email costs money, and people can enter somebody else's address.
const dailyPerKind = 100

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

// Permit allows sending one email.
type Permit struct {
	kind   Kind
	userID int
}

// Reserve returns ErrTooMany if a limit is reached. Ask for the permit before doing
// what the email is about: if the owner of an account couldn't be told about a
// change, it must not happen.
func Reserve(kind Kind, userID int) (Permit, error) {
	sent, err := limits.Count(fmt.Sprintf("hanayo:emails:%s:%d", kind.name, userID), kind.window)
	if err != nil {
		return Permit{}, err
	}
	if sent > kind.perAccount {
		return Permit{}, ErrTooMany
	}

	total, err := limits.Count("hanayo:emails:"+kind.name+":total", 24*time.Hour)
	if err != nil {
		return Permit{}, err
	}
	if total > dailyPerKind {
		slog.Error("The daily limit for a kind of email is reached", "kind", kind.name, "limit", dailyPerKind)
		return Permit{}, ErrTooMany
	}
	return Permit{kind, userID}, nil
}

func (p Permit) Send(address string, subject string, html string) error {
	message := mailgun.NewMessage(
		"Akatsuki <"+settingsState.GetSettings().MAILGUN_FROM+">", subject, html, address)
	message.SetHtml(html)
	_, _, err := services.MG.Send(message)
	return err
}

// SendInBackground doesn't wait for the email. If sending fails, it's only logged.
func (p Permit) SendInBackground(address string, subject string, html string) {
	go func() {
		if err := p.Send(address, subject, html); err != nil {
			slog.Error("Failed to send an email", "kind", p.kind.name, "user_id", p.userID, "error", err.Error())
		}
	}()
}
