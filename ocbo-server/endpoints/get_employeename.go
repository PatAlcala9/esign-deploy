package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetEmployeeName(engine *gin.Engine, db *sql.DB) {
	var result string
	const endpoint = "13aa78de07dbcc7acc12/:param/13aa78de07dbcc7acc12"
	const query = `SELECT 
	IFNULL(employeename, '') AS result 
	FROM employee 
	WHERE employeeid = ?`
	var value = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, value, wildcards, outputs, targets, engine, db)
}
