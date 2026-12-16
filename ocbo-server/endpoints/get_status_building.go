package endpoints

// import (
// 	"database/sql"
// 	functions "ocbo-server/functions/api"

// 	"github.com/gin-gonic/gin"
// )

// func GetStatusBuilding(engine *gin.Engine, db *sql.DB) {
// 	var result, result2 string
// 	const method = "get"
// 	const endpoint = "get-status-building/:param/fetch-data"
// 	const query = `SELECT 
// 	IFNULL(DATE_FORMAT(b.datetransac, '%M %d, %Y'), '') AS result,
// 	IFNULL(REPLACE(REPLACE(b.remarks, 'RECEIVING', 'RECEIVED'), 'PERMIT ALREADY RELEASE', 'PERMIT RELEASED'), '')  AS result2 
// 	FROM docflowtxn b, receiving r 
// 	WHERE r.receivingid = b.receivingid AND r.applicationNo = ? ORDER BY b.docflowtxnid DESC`
// 	var values = []any{}
// 	var wildcards = []bool{false}
// 	var outputs = []string{"result", "result2"}
// 	var targets = []any{&result, &result2}

// 	functions.CreateApi(method, endpoint, query, values, wildcards, outputs, targets, engine, db)
// }
