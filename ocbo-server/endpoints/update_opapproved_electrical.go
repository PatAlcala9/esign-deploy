package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func UpdateOpApprovedElectrical(engine *gin.Engine, db *sql.DB) {
	// const endpoint = "update-opapproved-electrical"
	const endpoint = "48e0a71f62-582dfc159b"
	const purpose = "Setting OP as Approved"
	const query = `UPDATE electrical_orderofpayment_new 
	SET is_approve = 1 
	WHERE electricalid = ? AND for_approval = 1 AND is_paid = 0`
	const datacount = 1
	var types = []string{"int"}

	functions.CreateApiPost(endpoint, datacount, query, types, purpose, engine, db)
}
