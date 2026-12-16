package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetPopsDetailsOccupancy(engine *gin.Engine, db *sql.DB) {
	var result, result2, result3, result4, result5, result6, result7, result8, result9 string
	const method = "get"
	const endpoint = "bee657d5fb112e8fade9/:param/bee657d5fb112e8fade9"
	const query = `SELECT 
	IFNULL(o.controlNo, '') AS result, 
	IFNULL(c.customerid, 0) AS result2, 
	IFNULL(IF(c.firstName IS NULL OR c.firstName = '', c.lastName, CONCAT(c.firstName, ' ', IF(c.middleInitial IS NULL OR c.middleInitial = '', '', CONCAT(c.middleInitial, '. ')), c.lastName)), '') AS result3, 
	IFNULL(r.locationofconstruction, '') AS result4, 
	IFNULL(op.amount, '') AS result5, 
	IFNULL(op.amt_Gflgu, '') AS result6, 
	IFNULL(op.amt_Gfdpwh, '') AS result7, 
	IFNULL(op.amt_Tfbo, '') AS result8, 
	IFNULL(ref.accountcode, '') AS result9 
	FROM occupancy o 
	JOIN receiving r ON o.bldgApplicationNo = r.applicationNo 
	JOIN customer c ON r.customerid = c.customerid 
	JOIN occupancy_orderofpayment op ON o.occupancyid = op.occupancyid 
	JOIN ref_bldgcomputationsheet ref ON op.ref_bldgcomputationsheetid = ref.ref_bldgcomputationsheetid 
	WHERE o.occupancyid = (SELECT occupancyid FROM occupancy WHERE controlNo = ?)`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result", "result2", "result3", "result4", "result5", "result6", "result7", "result8", "result9"}
	var targets = []any{&result, &result2, &result3, &result4, &result5, &result6, &result7, &result8, &result9}

	functions.CreateApi(method, endpoint, query, values, wildcards, outputs, targets, engine, db)
}
