package models

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io/ioutil"
	"net/http"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	msg "github.com/osuAkatsuki/hanayo/app/models/messages"
	settingsState "github.com/osuAkatsuki/hanayo/app/states/settings"
	beatmaps "github.com/osuAkatsuki/hanayo/app/usecases/beatmaps"
	"github.com/osuAkatsuki/hanayo/app/usecases/geoloc"
	lu "github.com/osuAkatsuki/hanayo/app/usecases/localisation"
	"github.com/osuAkatsuki/hanayo/internal/locale"
)

type BaseTemplateData struct {
	TitleBar       string // required
	HeadingTitle   string
	HeadingOnRight bool
	Scripts        []string
	BannerContent  string
	BannerAbsolute bool
	BannerType     int  // 0 = none, 1 = image, 2 = colour, 3 = animated.
	DisableHH      bool // HH = Huge Heading
	Messages       []msg.Message
	RequestInfo    map[string]interface{}

	// OpenGraph meta tags (optional, for social sharing)
	OGTitle       string
	OGDescription string
	OGImage       string
	OGUrl         string

	// ignore, they're set by resp()
	Context  Context
	Path     string
	FormData map[string]string
	Gin      *gin.Context
	Session  sessions.Session
}

func (b *BaseTemplateData) SetMessages(m []msg.Message) {
	b.Messages = append(b.Messages, m...)
}
func (b *BaseTemplateData) SetPath(path string) {
	b.Path = path
}
func (b *BaseTemplateData) SetContext(c Context) {
	b.Context = c
}
func (b *BaseTemplateData) SetGinContext(c *gin.Context) {
	b.Gin = c
}
func (b *BaseTemplateData) SetSession(sess sessions.Session) {
	b.Session = sess
}
func (b BaseTemplateData) Get(s string, params ...interface{}) map[string]interface{} {
	s = fmt.Sprintf(s, params...)
	settings := settingsState.GetSettings()
	req, err := http.NewRequest("GET", settings.INTERNAL_AKATSUKI_API_BASE_URL+"/"+s, nil)
	if err != nil {
		b.Gin.Error(err)
		return nil
	}
	req.Header.Set("User-Agent", "hanayo")
	req.Header.Set("H-Key", settings.APP_HANAYO_KEY)
	req.Header.Set("X-Ripple-Token", b.Context.Token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		b.Gin.Error(err)
		return nil
	}
	data, err := ioutil.ReadAll(resp.Body)
	defer resp.Body.Close()
	if err != nil {
		b.Gin.Error(err)
		return nil
	}
	x := make(map[string]interface{})
	err = json.Unmarshal(data, &x)
	if err != nil {
		b.Gin.Error(err)
		return nil
	}
	return x
}
func (b BaseTemplateData) Has(privs uint64) bool {
	return uint64(b.Context.User.Privileges)&privs == privs
}
func (b BaseTemplateData) Conf() interface{} {
	settings := settingsState.GetSettings()
	return settings
}

func (b *BaseTemplateData) T(s string, args ...interface{}) string {
	return lu.T(b.Gin, lu.Text(s), args...)
}

// Playstyles returns what people can play with, in the page's language. The bits of a user's play style
// stand for them, so their order can't change.
func (b *BaseTemplateData) Playstyles() []string {
	return []string{
		b.T("Mouse"),
		b.T("Tablet"),
		b.T("Keyboard"),
		b.T("Touchscreen"),
		b.T("Spoon"),
		b.T("Leap motion"),
		b.T("Oculus rift"),
		b.T("Dick"),
		b.T("Eggplant"),
	}
}

// Playtime returns how long somebody has played, in the page's language.
func (b *BaseTemplateData) Playtime(seconds float64) string {
	minutes := int(seconds) / 60
	return b.T("%dd %dh %dm", minutes/60/24, minutes/60%24, minutes%60)
}

// ScriptTranslations returns the texts of the JavaScript in the page's language.
func (b *BaseTemplateData) ScriptTranslations() map[string]string {
	return locale.Scripts(b.Context.Language)
}

// MedalTranslations returns the names and descriptions of medals in the page's language.
func (b *BaseTemplateData) MedalTranslations() map[string]string {
	return locale.Medals(b.Context.Language)
}

// Flag returns the flag of a country, with its name for people who can't see it.
func (b *BaseTemplateData) Flag(country, class string) template.HTML {
	return template.HTML(fmt.Sprintf(`<img src="/static/images/flags/%s.svg" class="new-flag %s" alt="%s" loading="lazy">`,
		geoloc.CountryToCodepoints(country), class, template.HTMLEscapeString(b.CountryName(country))))
}

// CountryName returns what the country with the given ISO code is called in the page's language.
func (b *BaseTemplateData) CountryName(country string) string {
	if b.Context.Language == locale.Default {
		return geoloc.CountryReadable(country)
	}
	switch strings.ToUpper(country) {
	// Their standard names are long, such as "Hong Kong SAR China".
	case "HK":
		return b.T("Hong Kong")
	case "MO":
		return b.T("Macao")
	}
	return locale.Country(b.Context.Language, country)
}

type BeatmapPageData struct {
	BaseTemplateData

	Found      bool
	Beatmap    beatmaps.Beatmap
	Beatmapset beatmaps.BeatmapSet
	SetJSON    string
}

type MatchData struct {
	BaseTemplateData
	MatchID   int
	MatchName string
}

type ClanData struct {
	BaseTemplateData
	ClanID int
}

type ProfileData struct {
	BaseTemplateData
	UserID int
}
