package localisation

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func request(cookie, acceptLanguage string) *gin.Context {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/", nil)
	if cookie != "" {
		c.Request.Header.Set("Cookie", "language="+cookie)
	}
	c.Request.Header.Set("Accept-Language", acceptLanguage)
	return c
}

func TestLanguage(t *testing.T) {
	for _, c := range []struct{ cookie, acceptLanguage, want string }{
		{"", "", "en"},
		{"", "de-AT,de;q=0.9", "de"},
		{"en", "de-AT,de;q=0.9", "en"},
		{"zh-TW", "de", "zh-TW"},
		{"../x", "de", "de"},
	} {
		if got := Language(request(c.cookie, c.acceptLanguage)); got != c.want {
			t.Errorf("cookie %q, browser %q: got %s, want %s", c.cookie, c.acceptLanguage, got, c.want)
		}
	}
}

func TestTAfterEnglish(t *testing.T) {
	for language, want := range map[string]string{"en": "Level 5", "ru": "Level 5 / Уровень 5"} {
		if got := TAfterEnglish(request(language, ""), "Level %s", " / ", "5"); got != want {
			t.Errorf("%s: got %q, want %q", language, got, want)
		}
	}
}
