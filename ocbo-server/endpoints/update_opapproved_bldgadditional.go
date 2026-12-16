package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func UpdateOpApprovedBldgAdditional(engine *gin.Engine, db *sql.DB) {
	// const endpoint = "update-opapproved-bldgadditional"
	const endpoint = "48e0a71f62-b8a40f9b8c"
	const purpose = "Updating OP for Approval"
	const query = `UPDATE building_orderofpayment 
	SET is_approve = 1 
	WHERE occupancyid = ? AND for_approval = 1 AND is_paid = 0`
	const datacount = 1
	var types = []string{"int"}

	functions.CreateApiPost(endpoint, datacount, query, types, purpose, engine, db)
}
