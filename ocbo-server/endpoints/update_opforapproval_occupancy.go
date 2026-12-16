package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func UpdateOpForApprovalOccupancy(engine *gin.Engine, db *sql.DB) {
	// const endpoint = "update-opforapproval-occupancy"
	const endpoint = "48e0a71f62-55f1420782"
	const purpose = "Updating OP for Approval"
	const query = `UPDATE occupancy_orderofpayment 
	SET is_approve = 0, is_release = 0, popstransmitted = 0 
	WHERE is_paid = 0 AND occupancyid = (SELECT occupancyid FROM occupancy WHERE controlNo = ?)`
	const datacount = 1
	var types = []string{"string"}

	functions.CreateApiPost(endpoint, datacount, query, types, purpose, engine, db)
}
