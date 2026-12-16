package functions

import (
	"database/sql"
	"io"
	"net/http"
	loaders "ocbo-server/loaders/shield"
	"strings"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func CreateApiUrl(method string, endpoint string, url string, router *gin.Engine, db *sql.DB) {
	if strings.ToUpper(method) == "GET" {
		router.GET("/api/"+endpoint, func(c *gin.Context) {
			loaders.LoadHeaderShield(c)

			param := c.Param("param")
			var fullUrl = url + param

			resp, err := http.Get(fullUrl)
			if err != nil {
				c.AbortWithError(http.StatusBadRequest, err)
				c.String(http.StatusBadRequest, err.Error())
				return
			}
			defer resp.Body.Close()

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				c.AbortWithError(http.StatusInternalServerError, err)
				c.String(http.StatusInternalServerError, err.Error())
				return
			}

			c.Data(resp.StatusCode, "application/json", body)
		})
	}
}
