package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetEsignIdByName(engine *gin.Engine, db *sql.DB) {
	var result string
	const endpoint = "get-esignid-byname/:param/fetch-data"
	const query = `SELECT 
	IFNULL(esignid, 0) AS result 
	FROM esign 
	WHERE employeeid = (SELECT employeeid FROM employee WHERE employeename = ?)`
	var value = []any{1}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, value, wildcards, outputs, targets, engine, db)
}
