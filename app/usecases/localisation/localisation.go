package localisation

import (
	"github.com/gin-gonic/gin"
	"github.com/osuAkatsuki/hanayo/internal/locale"
)

// T translates a string into the language of the request. scripts/translations finds the strings by
// these calls, so write them out there.
func T(c *gin.Context, s string, args ...interface{}) string {
	return locale.Get(Language(c), s, args...)
}

// Mark returns s as it is, and has scripts/translations find it. It is for strings that are written out
// in one place and translated in another.
func Mark(s string) string { return s }

// Language returns the code of the language to answer a request in: the one that was chosen on the
// website, or the one that the browser prefers.
func Language(c *gin.Context) string {
	if known := c.GetString("language"); known != "" {
		return known
	}
	code, _ := c.Cookie("language")
	if locale.ByCode(code).Code != code {
		code = locale.Match(c.Request.Header.Get("Accept-Language"))
	}
	c.Set("language", code)
	return code
}
