package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func CheckPopsRecord(engine *gin.Engine, db *sql.DB) {
	var result string
	const endpoint = "check-popsrecord/:param/fetch-data"
	const query = `SELECT 
	COUNT(OrderPayId) AS result 
	FROM orderpaydetail 
	WHERE oprefid = ?`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
