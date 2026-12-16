package endpoints

// import (
// 	"database/sql"
// 	functions "ocbo-server/functions/api"

// 	"github.com/gin-gonic/gin"
// )

// func GetStatusElectrical(engine *gin.Engine, db *sql.DB) {
// 	var result, result2 string
// 	const method = "get"
// 	const endpoint = "get-status-electrical/:param/fetch-data"
// 	const query = `SELECT 
// 	IFNULL(DATE_FORMAT(b.txndate, '%M %d, %Y'), '') AS result, 
// 	IFNULL(b.remarks, '') AS result2
// 	FROM electricaldocflowtxn b, electrical e 
// 	WHERE e.electricalid = b.electricalid AND e.electricalNo = ? ORDER BY b.electricaldocflowtxnid DESC`
// 	var values = []any{}
// 	var wildcards = []bool{false}
// 	var outputs = []string{"result", "result2"}
// 	var targets = []any{&result, &result2}

// 	functions.CreateApi(method, endpoint, query, values, wildcards, outputs, targets, engine, db)
// }
