package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetEmployeeId(engine *gin.Engine, db *sql.DB) {
	var result string
	const name = "get-employeeid"
	const endpoint = "bd85b3fd3f45316eda64/:param/bd85b3fd3f45316eda64"
	const query = `SELECT 
	IFNULL(employeeid, 0) AS result 
	FROM employee 
	WHERE employeename = ?`
	var value = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, value, wildcards, outputs, targets, engine, db)
}
