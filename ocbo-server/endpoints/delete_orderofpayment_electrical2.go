package endpoints

import (
	"database/sql"
	"net/http"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func DeleteOrderOfPaymentElectrical2(router *gin.Engine, db *sql.DB) {
	var result string
	var c *gin.Context
	const endpoint = "f78dea0eb4-35f307d3f42"
	const purpose = "Deleting eSign Lock"
	const firstQuery = "SELECT is_paid FROM electrical_orderofpayment_new WHERE electricalid = ?"
	const secondQuery = "DELETE FROM electrical_orderofpayment_new WHERE electricalid = ? AND is_paid = 0"
	const datacount = 1
	var value = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}
	var types = []string{"string"}

	is_paid, err := functions.RunQuery(firstQuery, value, wildcards, outputs, targets, db)
	if err != nil {
	  	c.String(http.StatusInternalServerError, err.Error())
	}

	if is_paid != "1" {
	  functions.CreateApiDelete(endpoint, datacount, secondQuery, types, purpose, router, db)
	}
}
