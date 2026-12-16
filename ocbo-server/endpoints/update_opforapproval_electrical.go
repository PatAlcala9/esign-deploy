package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func UpdateOpForApprovalElectrical(engine *gin.Engine, db *sql.DB) {
	// const endpoint = "update-opforapproval-electrical"
	const endpoint = "48e0a71f62-fec3115def"
	const purpose = "Updating OP for Approval"
	const query = `UPDATE electrical_orderofpayment_new 
	SET is_approve = 0, is_release = 0, popstransmitted = 0 
	WHERE is_paid = 0 AND electricalid = (SELECT electricalid FROM electrical WHERE electricalNo = ?)`
	const datacount = 1
	var types = []string{"string"}

	functions.CreateApiPost(endpoint, datacount, query, types, purpose, engine, db)
}
