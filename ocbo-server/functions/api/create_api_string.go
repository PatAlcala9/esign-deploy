package functions

import (
	"database/sql"
	"net/http"
	loaders "ocbo-server/loaders/shield"
	"strings"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func CreateApiString(method string, endpoint string, query string, value string, output string, router *gin.Engine, db *sql.DB) {
	var result string

	if strings.ToUpper(method) == "GET" {
		router.GET("/api/"+endpoint, func(c *gin.Context) {
			loaders.LoadHeaderShield(c)

			err := db.QueryRow(query, value).Scan(&result)
			if err != nil {
				c.AbortWithError(http.StatusBadRequest, err)
				c.String(http.StatusBadRequest, err.Error())
				return
			}

			c.String(http.StatusOK, output)
		})
	}
}
