package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func UpdateDocflowElectrical(engine *gin.Engine, db *sql.DB) {
	// const endpoint = "update-docflow-electrical"
	const endpoint = "48e0a71f62-0604d816c0"
	const purpose = "Setting New Status"
	const query = `UPDATE electricaldocflowtxn 
	SET is_approve = 1 
	WHERE remarks = ? AND electricalid = (SELECT electricalid FROM electrical WHERE electricalNo = ?)`
	const datacount = 2
	var types = []string{"string", "string"}

	functions.CreateApiPost(endpoint, datacount, query, types, purpose, engine, db)
}
