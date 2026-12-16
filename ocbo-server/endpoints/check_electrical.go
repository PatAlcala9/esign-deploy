package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func CheckElectrical(engine *gin.Engine, db *sql.DB) {
	var result string
	// const endpoint = "check-electrical/:param/fetch-data"
	const endpoint = "b5ed34d7d9b827dbd966/:param/b5ed34d7d9b827dbd966"
	const query = `SELECT 
	COUNT(electricalid) AS result 
	FROM electrical 
	WHERE electricalNo = ?`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
