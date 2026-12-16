package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetOpDataMechanical(engine *gin.Engine, db *sql.DB) {
	var result string
	// const endpoint = "get-opdata-mechanical/:param/fetch-data"
	const endpoint = "60c54d25f24c9aa3c446/:param/60c54d25f24c9aa3c446"
	const query = `SELECT 
	IFNULL(CONCAT(mechanicalid, '-', assessedbyid, '-', reviewedbyid, '-', SUM(ref_bldgcomputationsheetid), '-', SUM(amount)),'') AS result 
	FROM mechanical_orderofpayment 
	WHERE mechanicalid = (SELECT mechanicalid FROM mechanical WHERE mechApplicationNo = ?)`
	var value = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, value, wildcards, outputs, targets, engine, db)
}
