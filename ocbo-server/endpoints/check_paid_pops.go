package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func CheckPaidPops(engine *gin.Engine, db *sql.DB) {
	var result string
	const endpoint = "check-paid-pops/:param/fetch-data"
	const query = `SELECT 
	IF(COUNT(AFNum) > 0, 1, 0) AS result 
	FROM orderpaydetail 
	WHERE OPRefId = ?`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
