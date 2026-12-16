package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetPrintDetailsFeesMechanical(engine *gin.Engine, db *sql.DB) {
	var result, result2, result3 string
	const method = "get"
	// const endpoint = "get-printdetailsfees-mechanical/:param/fetch-data"
	const endpoint = "c059cbc6422a7fbf03d3/:param/c059cbc6422a7fbf03d3"
	const query = `SELECT 
	IFNULL(ref.accountdescription, '') AS result, 
	IFNULL(ref.accountcode, '') AS result2, 
	IFNULL(op.amount, '') AS result3 
	FROM mechanical m 
	JOIN mechanical_orderofpayment op ON  m.mechanicalid = op.mechanicalid 
	JOIN ref_bldgcomputationsheet ref ON op.ref_bldgcomputationsheetid = ref.ref_bldgcomputationsheetid 
	WHERE op.is_approve = 1 AND op.for_approval = 1 AND op.is_release = 0 AND op.is_paid = 0 AND op.popstransmitted = 0 AND op.is_delete <> 1 AND op.mechanicalid = ?`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result", "result2", "result3"}
	var targets = []any{&result, &result2, &result3}

	functions.CreateApi(method, endpoint, query, values, wildcards, outputs, targets, engine, db)
}
