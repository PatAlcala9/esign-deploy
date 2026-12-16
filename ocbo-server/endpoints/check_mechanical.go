package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func CheckMechanical(engine *gin.Engine, db *sql.DB) {
	var result string
	const endpoint = "check-mechanical/:param/fetch-data"
	const query = `SELECT 
	COUNT(mechanicalid) AS result 
	FROM mechanical 
	WHERE mechApplicationNo = ?`
	var values = []any{}
	var wildcards = []bool{false}
var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
