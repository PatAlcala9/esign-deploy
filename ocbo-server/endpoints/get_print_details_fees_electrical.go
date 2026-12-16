package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetPrintDetailsFeesElectrical(engine *gin.Engine, db *sql.DB) {
	var result, result2, result3 string
	const method = "get"
	// const endpoint = "get-printdetailsfees-electrical/:param/fetch-data"
	const endpoint = "24e54b36a6839124d656/:param/24e54b36a6839124d656"
	const query = `SELECT 
	IFNULL(ref.accountdescription, '') AS result, 
	IFNULL(ref.accountcode, '') AS result2, 
	IFNULL(op.amount, '') AS result3 
	FROM electrical el 
	JOIN electrical_orderofpayment_new op ON  el.electricalid = op.electricalid 
	JOIN ref_bldgcomputationsheet ref ON op.ref_bldgcomputationsheetid = ref.ref_bldgcomputationsheetid 
	WHERE op.is_approve = 1 AND op.for_approval = 1 AND op.is_release = 0 AND op.is_paid = 0 AND op.popstransmitted = 0 AND op.is_delete <> 1 AND op.electricalid = ?`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result", "result2", "result3"}
	var targets = []any{&result, &result2, &result3}

	functions.CreateApi(method, endpoint, query, values, wildcards, outputs, targets, engine, db)
}
