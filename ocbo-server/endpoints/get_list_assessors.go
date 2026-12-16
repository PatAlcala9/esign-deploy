package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetListAssessors(engine *gin.Engine, db *sql.DB) {
	var result string
	const method = "get"
	// const name = "get-list-assessors"
	const endpoint = "e60dbde84b2a5307d399"
	const query = "SELECT IFNULL(employeename, '') AS result FROM employee WHERE is_assessment = ? AND is_delete = ? AND NOT (employeename LIKE ? OR employeename LIKE ? OR employeename LIKE ?) AND employeeid NOT IN (?, ?, ?, ?, ?, ?, ?, ?, ?)"
	var value = []any{1, 0, "%OFFICE%", "%TEST%", "%SAMPLE%", 55, 68, 120, 136, 103, 233, 235, 243, 310}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApi(method, endpoint, query, value, wildcards, outputs, targets, engine, db)
}
