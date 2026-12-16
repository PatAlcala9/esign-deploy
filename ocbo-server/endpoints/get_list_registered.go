package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"
	"os"

	"github.com/gin-gonic/gin"
)

func GetListRegistered(engine *gin.Engine, db *sql.DB) {
	headId := os.Getenv("HEADID")
	var result string

	const method = "get"
	// const name = "get-list-registered"
	const endpoint = "289da0205ab91ea94824"
	const query = `SELECT 
	IFNULL(emp.employeename, '') AS result 
	FROM esign e 
	LEFT JOIN employee emp ON e.employeeid = emp.employeeid WHERE e.employeeid <> ?`
	var value = []any{headId}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApi(method, endpoint, query, value, wildcards, outputs, targets, engine, db)
}
