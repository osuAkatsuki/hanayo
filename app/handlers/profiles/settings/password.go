package settings

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"golang.org/x/exp/slog"

	"github.com/gin-gonic/gin"
	"github.com/osuAkatsuki/akatsuki-api/common"
	msg "github.com/osuAkatsuki/hanayo/app/models/messages"
	"github.com/osuAkatsuki/hanayo/app/sessions"
	"github.com/osuAkatsuki/hanayo/app/states/services"
	settingsState "github.com/osuAkatsuki/hanayo/app/states/settings"
	au "github.com/osuAkatsuki/hanayo/app/usecases/auth"
	"github.com/osuAkatsuki/hanayo/app/usecases/auth/cryptography"
	"github.com/osuAkatsuki/hanayo/app/usecases/limits"
	lu "github.com/osuAkatsuki/hanayo/app/usecases/localisation"
	"github.com/osuAkatsuki/hanayo/app/usecases/mail"
	tu "github.com/osuAkatsuki/hanayo/app/usecases/templates"
	uu "github.com/osuAkatsuki/hanayo/app/usecases/user"
)

const emailChangesPerDay = 3

func ChangePasswordPageHandler(c *gin.Context) {
	ctx := sessions.GetContext(c)
	if ctx.User.ID == 0 {
		tu.Resp403(c)
		return
	}
	s, err := services.QB.QueryRow("SELECT email FROM users WHERE id = ?", ctx.User.ID)
	if err != nil {
		c.Error(err)
		slog.ErrorContext(c, err.Error())
	}
	tu.Simple(c, tu.GetSimpleByFilename("settings/password.html"), nil, map[string]interface{}{
		"email": s["email"],
	})
}

func ChangePasswordSubmitHandler(c *gin.Context) {
	var messages []msg.Message
	ctx := sessions.GetContext(c)
	if ctx.User.ID == 0 {
		tu.Resp403(c)
		return
	}
	defer func() {
		s, err := services.QB.QueryRow("SELECT email FROM users WHERE id = ?", ctx.User.ID)
		if err != nil {
			c.Error(err)
			slog.ErrorContext(c, err.Error())
		}
		tu.Simple(c, tu.GetSimpleByFilename("settings/password.html"), messages, map[string]interface{}{
			"email": s["email"],
		})
	}()

	if ok, _ := services.CSRF.Validate(ctx.User.ID, c.PostForm("csrf")); !ok {
		sessions.AddMessage(c, msg.ErrorMessage{lu.T(c, "Your session has expired. Please try redoing what you were trying to do.")})
		return
	}

	if allowed, err := limits.AllowPasswordCheck(ctx.User.ID); err != nil {
		c.Error(err)
		messages = append(messages, msg.ErrorMessage{lu.T(c, "Could not save your settings.")})
		return
	} else if !allowed {
		messages = append(messages, msg.ErrorMessage{lu.T(c, "You've tried this too often. Please try again in an hour.")})
		return
	}

	var password string
	services.DB.Get(&password, "SELECT password_md5 FROM users WHERE id = ? LIMIT 1", ctx.User.ID)

	if err := au.CompareHashPasswords(
		password,
		c.PostForm("currentpassword"),
	); err != nil {
		messages = append(messages, msg.ErrorMessage{lu.T(c, "Wrong password.")})
		return
	}

	uq := new(common.UpdateQuery)

	email := strings.ToLower(c.PostForm("email"))

	var currentEmail string
	services.DB.Get(&currentEmail, "SELECT email FROM users WHERE id = ?", ctx.User.ID)

	emailChanged := email != "" && email != currentEmail
	if emailChanged {
		if services.DB.QueryRow("SELECT 1 FROM users WHERE email = ?", email).
			Scan(new(int)) != sql.ErrNoRows {
			messages = append(messages, msg.ErrorMessage{lu.T(c, "This email is already in use!")})
			return
		}

		if !uu.ValidateEmail(email) {
			messages = append(messages, msg.ErrorMessage{lu.T(c, "Please use a valid email address.")})
			return
		}

		changes, err := limits.Count(fmt.Sprintf("hanayo:email_changes:%d", ctx.User.ID), 24*time.Hour)
		if err != nil {
			c.Error(err)
			messages = append(messages, msg.ErrorMessage{lu.T(c, "Could not save your settings.")})
			return
		}
		if changes > emailChangesPerDay {
			messages = append(messages, msg.ErrorMessage{lu.T(c, "You can only change your email address a few times a day. Please try again tomorrow.")})
			return
		}

		err = uu.AddToUserNotes(fmt.Sprintf("Email changed (self): %s -> %s", currentEmail, email), ctx.User.ID)
		if err != nil {
			c.Error(err)
			slog.ErrorContext(c, err.Error())
		}

		uq.Add("email", email)
	}

	var newPasswordHash string
	if c.PostForm("newpassword") != "" {
		if s := au.ValidatePassword(c.PostForm("newpassword")); s != "" {
			messages = append(messages, msg.ErrorMessage{lu.T(c, s)})
			return
		}
		pw, err := au.GeneratePassword(c.PostForm("newpassword"))
		if err != nil {
			c.Error(err)
			return
		}
		newPasswordHash = pw
		uq.Add("password_md5", pw)
	}

	if len(uq.Parameters) != 0 {
		err := func() error {
			tx, err := services.DB.Beginx()
			if err != nil {
				return err
			}
			defer tx.Rollback()
			_, err = tx.Exec("UPDATE users SET "+uq.Fields()+" WHERE id = ? LIMIT 1", append(uq.Parameters, ctx.User.ID)...)
			if err != nil {
				return err
			}
			if newPasswordHash != "" {
				if _, err := tx.Exec("DELETE FROM tokens WHERE user = ?", ctx.User.ID); err != nil {
					return err
				}
				if _, err := tx.Exec("DELETE FROM remember WHERE userid = ?", ctx.User.ID); err != nil {
					return err
				}
			}
			return tx.Commit()
		}()
		if err != nil {
			c.Error(err)
			messages = append(messages, msg.ErrorMessage{lu.T(c, "Could not save your settings.")})
			return
		}
	}
	if emailChanged {
		notifyOldAddress(c, ctx.User.ID, ctx.User.Username, currentEmail)
	}
	if newPasswordHash != "" {
		sess := sessions.GetSession(c)
		sess.Set("pw", cryptography.MakeMD5(newPasswordHash))
		sess.Delete("token")
		sess.Save()
		sessions.SetAPICookie(c, "")
	}

	messages = append(messages, msg.SuccessMessage{lu.T(c, "Your settings have been saved.")})
}

// notifyOldAddress tells the owner, in case somebody else is using their account.
func notifyOldAddress(c *gin.Context, userID int, username string, oldAddress string) {
	mail.Notify(mail.EmailChanged, userID, oldAddress,
		lu.T(c, "The email address of your Akatsuki account was changed"),
		lu.T(c,
			"Hey <b>%s</b>!<br/><br/>The email address of your Akatsuki account was just changed, so emails about it no longer come here. If that was you, you can ignore this email.<br/>Otherwise, somebody else may know your password. Please write to support@akatsuki.gg or open a ticket on our <a href='%s'>Discord server</a> right away.",
			username,
			settingsState.GetSettings().APP_BASE_URL+"/discord",
		),
	)
}
