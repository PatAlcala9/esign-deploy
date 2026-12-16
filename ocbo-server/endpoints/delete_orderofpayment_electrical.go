package endpoints

import (
	"database/sql"
	"net/http"

	// functions "ocbo-server/functions/api"
	loaders "ocbo-server/loaders/shield"
	"ocbo-server/middleware"

	"github.com/gin-gonic/gin"
)

func DeleteOrderOfPaymentElectrical(router *gin.Engine, db *sql.DB) {
	router.DELETE("/api/f78dea0eb4-35f307d3f4", middleware.TokenChecker(), func(c *gin.Context) {
		loaders.LoadHeaderShield(c)

		type DeleteOP struct {
			Data int `json:"data"`
		}
		var deleteOp DeleteOP
		if err := c.ShouldBindJSON(&deleteOp); err != nil {
			c.String(http.StatusBadRequest, "Invalid request body")
			return
		}

		var isPaid int
		checkErr := db.QueryRow("SELECT is_paid FROM electrical_orderofpayment_new WHERE electricalid = ?", deleteOp.Data).Scan(&isPaid)
		if checkErr != nil {
			c.AbortWithError(http.StatusInternalServerError, checkErr)
			c.String(http.StatusInternalServerError, checkErr.Error())
			return
		}

		if isPaid == 1 {
			c.String(http.StatusBadRequest, "Order of Payment has Already been Paid")
			return
		}

		dbpost, err := db.Prepare("DELETE FROM electrical_orderofpayment_new WHERE electricalid = ? AND is_paid = 0")
		if err != nil {
			c.AbortWithError(http.StatusInternalServerError, err)
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		defer dbpost.Close()

		exec, err := dbpost.Exec(deleteOp.Data)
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
			c.String(http.StatusOK, "Success on Deleting Order of Payment")
		} else {
			c.String(http.StatusInternalServerError, "Failed on Deleting Order of Payment")
		}
	})
}
