package endpoints

// import (
// 	"database/sql"
// 	functions "ocbo-server/functions/api"

// 	"github.com/gin-gonic/gin"
// )

// func GetListApprovers(engine *gin.Engine, db *sql.DB) {
// 	var result, result2 string
// 	const method = "get"
// 	const endpoint = "get-list-approvers"
// 	const query = "SELECT IFNULL(employeeid, '') AS result, IFNULL(employeename, '') AS result2 FROM employee WHERE is_finalapprover = ? AND is_delete = ? AND NOT (employeename LIKE ? OR employeename LIKE ? OR employeename LIKE ? OR employeename LIKE ? OR employeename LIKE ?) AND employeeid NOT IN (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"
// 	var value = []any{1, 0, "%OFFICE%", "%TEST%", "%SAMPLE%", "%BUILDING%", "%OCCUPANCY%", 124, 141, 178, 14, 77, 82, 83, 129, 137, 144, 169, 233, 247, 267, 282}
// 	var wildcards = []bool{false}
// 	var outputs = []string{"result", "result2"}
// 	var targets = []any{&result, &result2}

// 	functions.CreateApi(method, endpoint, query, value, wildcards, outputs, targets, engine, db)
// }
