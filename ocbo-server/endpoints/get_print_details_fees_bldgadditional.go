package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetPrintDetailsFeesBldgAdditional(engine *gin.Engine, db *sql.DB) {
	var result, result2, result3, result4 string
	const method = "get"
	// const endpoint = "get-printdetailsfees-bldgadditional/:param/fetch-data"
	const endpoint = "efa81075e2a0c0c12415/:param/efa81075e2a0c0c12415"
	const query = `SELECT 
	IFNULL(ref.accountdescription, '') AS result, 
	IFNULL(ref.accountcode, '') AS result2, 
	IFNULL(op.amount, '') AS result3, 
	IFNULL(op.numUnits, 0) AS result4 
	FROM occupancy o 
	JOIN building_orderofpayment op ON  o.occupancyid = op.occupancyid 
	JOIN ref_bldgcomputationsheet ref ON op.ref_bldgcomputationsheetid = ref.ref_bldgcomputationsheetid 
	WHERE op.is_approve = 1 AND op.for_approval = 1 AND op.is_paid = 0 AND op.popstransmitted = 0 AND op.is_delete <> 1 AND op.occupancyid = ?`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result", "result2", "result3", "result4"}
	var targets = []any{&result, &result2, &result3, &result4}

	functions.CreateApi(method, endpoint, query, values, wildcards, outputs, targets, engine, db)
}
