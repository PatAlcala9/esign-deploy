package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func CheckEsignTransaction(engine *gin.Engine, db *sql.DB) {
	var result string
	// const endpoint = "check-esigntransaction/:param/fetch-data"
		const endpoint = "64c815f47a10cebb3513/:param/64c815f47a10cebb3513"
	const query = `SELECT 
	COUNT(esign_transactionsid) AS result 
	FROM esign_transactions 
	WHERE referenceNo = ?`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
