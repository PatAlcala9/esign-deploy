package endpoints

// import (
// 	"database/sql"
// 	functions "ocbo-server/functions/api"

// 	"github.com/gin-gonic/gin"
// )

// func GetStatusOccupancy(engine *gin.Engine, db *sql.DB) {
// 	var result, result2 string
// 	const method = "get"
// 	const endpoint = "get-status-occupancy/:param/fetch-data"
// 	const query = `SELECT 
// 	IFNULL(DATE_FORMAT(b.txndate, '%M %d, %Y'), '') AS result, 
// 	IFNULL(REPLACE(b.remarks, 'RECEIVE', 'RECEIVED'), '') AS result2 
// 	FROM occupancydocflowtxn b, occupancy o 
// 	WHERE o.occupancyid = b.occupancyreceivingid AND o.controlNo = ? ORDER BY b.occupancydocflowtxnid DESC`
// 	var values = []any{}
// 	var wildcards = []bool{false}
// 	var outputs = []string{"result", "result2"}
// 	var targets = []any{&result, &result2}

// 	functions.CreateApi(method, endpoint, query, values, wildcards, outputs, targets, engine, db)
// }
