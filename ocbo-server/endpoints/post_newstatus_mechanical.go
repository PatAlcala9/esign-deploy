package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func PostNewStatusMechanical(engine *gin.Engine, db *sql.DB) {
	// const endpoint = "post-newstatus-mechanical"
	const endpoint = "4cd315b87a-34b8064d45"
	const purpose = "Setting New Mechanical Status"
	const query = `INSERT INTO mechanicaldocflowtxn 
	(mechanicaldocflowtxnid, mechanicalid, txndate, remarks, is_tag, tagword, is_approve, employeeid, is_delete) VALUES 
	(NULL, ?, ?, ?, ?, ?, ?, ?, 0)`
	const datacount = 7
	var types = []string{"int", "string", "string", "string"}

	functions.CreateApiPost(endpoint, datacount, query, types, purpose, engine, db)
}
