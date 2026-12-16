package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetHeadId(engine *gin.Engine, db *sql.DB) {
	var result string
	// const name = "get-headid"
	const endpoint = "81af1f8ce65c9194a0f0"
	const query = `SELECT 
	IFNULL(employeeid, '') AS result 
	FROM employee 
	WHERE is_head = ?`
	var value = []any{1}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, value, wildcards, outputs, targets, engine, db)
}
