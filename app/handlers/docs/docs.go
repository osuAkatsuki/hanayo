package docs

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/osuAkatsuki/hanayo/app/models"
	"github.com/osuAkatsuki/hanayo/app/sessions"
	lu "github.com/osuAkatsuki/hanayo/app/usecases/localisation"
	tu "github.com/osuAkatsuki/hanayo/app/usecases/templates"
	"github.com/osuAkatsuki/hanayo/internal/doc"
)

type docPageData struct {
	models.BaseTemplateData
	Slug string
	Doc  doc.File
}

func DocPageHandler(c *gin.Context) {
	slug := c.Param("id")
	if oldID, err := strconv.Atoi(slug); err == nil {
		slug = doc.SlugFromOldID(oldID)
	}

	language := c.Query("lang")
	if language == "" {
		language = sessions.GetContext(c).Language
	}

	data := &docPageData{Slug: slug, Doc: doc.GetFile(slug, language)}
	data.TitleBar = data.Doc.Title

	status := http.StatusOK
	if data.Doc.Title == "" {
		data.TitleBar = lu.T(c, "Documentation file not found!")
		status = http.StatusNotFound
	}
	tu.Resp(c, status, "doc_content.html", data)
}
