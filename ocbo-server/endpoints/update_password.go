package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func UpdatePassword(engine *gin.Engine, db *sql.DB) {
  // const endpoint = "update-password"
	const endpoint = "48e0a71f62-2c08e8f588"
	const purpose = "Changing Password"
	const query = `UPDATE esign 
	SET password = ? 
	WHERE employeeid = ?`
	const datacount = 2
	var types = []string{"string", "string"}

	functions.CreateApiPost(endpoint, datacount, query, types, purpose, engine, db)
}
