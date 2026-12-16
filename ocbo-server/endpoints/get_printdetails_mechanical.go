package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetPrintDetailsMechanical(engine *gin.Engine, db *sql.DB) {
	var result, result2, result3, result4, result5, result6, result7, result8 string
	// const endpoint = "get-printdetails-mechanical/:param/fetch-data"
	const endpoint = "af6aabfae3c621c2ef9d/:param/af6aabfae3c621c2ef9d"
	const query = `SELECT DISTINCT 
	IFNULL(m.mechApplicationNo, '') AS result, 
	IFNULL(op.opDate, '') AS result2, 
	IFNULL(m.locationofmech, '') AS result3, 
	IFNULL(m.typeofoccupancy, '') AS result4, 
	IFNULL(m.scopeofwork, '') AS result5, 
	1 AS result6, 
	IFNULL(e.employeename, '') AS result7, 
	IF(cu.firstName IS NULL OR cu.firstName = '', cu.lastName, CONCAT(cu.firstName, ' ', IF(cu.middleInitial IS NULL OR cu.middleInitial = '', '', CONCAT(cu.middleInitial, '. ')), cu.lastName) ) AS result8 
	FROM mechanical m 
	JOIN customer cu ON m.customerid = cu.customerid 
	JOIN mechanical_orderofpayment op ON m.mechanicalid = op.mechanicalid 
	JOIN employee e ON op.assessedbyid = e.employeeid 
	WHERE op.is_approve = 1 AND op.for_approval = 1 AND op.is_release = 0 AND is_paid = 0 AND popstransmitted = 0 AND m.mechanicalid = ?`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result", "result2", "result3", "result4", "result5", "result6", "result7", "result8"}
	var targets = []any{&result, &result2, &result3, &result4, &result5, &result6, &result7, &result8}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
