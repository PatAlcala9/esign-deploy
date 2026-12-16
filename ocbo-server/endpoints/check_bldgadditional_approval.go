package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func CheckBldgAdditionalApproval(engine *gin.Engine, db *sql.DB) {
	var result string
	// const endpoint = "check-bldgadditional-approval/:param/fetch-data"
	const endpoint = "316badad46015679b94e/:param/316badad46015679b94e"
	const query = `SELECT 
	COUNT(building_orderofpaymentid) AS result 
	FROM building_orderofpayment 
	WHERE occupancyid = (SELECT occupancyid FROM occupancy WHERE controlNo = ?) AND for_approval = 1 AND is_approve = 0 AND popstransmitted = 0 AND is_paid = 0 AND is_delete = 0`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
