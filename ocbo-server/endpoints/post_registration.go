package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func PostRegistration(engine *gin.Engine, db *sql.DB) {
	// const endpoint = "post-registration"
	const endpoint = "4cd315b87a-31cb2f5dcb"
	const purpose = "Registration"
	const query = `INSERT INTO esign 
 	(esignid, employeeid, password, signature, image) VALUES 
 	(NULL, ?, ?, ?, ?)`
	const datacount = 4
	var types = []string{"int", "string", "string", "string"}

	functions.CreateApiPost(endpoint, datacount, query, types, purpose, engine, db)
}
