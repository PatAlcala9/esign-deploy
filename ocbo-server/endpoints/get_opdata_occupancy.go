package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetOpDataOccupancy(engine *gin.Engine, db *sql.DB) {
	var result string
	// const endpoint = "get-opdata-occupancy/:param/fetch-data"
	const endpoint = "74c13dcb597ce97f6193/:param/74c13dcb597ce97f6193"
	const query = `SELECT 
	IFNULL(CONCAT(occupancyid, '-', assessedbyid, '-', reviewedbyid, '-', SUM(ref_bldgcomputationsheetid), '-', SUM(amount)),'') AS result 
	FROM occupancy_orderofpayment 
	WHERE occupancyid = (SELECT occupancyid FROM occupancy WHERE controlNo = ?)`
	var value = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, value, wildcards, outputs, targets, engine, db)
}
