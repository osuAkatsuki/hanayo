package login

import (
	"database/sql"
	"html/template"
	"strconv"
	"strings"

	"golang.org/x/exp/slog"

	"github.com/gin-gonic/gin"
	"github.com/osuAkatsuki/akatsuki-api/common"
	eh "github.com/osuAkatsuki/hanayo/app/handlers/errors"
	msg "github.com/osuAkatsuki/hanayo/app/models/messages"
	"github.com/osuAkatsuki/hanayo/app/sessions"
	"github.com/osuAkatsuki/hanayo/app/states/services"
	settingsState "github.com/osuAkatsuki/hanayo/app/states/settings"
	au "github.com/osuAkatsuki/hanayo/app/usecases/auth"
	"github.com/osuAkatsuki/hanayo/app/usecases/auth/cryptography"
	"github.com/osuAkatsuki/hanayo/app/usecases/limits"
	lu "github.com/osuAkatsuki/hanayo/app/usecases/localisation"
	"github.com/osuAkatsuki/hanayo/app/usecases/misc"
	su "github.com/osuAkatsuki/hanayo/app/usecases/sessions"
	tu "github.com/osuAkatsuki/hanayo/app/usecases/templates"
	uu "github.com/osuAkatsuki/hanayo/app/usecases/user"
	"golang.org/x/crypto/bcrypt"
)

func LoginSubmitHandler(c *gin.Context) {
	if sessions.GetContext(c).User.ID != 0 {
		tu.SimpleReply(c, msg.ErrorMessage{lu.T(c, "You're already logged in!")})
		return
	}

	if c.PostForm("username") == "" || c.PostForm("password") == "" {
		tu.SimpleReply(c, msg.ErrorMessage{lu.T(c, "Username or password not set.")})
		return
	}

	param := "username_safe"
	u := c.PostForm("username")
	if strings.Contains(u, "@") {
		param = "email"
	} else {
		u = uu.SafeUsername(u)
	}

	var data struct {
		ID         int
		Username   string
		Password   string
		Country    string
		pRaw       int64
		Privileges common.UserPrivileges
	}
	err := services.DB.QueryRow(`
	SELECT
		id, password_md5,
		username, country, privileges
	FROM users
	WHERE `+param+` = ?`, strings.TrimSpace(u)).Scan(
		&data.ID, &data.Password,
		&data.Username,
		&data.Country, &data.pRaw,
	)
	data.Privileges = common.UserPrivileges(data.pRaw)

	if err != nil && err != sql.ErrNoRows {
		c.Error(err)
		slog.ErrorContext(c, err.Error())
		eh.Resp500(c)
		return
	}
	accountExists := err == nil

	entered := strings.ToLower(strings.TrimSpace(u))
	passwordMD5 := cryptography.MakeMD5(c.PostForm("password"))
	attempt, err := limits.BeginLogin(su.ClientIP(c), data.ID, entered, passwordMD5, captchaSolved(c))
	if err == limits.ErrTooManyWrongPasswords || err == limits.ErrCaptchaNeeded {
		slog.WarnContext(c, "Refused a login after too many wrong passwords", "user_id", data.ID)
		message := lu.T(c, "There were too many wrong passwords. Please try again in an hour.")
		if err == limits.ErrCaptchaNeeded {
			message = lu.T(c, "There were too many wrong passwords. Please solve the captcha to log in.")
		}
		tu.Simple(c, tu.GetSimple("/login"), []msg.Message{msg.ErrorMessage{message}},
			map[string]interface{}{"captcha": err == limits.ErrCaptchaNeeded})
		return
	}
	if err != nil {
		c.Error(err)
		slog.ErrorContext(c, err.Error())
		eh.Resp500(c)
		return
	}

	if !accountExists {
		tu.SimpleReply(c, msg.ErrorMessage{lu.T(c, "Incorrect username or password.")})
		return
	}

	if err := au.CompareHashPasswords(
		data.Password,
		c.PostForm("password"),
	); err != nil {
		slog.WarnContext(
			c,
			"User login failed due to incorrect credentials",
			"error",
			err.Error(),
			"input_username",
			data.Username,
		)
		tu.SimpleReply(c, msg.ErrorMessage{lu.T(c, "Incorrect username or password.")})
		return
	}

	if err := attempt.Succeeded(); err != nil {
		c.Error(err)
		slog.ErrorContext(c, err.Error())
	}

	// update password if cost is < bcrypt.DefaultCost
	if i, err := bcrypt.Cost([]byte(data.Password)); err == nil && i < bcrypt.DefaultCost {
		pass, err := au.GeneratePassword(c.PostForm("password"))
		if err == nil {
			if _, err := services.DB.Exec("UPDATE users SET password_md5 = ? WHERE id = ?", string(pass), data.ID); err == nil {
				data.Password = string(pass)
			}
			slog.WarnContext(c, "Password cost was too low, updated", "id", data.ID, "username", data.Username)
		} else {
			slog.Error("Error updating password", "error", err.Error())
		}
	}

	sess := sessions.GetSession(c)

	if data.Privileges&common.UserPrivilegePendingVerification > 0 {
		uu.SetYCookie(data.ID, c)
		sessions.AddMessage(c, msg.WarningMessage{lu.T(c, "You will need to verify your account first.")})
		sess.Save()
		c.Redirect(302, "/register/verify?u="+strconv.Itoa(data.ID))
		return
	}

	if data.Privileges&common.UserPrivilegeNormal == 0 {
		tu.SimpleReply(c, msg.ErrorMessage{lu.T(c, "You are not allowed to login. This means your account is either banned or locked.")})
		return
	}

	uu.SetYCookie(data.ID, c)

	sess.Set("userid", data.ID)
	sess.Set("pw", cryptography.MakeMD5(data.Password))
	sess.Set("logout", common.RandomString(15))

	AfterLogin(c, data.ID, data.Country)

	redir := c.PostForm("redir")
	if len(redir) > 0 && (redir[0] != '/' || strings.HasPrefix(redir, "//") || strings.ContainsAny(redir, "\\\r\n\t")) {
		redir = ""
	}

	sessions.AddMessage(c, msg.SuccessMessage{lu.T(c, "Hey %s! You are now logged in.", template.HTMLEscapeString(data.Username))})
	sess.Save()
	if redir == "" {
		redir = "/"
	}
	c.Redirect(302, redir)
	return
}

func captchaSolved(c *gin.Context) bool {
	return c.PostForm("g-recaptcha-response") != "" &&
		settingsState.GetSettings().RECAPTCHA_SECRET_KEY != "" && misc.RecaptchaCheck(c)
}

func AfterLogin(c *gin.Context, id int, country string) {
	s, err := su.GenerateToken(id, c)
	if err != nil {
		eh.Resp500(c)
		c.Error(err)
		slog.ErrorContext(c, err.Error())
		return
	}
	sessions.GetSession(c).Set("token", s)
	if country == "XX" {
		uu.SetCountry(c, id)
	}

	err = uu.LogIP(c, id)
	if err != nil {
		slog.Error("Error logging IP", "error", err.Error())
	}
}
