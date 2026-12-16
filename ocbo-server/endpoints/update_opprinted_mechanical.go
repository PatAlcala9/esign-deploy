package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func UpdateOpPrintedMechanical(engine *gin.Engine, db *sql.DB) {
	// const endpoint = "update-opprinted-mechanical"
	const endpoint = "48e0a71f62-6f0d9f6b57"
	const purpose = "Setting New Status"
	const query = `UPDATE mechanical_orderofpayment 
	SET popstransmitted = 1, is_release = 1 
	WHERE mechanicalid = ? AND for_approval = 1 AND is_paid = 0 AND is_approve = 1`
	const datacount = 1
	var types = []string{"int"}

	functions.CreateApiPost(endpoint, datacount, query, types, purpose, engine, db)
}
