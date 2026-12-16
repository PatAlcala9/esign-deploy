package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetEsignId(engine *gin.Engine, db *sql.DB) {
	var result string
	const endpoint = "773ed4450f9a5809fad7/:param/773ed4450f9a5809fad7"
	const query = `SELECT 
	IFNULL(esignid, 0) AS result 
	FROM esign 
	WHERE employeeid = ?`
	var value = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, value, wildcards, outputs, targets, engine, db)
}
