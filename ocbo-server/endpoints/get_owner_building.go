package endpoints

// import (
// 	"database/sql"
// 	functions "ocbo-server/functions/api"

// 	"github.com/gin-gonic/gin"
// )

// func GetOwnerBuilding(engine *gin.Engine, db *sql.DB) {
// 	var result, result2, result3, result4, result5, result6 string
// 	const endpoint = "get-owner-building/:param/fetch-data"
// 	const query = `SELECT 
// 	IFNULL(c.firstName, '') AS result, 
// 	IFNULL(c.middleInitial, '') AS result2, 
// 	IFNULL(c.lastName, '') AS result3, 
// 	IFNULL(rp.block, '') AS result4, 
// 	IFNULL(rp.lot, '') AS result5, 
// 	IFNULL(rp.address, '') AS result6 
// 	FROM customer c, receiving r, receiving_permitnoaddress rp 
// 	WHERE r.customerid = c.customerid AND r.receivingid = rp.receivingid AND r.applicationNo = ?`
// 	var values = []any{}
// 	var wildcards = []bool{false}
// 	var outputs = []string{"result", "result2", "result3", "result4", "result5", "result6"}
// 	var targets = []any{&result, &result2, &result3, &result4, &result5, &result6}

// 	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
// }
