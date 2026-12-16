package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func UpdateSignature(engine *gin.Engine, db *sql.DB) {
  // const endpoint = "update-signature"
	const endpoint = "48e0a71f62-87b0b0c8ee"
	const purpose = "Changing Signature"
	const query = `UPDATE esign 
	SET image = ? 
	WHERE employeeid = ?`
	const datacount = 2
	var types = []string{"string", "int"}

	functions.CreateApiPost(endpoint, datacount, query, types, purpose, engine, db)
}
