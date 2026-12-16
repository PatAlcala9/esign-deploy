package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func CheckConnection(engine *gin.Engine, db *sql.DB) {
	const method = "get"
	// const name = "check-connection"
	const endpoint = "3e9e21e59c08b2d5780b"
	const query = "SELECT 1 AS result"
	var output = gin.H{"result": true}
	var error = gin.H{"result": false}

	functions.CreateApiConnection(method, endpoint, query, output, error, engine, db)
}
