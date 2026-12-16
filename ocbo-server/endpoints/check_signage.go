package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func CheckSignage(engine *gin.Engine, db *sql.DB) {
	var result string
	const method = "get"
	const endpoint = "check-signage/:param/fetch-data"
	const query = `SELECT 
	COUNT(signageid) AS result 
	FROM signage 
	WHERE signApplicationNo = ?`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
