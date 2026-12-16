package endpoints

import (
	"database/sql"
	"net/http"
	loaders "ocbo-server/loaders/shield"
	"ocbo-server/middleware"

	"github.com/gin-gonic/gin"
)

func VoidOpLocal(router *gin.Engine, db *sql.DB) {
  // void-op-local
	router.DELETE("/api/fe377458d5-527793ef64", middleware.TokenChecker(), func(c *gin.Context) {
		loaders.LoadHeaderShield(c)
		type DeleteOPLocal struct {
			Data string `json:"data"`
		}
		var deleteOpLocal DeleteOPLocal
		if err := c.ShouldBindJSON(&deleteOpLocal); err != nil {
			c.String(http.StatusBadRequest, "Invalid request body")
			return
		}

		var resultId, resultCount int
		checkErr := db.QueryRow("SELECT COUNT(OrderPayId) AS resultId, COUNT(AFNum) AS resultCount FROM orderpaydetail WHERE OPRefId = ?", deleteOpLocal.Data).Scan(&resultId, &resultCount)
		if checkErr != nil {
			c.AbortWithError(http.StatusInternalServerError, checkErr)
			c.String(http.StatusInternalServerError, checkErr.Error())
			return
		}

		if resultCount > 0 {
			c.String(http.StatusForbidden, "Error! Payment already exist.")
			return
		}

		if resultId > 0 {
			dbpost, err := db.Prepare("DELETE FROM orderpaydetail WHERE OPRefId = ?")
			if err != nil {
				c.AbortWithError(http.StatusInternalServerError, err)
				c.String(http.StatusInternalServerError, err.Error())
				return
			}
			defer dbpost.Close()

			exec, err := dbpost.Exec(deleteOpLocal.Data)
			if err != nil {
				c.AbortWithError(http.StatusInternalServerError, err)
				c.String(http.StatusInternalServerError, err.Error())
				return
			}

			affect, err := exec.RowsAffected()
			if err != nil {
				c.AbortWithError(http.StatusInternalServerError, err)
				c.String(http.StatusInternalServerError, err.Error())
				return
			}

			if affect > 0 {
				c.String(http.StatusOK, "Success on Deleting POPS Local")
			} else {
				c.String(http.StatusInternalServerError, "Failed on Deleting POPS Local")
			}
		}
	})
}
