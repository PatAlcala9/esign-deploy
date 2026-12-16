package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func UpdateOpApprovedOccupancy(engine *gin.Engine, db *sql.DB) {
	// const endpoint = "update-opapproved-occupancy"
	const endpoint = "48e0a71f62-9c440c5a04"
	const purpose = "Setting OP as Approved"
	const query = `UPDATE occupancy_orderofpayment 
	SET is_approve = 1 
	WHERE occupancyid = ? AND for_approval = 1 AND is_paid = 0`
	const datacount = 1
	var types = []string{"int"}

	functions.CreateApiPost(endpoint, datacount, query, types, purpose, engine, db)
}
