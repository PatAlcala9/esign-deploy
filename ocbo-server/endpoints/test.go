package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func Test(engine *gin.Engine, db *sql.DB) {
	const method = "get"
	const endpoint = "test"
	const query = "SELECT IFNULL(employeename, '') FROM employee WHERE uname = ?"
	const value = "TEST"
	const output = "Connection is OK"

	functions.CreateApiString(method, endpoint, query, value, output, engine, db)
}
