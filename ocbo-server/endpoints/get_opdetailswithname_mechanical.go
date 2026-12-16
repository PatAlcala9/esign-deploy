package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetOPDetailsWithNameMechanical(engine *gin.Engine, db *sql.DB) {
	var result, result2, result3, result4, result5, result6 string
	const method = "get"
	// const name = "get-opdetailswithname-mechanical"
	const endpoint = "a9e24c05a174d6fdc40f/:param/a9e24c05a174d6fdc40f"
	const query = `SELECT 
	IFNULL(m.locationofmech, '') AS result, 
	CONCAT(IFNULL(m.typeofoccupancy, ''), ' - ', IFNULL(m.scopeofwork, '')) AS result2, 
	IFNULL(em.employeename, '') AS result3, 
	IFNULL(o.amount, '') AS result4, 
	IFNULL(o.opDate, '') AS result5, 
	IFNULL(m.mechanicalid, 0) AS result6, 
	IF(c.firstName IS NULL OR c.firstName = '', c.lastName, CONCAT(c.firstName, ' ', IF(c.middleInitial IS NULL OR c.middleInitial = '', '', CONCAT(c.middleInitial, '. ')), c.lastName)) AS result7
	FROM mechanical m 
	LEFT JOIN mechanical_orderofpayment o ON m.mechanicalid = o.mechanicalid 
	LEFT JOIN employee em ON o.assessedbyid = em.employeeid 
	LEFT JOIN customer c ON m.customerid = c.customerid
	WHERE m.mechApplicationNo = ?`
	var value = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result", "result2", "result3", "result4", "result5", "result6"}
	var targets = []any{&result, &result2, &result3, &result4, &result5, &result6}

	functions.CreateApi(method, endpoint, query, value, wildcards, outputs, targets, engine, db)
}
