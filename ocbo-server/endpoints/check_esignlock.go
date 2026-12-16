package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func CheckEsignLock(engine *gin.Engine, db *sql.DB) {
	var result string
	// const endpoint = "check-esignlock/:param/fetch-data"
	const endpoint = "18864f0e595c1ac9227ff/:param/18864f0e595c1ac9227ff"
	const query = `SELECT 
	COUNT(esign_lockid) AS result 
	FROM esign_lock 
	WHERE referenceNo = ?`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
