package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func CheckBldgAdditionalPrinting(engine *gin.Engine, db *sql.DB) {
	var result string
	// const endpoint = "check-bldgadditional-printing/:param/fetch-data"
		const endpoint = "3037a5adace94528ccf4/:param/3037a5adace94528ccf4"
	const query = `SELECT 
	COUNT(building_orderofpaymentid) AS result 
	FROM building_orderofpayment 
	WHERE occupancyid = (SELECT occupancyid FROM occupancy WHERE controlNo = ?) AND for_approval = 1 AND is_approve = 1 AND popstransmitted = 0 AND is_paid = 0 AND is_delete = 0`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
