package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func CheckStatusPopsLocal(engine *gin.Engine, db *sql.DB) {
	var result, result2 string
	// const endpoint = "check-statuspops-local/:param/fetch-data"
	const endpoint = "1431ee20d8f6a0a03c74/:param/1431ee20d8f6a0a03c74"
	const query = `SELECT 
	COUNT(OrderPayId) AS result, 
	COUNT(AFNum) AS result2 
	FROM orderpaydetail 
	WHERE oprefid = ?`
	var values = []any{}
	var wildcards = []bool{false, false}
	var outputs = []string{"result", "result2"}
	var targets = []any{&result, &result2}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
