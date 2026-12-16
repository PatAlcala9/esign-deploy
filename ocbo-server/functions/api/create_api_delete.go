package functions

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	loaders "ocbo-server/loaders/shield"
	"ocbo-server/middleware"

	"github.com/gin-gonic/gin"
)

func CreateApiDelete(
	endpoint string,
	datacount int,
	query string,
	types []string,
	purpose string,
	router *gin.Engine,
	db *sql.DB,
) {
	router.DELETE("/api/"+endpoint, middleware.TokenChecker(), middleware.RateLimiter(), func(c *gin.Context) {
		loaders.LoadHeaderShield(c)

		if datacount <= 0 {
			c.String(http.StatusBadRequest, "Datacount must be at least 1")
			return
		}

		var body map[string]any
		if err := c.ShouldBindJSON(&body); err != nil {
			c.String(http.StatusBadRequest, "Invalid request body")
			return
		}

		values := make([]any, 0, datacount)
		for i := 1; i <= datacount; i++ {
			key := "data"
			if i > 1 {
				key = "data" + strconv.Itoa(i)
			}
			val, ok := body[key]
			if !ok {
				c.String(http.StatusBadRequest, "Missing required field: "+key)
				return
			}
			values = append(values, val)
		}

		dbpost, err := db.Prepare(query)
		if err != nil {
			c.AbortWithError(http.StatusInternalServerError, errors.New("Database preparation error: "+err.Error()))
			c.String(http.StatusInternalServerError, "Database preparation error: "+err.Error())
			return
		}
		defer dbpost.Close()

		exec, err := dbpost.Exec(values...)
		if err != nil {
			c.AbortWithError(http.StatusInternalServerError, errors.New("Database execution error: "+err.Error()))
			c.String(http.StatusInternalServerError, "Database execution error: "+err.Error())
			return
		}

		affect, err := exec.RowsAffected()
		if err != nil {
			c.AbortWithError(http.StatusInternalServerError, errors.New("Failed to get affected rows: "+err.Error()))
			c.String(http.StatusInternalServerError, "Failed to get affected rows: "+err.Error())
			return
		}

		if affect > 0 {
			c.String(http.StatusOK, "Success on "+purpose)
		} else {
			c.String(http.StatusConflict, "Failed on "+purpose)
		}
	})
}
