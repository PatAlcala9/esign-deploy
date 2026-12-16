package endpoints

// import (
// 	"database/sql"
// 	functions "ocbo-server/functions/api"

// 	"github.com/gin-gonic/gin"
// )

// func GetLastStatusBuilding(engine *gin.Engine, db *sql.DB) {
// 	var result string
// 	const endpoint = "get-laststatus-building/:param/fetch-data"
// 	const query = `SELECT 
// 	IFNULL(remarks, '') AS result 
// 	FROM docflowtxn 
// 	WHERE docflowtxnid = (SELECT MAX(docflowtxnid) FROM docflowtxn WHERE receivingid = ?)`
// 	var value = []any{}
// 	var wildcards = []bool{false}
// 	var outputs = []string{"result"}
// 	var targets = []any{&result}

// 	functions.CreateApiRow(endpoint, query, value, wildcards, outputs, targets, engine, db)
// }
