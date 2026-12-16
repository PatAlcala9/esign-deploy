package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func SaveLockData(engine *gin.Engine, db *sql.DB) {
	// const endpoint = "save-lockdata"
	const endpoint = "8c019ea819-531f73875c"
	const purpose = "Saving Lock Data"
	const query = `INSERT INTO esign_lock 
	(esign_lockid, referenceNo, lock_code) VALUES 
	(NULL, ?, ?)`
	const datacount = 2
	var types = []string{"int", "string"}

	functions.CreateApiPost(endpoint, datacount, query, types, purpose, engine, db)
}
