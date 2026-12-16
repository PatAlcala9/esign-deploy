package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func DeleteEsignTransactions(engine *gin.Engine, db *sql.DB) {
	// const endpoint = "delete-esigntransactions"
	const endpoint = "f78dea0eb4-0636b91776"
	const purpose = "Deleting eSign Transactions"
	const query = "DELETE FROM esign_transactions WHERE referenceNo = ?"
	const datacount = 1
	var types = []string{"string"}

	functions.CreateApiDelete(endpoint, datacount, query, types, purpose, engine, db)
}
