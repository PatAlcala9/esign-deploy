package functions

import (
	"database/sql"
	"net/http"
	"strings"

	loaders "ocbo-server/loaders/shield"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func CreateApiConnection(method string, endpoint string, query string, output gin.H, error gin.H, router *gin.Engine, db *sql.DB) {
	var result string

	if strings.ToUpper(method) == "GET" {
		router.GET("/api/"+endpoint, func(c *gin.Context) {
			loaders.LoadHeaderShield(c)

			err := db.QueryRow(query).Scan(&result)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, error)
				return
			}

			c.JSON(http.StatusOK, output)
		})
	}
}
