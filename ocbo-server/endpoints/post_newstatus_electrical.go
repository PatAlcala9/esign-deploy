package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func PostNewStatusElectrical(engine *gin.Engine, db *sql.DB) {
	// const endpoint = "post-newstatus-electrical"
	const endpoint = "4cd315b87a-901cde1e64"
	const purpose = "Setting New Electrical Status"
	const query = `INSERT INTO electricaldocflowtxn 
	(electricaldocflowtxnid, electricalid, txndate, remarks, comments, is_tag, tagword, is_approve, employeeid, is_delete) VALUES 
	(NULL, ?, ?, ?, NULL, ?, ?, ?, ?, 0)`
	const datacount = 7
	var types = []string{"int", "string", "string", "string", "string", "string", "string"}

	functions.CreateApiPost(endpoint, datacount, query, types, purpose, engine, db)
}
