package functions

import (
	"database/sql"
	"net/http"
	loaders "ocbo-server/loaders/shield"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func CreateApiDateTime(endpoint string, router *gin.Engine, db *sql.DB) {
	router.GET("/api/"+endpoint, func(c *gin.Context) {
		loaders.LoadHeaderShield(c)

		now := time.Now()
		formattedDateTime := now.Format(time.RFC3339)

		c.JSON(http.StatusOK, gin.H{
			"result": formattedDateTime,
		})
	})
}
