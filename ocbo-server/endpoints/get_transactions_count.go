package endpoints

// import (
// 	"database/sql"
// 	functions "ocbo-server/functions/api"

// 	"github.com/gin-gonic/gin"
// )

// func GetTransactionsCount(engine *gin.Engine, db *sql.DB) {
// 	var result string
// 	const endpoint = "get-transactions-count/:param/fetch-data"
// 	const query = `SELECT 
// 	COUNT(esign_transactionsid) AS result 
// 	FROM esign_transactions 
// 	WHERE esignid = (SELECT esignid FROM esign WHERE employeeid = (SELECT employeeid FROM employee WHERE employeename = ?))`
// 	var values = []any{}
// 	var wildcards = []bool{false}
// 	var outputs = []string{"result"}
// 	var targets = []any{&result}

// 	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
// }
