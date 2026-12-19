package settings

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/exp/slog"
	"gopkg.in/redis.v5"

	msg "github.com/osuAkatsuki/hanayo/app/models/messages"
	"github.com/osuAkatsuki/hanayo/app/sessions"
	"github.com/osuAkatsuki/hanayo/app/states/services"
	settingsState "github.com/osuAkatsuki/hanayo/app/states/settings"
	au "github.com/osuAkatsuki/hanayo/app/usecases/auth"
	"github.com/osuAkatsuki/hanayo/app/usecases/dataexport"
	"github.com/osuAkatsuki/hanayo/app/usecases/limits"
	lu "github.com/osuAkatsuki/hanayo/app/usecases/localisation"
	"github.com/osuAkatsuki/hanayo/app/usecases/mail"
	tu "github.com/osuAkatsuki/hanayo/app/usecases/templates"
)

const (
	dataExportsPerDay = 3
	// Cloudflare gives up on a page after 100 seconds.
	dataExportTimeout = 80 * time.Second
)

// Only one export is made at a time, so that they can't slow down the database.
var dataExportSlot = make(chan struct{}, 1)

func DataExportSubmitHandler(c *gin.Context) {
	ctx := sessions.GetContext(c)
	if ctx.User.ID == 0 {
		tu.Resp403(c)
		return
	}

	refuse := func(reason string) {
		sessions.AddMessage(c, msg.ErrorMessage{C: lu.T(c, reason)})
		sessions.GetSession(c).Save()
		c.Redirect(http.StatusSeeOther, "/settings/data")
	}
	fail := func(err error) {
		c.Error(err)
		slog.ErrorContext(c, "Failed to export a user's data", "user_id", ctx.User.ID, "error", err.Error())
		refuse("Something went wrong. Please try again later.")
	}

	if ok, _ := services.CSRF.Validate(ctx.User.ID, c.PostForm("csrf")); !ok {
		refuse("Your session has expired. Please try redoing what you were trying to do.")
		return
	}

	var user struct {
		Password string `db:"password_md5"`
		Username string `db:"username"`
		Email    string `db:"email"`
	}
	if err := services.DB.Get(&user, "SELECT password_md5, username, email FROM users WHERE id = ?", ctx.User.ID); err != nil {
		fail(err)
		return
	}
	if allowed, err := limits.AllowPasswordCheck(ctx.User.ID); err != nil {
		fail(err)
		return
	} else if !allowed {
		refuse("You've tried this too often. Please try again in an hour.")
		return
	}
	if err := au.CompareHashPasswords(user.Password, c.PostForm("currentpassword")); err != nil {
		refuse("Wrong password.")
		return
	}

	select {
	case dataExportSlot <- struct{}{}:
	default:
		refuse("We're busy preparing somebody else's data. Please try again in a minute.")
		return
	}
	archive, err := func() (*os.File, error) {
		defer func() { <-dataExportSlot }()
		exportsKey := fmt.Sprintf("hanayo:data_exports:%d", ctx.User.ID)
		exports, err := services.RD.Get(exportsKey).Int64()
		if err != nil && err != redis.Nil {
			return nil, err
		}
		if exports >= dataExportsPerDay {
			return nil, nil
		}
		archive, err := createDataExport(c.Request.Context(), ctx.User.ID)
		if err != nil {
			return nil, err
		}
		if _, err := limits.Count(exportsKey, 24*time.Hour); err != nil {
			archive.Close()
			return nil, err
		}
		return archive, nil
	}()
	if err != nil {
		fail(err)
		return
	}
	if archive == nil {
		refuse("You can only download your data a few times a day. Please try again tomorrow.")
		return
	}
	defer archive.Close()

	notice, err := mail.Reserve(mail.DataExported, ctx.User.ID)
	if err == mail.ErrTooMany {
		refuse("You can only download your data a few times a day. Please try again tomorrow.")
		return
	}
	if err != nil {
		fail(err)
		return
	}
	notifyOfDataExport(c, notice, user.Username, user.Email)
	slog.InfoContext(c, "A user exported their data", "user_id", ctx.User.ID)

	// The page waits for this cookie to know that the download has started.
	http.SetCookie(c.Writer, &http.Cookie{
		Name: "data_download_started", Value: "1", Path: "/settings/data", MaxAge: 60,
		Secure: sessions.SecureCookies(), SameSite: http.SameSiteLaxMode,
	})
	c.Header("Cache-Control", "no-store")
	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="akatsuki-data-%d.zip"`, ctx.User.ID))
	io.Copy(c.Writer, archive)
}

// createDataExport returns a file that is gone from the disk once it's closed.
func createDataExport(ctx context.Context, userID int) (*os.File, error) {
	ctx, cancel := context.WithTimeout(ctx, dataExportTimeout)
	defer cancel()

	archive, err := os.CreateTemp("", "data-export-*.zip")
	if err != nil {
		return nil, err
	}
	err = os.Remove(archive.Name())
	if err == nil {
		err = dataexport.Write(ctx, services.DB, archive, userID)
	}
	if err == nil {
		_, err = archive.Seek(0, io.SeekStart)
	}
	if err != nil {
		archive.Close()
		return nil, err
	}
	return archive, nil
}

// notifyOfDataExport tells the owner, in case somebody else is using their account.
// The email has no data in it, because we don't verify that addresses are right.
func notifyOfDataExport(c *gin.Context, notice mail.Permit, username string, email string) {
	notice.SendInBackground(email,
		lu.T(c, "A copy of your Akatsuki data was downloaded"),
		lu.T(c,
			"Hey <b>%s</b>!<br/><br/>Somebody who is logged in to your account just downloaded a copy of your Akatsuki data. If that was you, you can ignore this email.<br/>Otherwise, please <a href='%s'>reset your password</a>.",
			username,
			settingsState.GetSettings().APP_BASE_URL+"/pwreset",
		),
	)
}
