package endpoints

// import (
// 	"database/sql"
// 	functions "ocbo-server/functions/api"

// 	"github.com/gin-gonic/gin"
// )

// func GetLastStatusElectrical(engine *gin.Engine, db *sql.DB) {
// 	var result string
// 	const endpoint = "get-laststatus-electrical/:param/fetch-data"
// 	const query = `SELECT 
// 	IFNULL(remarks, '') AS result 
// 	FROM electricaldocflowtxn 
// 	WHERE electricaldocflowtxnid = (SELECT MAX(electricaldocflowtxnid) FROM electricaldocflowtxn WHERE electricalid = ?)`
// 	var value = []any{}
// 	var wildcards = []bool{false}
// 	var outputs = []string{"result"}
// 	var targets = []any{&result}

// 	functions.CreateApiRow(endpoint, query, value, wildcards, outputs, targets, engine, db)
// }
