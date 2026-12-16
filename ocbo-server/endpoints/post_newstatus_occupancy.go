package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func PostNewStatusOccupancy(engine *gin.Engine, db *sql.DB) {
	// const endpoint = "post-newstatus-occupancy"
	const endpoint = "4cd315b87a-8f2df1a3b4"
	const purpose = "Setting New Status"
	const query = `INSERT INTO occupancydocflowtxn 
	(occupancydocflowtxnid, occupancyreceivingid, txndate, remarks, is_tag, tagword, is_approve, employeeid, is_compliance, comments) VALUES 
	(NULL, ?, ?, ?, ?, ?, ?, ?, 0, NULL)`
	const datacount = 7
	var types = []string{"int", "string", "string", "string"}

	functions.CreateApiPost(endpoint, datacount, query, types, purpose, engine, db)
}
