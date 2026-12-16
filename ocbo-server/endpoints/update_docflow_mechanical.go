package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func UpdateDocflowMechanical(engine *gin.Engine, db *sql.DB) {
	// const endpoint = "update-docflow-mechanical"
	const endpoint = "48e0a71f62-d465ed3536"
	const purpose = "Setting New Status"
	const query = `UPDATE mechanicaldocflowtxn 
	SET is_approve = 1 
	WHERE remarks = ? AND mechanicalid = (SELECT mechanicalid FROM mechanical WHERE mechApplicationNo = ?)`
	const datacount = 2
	var types = []string{"string", "string"}

	functions.CreateApiPost(endpoint, datacount, query, types, purpose, engine, db)
}
