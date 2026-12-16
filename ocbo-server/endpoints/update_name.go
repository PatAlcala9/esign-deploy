package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func UpdateName(engine *gin.Engine, db *sql.DB) {
  // const endpoint = "update-name"
	const endpoint = "48e0a71f62-66874b9687"
	const purpose = "Changing Name"
	const query = `UPDATE employee 
	SET employeename = ? 
	WHERE employeeid = ?`
	const datacount = 2
	var types = []string{"string","int"}

	functions.CreateApiPost(endpoint, datacount, query, types, purpose, engine, db)
}
