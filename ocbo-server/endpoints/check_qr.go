package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func CheckQr(engine *gin.Engine, db *sql.DB) {
	var result string
	const endpoint = "check-qr/:param/fetch-data"
	var queries = []string{`SELECT COUNT(esignid) AS result FROM esign WHERE SUBSTR(signature, 36) = ?`,
		`SELECT IFNULL(e.employeename, '') AS result FROM esign es JOIN employee e ON es.employeeid = e.employeeid WHERE SUBSTR(signature, 36) = ?`}
	var values = []any{}
	var output = "result"
	var target = &result

	functions.CreateApiDualQuery(endpoint, queries, values, output, target, engine, db)
}
