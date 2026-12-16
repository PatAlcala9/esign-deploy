package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func PostEsignTransaction(engine *gin.Engine, db *sql.DB) {
	// const endpoint = "post-esigntransaction"
	const endpoint = "4cd315b87a-781a6781ad"
	const purpose = "Posting Esign Transaction"
	const query = `INSERT INTO esign_transactions 
	(esign_transactionsid, esignid, referenceNo, date_signed) VALUES 
	(NULL, ?, ?, ?)`
	const datacount = 3
	var types = []string{"int", "string", "string"}

	functions.CreateApiPost(endpoint, datacount, query, types, purpose, engine, db)
}
