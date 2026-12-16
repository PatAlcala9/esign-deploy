package endpoints

// import (
// 	"database/sql"
// 	functions "ocbo-server/functions/api"

// 	"github.com/gin-gonic/gin"
// )

// func GetTransactions(engine *gin.Engine, db *sql.DB) {
// 	var result, result2, result3 string
// 	const method = "get"
// 	const endpoint = "get-transactions/:param/fetch-data"
// 	const query = `SELECT 
// 	IFNULL(referenceNo, '') AS result, 
// 	IFNULL(DATE_FORMAT(date_signed, '%M %e, %Y'), '') AS result2, 
// 	IFNULL(DATE_FORMAT(date_signed, '%h:%i %p'), '') AS result3 
// 	FROM esign_transactions 
// 	WHERE esignid = (SELECT esignid FROM esign WHERE employeeid = (SELECT employeeid FROM employee WHERE employeename = ?)) ORDER BY date_signed DESC LIMIT 300`
// 	var values = []any{}
// 	var wildcards = []bool{false}
// 	var outputs = []string{"result", "result2", "result3"}
// 	var targets = []any{&result, &result2, &result3}

// 	functions.CreateApi(method, endpoint, query, values, wildcards, outputs, targets, engine, db)
// }
