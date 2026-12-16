package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func CheckRegistered(engine *gin.Engine, db *sql.DB) {
	var result string
	// const endpoint = "check-registered/:param/fetch-data"
	const endpoint = "b510fedf6baafb232a3a/:param/b510fedf6baafb232a3a"
	const query = `SELECT
	IFNULL(e.esignid, 0) AS result
	FROM esign e
	LEFT JOIN employee emp ON e.employeeid = emp.employeeid
	WHERE emp.employeename = ?`
	var value = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, value, wildcards, outputs, targets, engine, db)
}
