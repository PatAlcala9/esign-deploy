package endpoints

// import (
// 	"database/sql"
// 	functions "ocbo-server/functions/api"

// 	"github.com/gin-gonic/gin"
// )

// func GetInfoApprovalElectrical(engine *gin.Engine, db *sql.DB) {
// 	var result, result2, result3, result4 string
// 	const endpoint = "get-infoapproval-electrical/:param/:param2/fetch-data"
// 	const query = `SELECT 
// 	IF(c.firstName IS NULL OR c.firstName = '', c.lastName, CONCAT(c.firstName, ' ', IF(c.middleInitial IS NULL OR c.middleInitial = '', '', CONCAT(c.middleInitial, '. ')), c.lastName)) AS result, 
// 	DATE_FORMAT(et.date_signed, '%M') AS result2, 
// 	DATE_FORMAT(et.date_signed, '%e') AS result3, 
// 	DATE_FORMAT(et.date_signed, '%Y') AS result4 
// 	FROM electrical e 
// 	JOIN customer c ON e.customerid = c.customerid 
// 	JOIN esign_transactions et ON e.electricalNo = et.referenceNo 
// 	WHERE e.electricalNo = ? AND et.esignid = ?`
// 	var value = []any{1}
// 	var wildcards = []bool{false, false}
// 	var outputs = []string{"result", "result2", "result3", "result4"}
// 	var targets = []any{&result, &result2, &result3, &result4}

// 	functions.CreateApiRow(endpoint, query, value, wildcards, outputs, targets, engine, db)
// }
