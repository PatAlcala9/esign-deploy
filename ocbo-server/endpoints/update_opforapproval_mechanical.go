package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func UpdateOpForApprovalMechanical(engine *gin.Engine, db *sql.DB) {
	// const endpoint = "update-opforapproval-mechanical"
		const endpoint = "48e0a71f62-2a0be34424"
	const purpose = "Updating OP for Approval"
	const query = `UPDATE mechanical_orderofpayment 
	SET is_approve = 0, is_release = 0, popstransmitted = 0 
	WHERE is_paid = 0 AND mechanicalid = (SELECT mechanicalid FROM mechanical WHERE mechApplicationNo = ?)`
	const datacount = 1
	var types = []string{"string"}

	functions.CreateApiPost(endpoint, datacount, query, types, purpose, engine, db)
}
