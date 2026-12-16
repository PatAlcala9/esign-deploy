package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func DeleteEsignLock(engine *gin.Engine, db *sql.DB) {
	// const endpoint = "delete-esignlock"
	const endpoint = "f78dea0eb4-59a376080e"
	const purpose = "Deleting eSign Lock"
	const query = "DELETE FROM esign_lock WHERE referenceNo = ?"
	const datacount = 1
	var types = []string{"string"}

	functions.CreateApiDelete(endpoint, datacount, query, types, purpose, engine, db)
}
