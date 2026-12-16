package endpoints

import (
	"database/sql"
	"net/http"

	loaders "ocbo-server/loaders/shield"

	"github.com/gin-gonic/gin"
)

func VoidPopsManual(router *gin.Engine, db *sql.DB) {
	router.DELETE("/api/void-pops", func(c *gin.Context) {
		loaders.LoadHeaderShield(c)

		type VoidPops struct {
			Data string `json:"application"`
		}
		var voidPops VoidPops
		if err := c.ShouldBindJSON(&voidPops); err != nil {
			c.String(http.StatusBadRequest, "Invalid request body")
			return
		}

		var orderId int
		checkCountErr := db.QueryRow("SELECT COUNT(OrderPayId) FROM orderpaydetail WHERE OPRefId = ?", voidPops.Data).Scan(&orderId)
		if checkCountErr != nil {
			c.AbortWithError(http.StatusInternalServerError, checkCountErr)
			c.String(http.StatusInternalServerError, checkCountErr.Error())
			return
		}

		if orderId == 0 {
			c.String(http.StatusBadRequest, "No record found")
			return
		}

		var afnum string
		var afext string
		var issuedate string
		checkErr := db.QueryRow("SELECT DISTINCT IFNULL(AFNum, ''), IFNULL(AFExt, ''), IFNULL(IssueDate, '') FROM orderpaydetail WHERE OPRefId = ?", voidPops.Data).Scan(&afnum, &afext, &issuedate)
		if checkErr != nil {
			c.AbortWithError(http.StatusInternalServerError, checkErr)
			c.String(http.StatusInternalServerError, checkErr.Error())
			return
		}

		if afnum != "" && afext != "" && issuedate != "" {
			c.String(http.StatusBadRequest, "Application already paid")
			return
		}

		dbdelete, err := db.Prepare("DELETE FROM orderpaydetail WHERE OPRefId = ? AND (AFNum IS NULL OR AFNum = '') AND (AFExt IS NULL OR AFExt = '') AND (IssueDate IS NULL OR IssueDate = '')")
		if err != nil {
			c.AbortWithError(http.StatusInternalServerError, err)
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		defer dbdelete.Close()

		exec, err := dbdelete.Exec(voidPops.Data)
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
			c.String(http.StatusOK, "Success")
		} else {
			c.String(http.StatusInternalServerError, "Error: Failed to void application")
		}
	})
}
