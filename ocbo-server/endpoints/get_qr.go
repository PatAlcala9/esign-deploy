package endpoints

// import (
// 	"database/sql"
// 	functions "ocbo-server/functions/api"

// 	"github.com/gin-gonic/gin"
// )

// func GetQr(engine *gin.Engine, db *sql.DB) {
// 	var result string
// 	const endpoint = "get-qr/:param/fetch-data"
// 	const query = `SELECT 
// 	SUBSTR(signature, 36) AS result 
// 	FROM esign 
// 	WHERE employeeid = ?`
// 	var values = []any{}
// 	var wildcards = []bool{false}
// 	var outputs = []string{"result"}
// 	var targets = []any{&result}

// 	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
// }
