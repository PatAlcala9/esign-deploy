package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetHeadName(engine *gin.Engine, db *sql.DB) {
	var result string
	// const name = "get-headname"
	const endpoint = "5a211530266757b41510"
	const query = `SELECT 
	IFNULL(employeename, '') AS result 
	FROM employee 
	WHERE is_head = ?`
	var value = []any{1}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, value, wildcards, outputs, targets, engine, db)
}
