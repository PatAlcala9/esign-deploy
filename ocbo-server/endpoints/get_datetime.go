package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetDateTime(engine *gin.Engine, db *sql.DB) {
	const method = "get"
	const endpoint = "9b8252593c09cbd0533d"

	functions.CreateApiDateTime(endpoint, engine, db)
}
