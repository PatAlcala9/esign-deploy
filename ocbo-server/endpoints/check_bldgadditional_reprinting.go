package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func CheckBldgAdditionalReprinting(engine *gin.Engine, db *sql.DB) {
	var result string
	// const endpoint = "check-bldgadditional-reprinting/:param/fetch-data"
	const endpoint = "60067c5e12316eed92ab/:param/60067c5e12316eed92ab"
	const query = `SELECT 
	COUNT(building_orderofpaymentid) AS result 
	FROM building_orderofpayment 
	WHERE occupancyid = (SELECT occupancyid FROM occupancy WHERE controlNo = ?) AND for_approval = 1 AND is_approve = 1 AND is_paid = 0 AND is_delete = 0`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
