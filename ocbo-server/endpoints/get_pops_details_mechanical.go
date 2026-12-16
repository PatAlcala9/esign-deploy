package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetPopsDetailsMechanical(engine *gin.Engine, db *sql.DB) {
	var result, result2, result3, result4, result5, result6, result7, result8, result9 string
	const method = "get"
	const endpoint = "7cff1c47fd874ce8eefc/:param/7cff1c47fd874ce8eefc"
	const query = `SELECT 
	IFNULL(m.mechApplicationNo, '') AS result, 
	IFNULL(c.customerid, 0) AS result2, 
	IFNULL(IF(c.firstName IS NULL OR c.firstName = '', c.lastName, CONCAT(c.firstName, ' ', IF(c.middleInitial IS NULL OR c.middleInitial = '', '', CONCAT(c.middleInitial, '. ')), c.lastName)), '') AS result3, 
	IFNULL(m.locationofmech, '') AS result4, 
	IFNULL(op.amount, '') AS result5, 
	IFNULL(op.amt_Gflgu, '') AS result6, 
	IFNULL(op.amt_Gfdpwh, '') AS result7, 
	IFNULL(op.amt_Tfbo, '') AS result8, 
	IFNULL(ref.accountcode, '') AS result9 
	FROM mechanical m 
	JOIN customer c ON m.customerid = c.customerid 
	JOIN mechanical_orderofpayment op ON m.mechanicalid = op.mechanicalid 
	JOIN ref_bldgcomputationsheet ref ON op.ref_bldgcomputationsheetid = ref.ref_bldgcomputationsheetid 
	WHERE m.mechanicalid = (SELECT mechanicalid FROM mechanical WHERE mechApplicationNo = ?)`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result", "result2", "result3", "result4", "result5", "result6", "result7", "result8", "result9"}
	var targets = []any{&result, &result2, &result3, &result4, &result5, &result6, &result7, &result8, &result9}

	functions.CreateApi(method, endpoint, query, values, wildcards, outputs, targets, engine, db)
}
