package localisation

import (
	"github.com/gin-gonic/gin"
	"github.com/osuAkatsuki/hanayo/internal/locale"
)

// Text is an English text that has translations. scripts/translations finds texts that are written out in
// a call of T, and as Text("…") for those that are written out in one place and translated in another.
type Text string

// T translates a text into the language of the request.
func T(c *gin.Context, s Text, args ...interface{}) string {
	return locale.Get(Language(c), string(s), args...)
}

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
