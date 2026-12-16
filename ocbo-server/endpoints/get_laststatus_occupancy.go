package endpoints

// import (
// 	"database/sql"
// 	functions "ocbo-server/functions/api"

// 	"github.com/gin-gonic/gin"
// )

// func GetLastStatusOccupancy(engine *gin.Engine, db *sql.DB) {
// 	var result string
// 	const endpoint = "get-laststatus-occupancy/:param/fetch-data"
// 	const query = `SELECT 
// 	IFNULL(remarks, '') AS result 
// 	FROM occupancydocflowtxn 
// 	WHERE occupancydocflowtxnid = (SELECT MAX(occupancydocflowtxnid) FROM occupancydocflowtxn WHERE occupancyreceivingid = ?)`
// 	var value = []any{}
// 	var wildcards = []bool{false}
// 	var outputs = []string{"result"}
// 	var targets = []any{&result}

// 	functions.CreateApiRow(endpoint, query, value, wildcards, outputs, targets, engine, db)
// }
