package endpoints

// import (
// 	"database/sql"
// 	functions "ocbo-server/functions/api"

// 	"github.com/gin-gonic/gin"
// )

// func GetTransactionsFilter(engine *gin.Engine, db *sql.DB) {
// 	var result, result2, result3 string
// 	const method = "get"
// 	const endpoint = "get-transactions-filter/:param/:param2/fetch-data"
// 	const query = `SELECT 
// 	IFNULL(referenceNo, '') AS result, 
// 	IFNULL(DATE_FORMAT(date_signed, '%M %e, %Y'), '') AS result2, 
// 	IFNULL(DATE_FORMAT(date_signed, '%h:%i %p'), '') AS result3 
// 	FROM esign_transactions 
// 	WHERE esignid = (SELECT esignid FROM esign WHERE employeeid = (SELECT employeeid FROM employee WHERE employeename = ?)) AND referenceNo LIKE ? ORDER BY date_signed DESC`
// 	var values = []any{}
// 	var wildcards = []bool{false, true}
// 	var outputs = []string{"result", "result2", "result3"}
// 	var targets = []any{&result, &result2, &result3}

// 	functions.CreateApi(method, endpoint, query, values, wildcards, outputs, targets, engine, db)
// }
