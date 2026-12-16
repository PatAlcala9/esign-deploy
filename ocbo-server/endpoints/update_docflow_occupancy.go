package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func UpdateDocflowOccupancy(engine *gin.Engine, db *sql.DB) {
	// const endpoint = "update-docflow-occupancy"
	const endpoint = "48e0a71f62-12e025162c"
	const purpose = "Setting New Status"
	const query = `UPDATE occupancydocflowtxn 
	SET is_approve = 1 
	WHERE remarks = ? AND occupancyreceivingid = (SELECT occupancyid FROM occupancy WHERE controlNo = ?)`
	const datacount = 2
	var types = []string{"string", "string"}

	functions.CreateApiPost(endpoint, datacount, query, types, purpose, engine, db)
}
