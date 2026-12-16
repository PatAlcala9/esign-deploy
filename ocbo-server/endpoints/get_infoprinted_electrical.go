package endpoints

// import (
// 	"database/sql"
// 	functions "ocbo-server/functions/api"

// 	"github.com/gin-gonic/gin"
// )

// func GetInfoPrintedElectrical(engine *gin.Engine, db *sql.DB) {
// 	var result, result2, result3 string
// 	const endpoint = "get-infoprinted-electrical/:param/:param2/fetch-data"
// 	const query = `SELECT 
// 	DATE_FORMAT(et.date_signed, '%M') AS result, 
// 	DATE_FORMAT(et.date_signed, '%e') AS result2, 
// 	DATE_FORMAT(et.date_signed, '%Y') AS result3 
// 	FROM electrical e 
// 	JOIN customer c ON e.customerid = c.customerid 
// 	JOIN esign_transactions et ON e.electricalNo = et.referenceNo 
// 	WHERE e.electricalNo = ? AND et.esignid <> ?`
// 	var value = []any{1}
// 	var wildcards = []bool{false, false}
// 	var outputs = []string{"result", "result2", "result3"}
// 	var targets = []any{&result, &result2, &result3}

// 	functions.CreateApiRow(endpoint, query, value, wildcards, outputs, targets, engine, db)
// }
