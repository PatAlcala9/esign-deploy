package endpoints

// import (
// 	"database/sql"
// 	functions "ocbo-server/functions/api"

// 	"github.com/gin-gonic/gin"
// )

// func GetOwnerElectrical(engine *gin.Engine, db *sql.DB) {
// 	var result, result2, result3, result4 string
// 	const endpoint = "get-owner-electrical/:param/fetch-data"
// 	const query = `SELECT 
// 	IFNULL(c.firstName, '') AS result, 
// 	IFNULL(c.middleInitial, '') AS result2, 
// 	IFNULL(c.lastName, '') AS result3, 
// 	IFNULL(c.address, '') AS result4 
// 	FROM customer c, electrical e 
// 	WHERE e.customerid = c.customerid AND e.electricalNo = ?`
// 	var values = []any{}
// 	var wildcards = []bool{false}
// 	var outputs = []string{"result", "result2", "result3", "result4", "result5", "result6"}
// 	var targets = []any{&result, &result2, &result3, &result4}

// 	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
// }
