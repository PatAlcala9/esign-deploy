package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetSignatureImage(engine *gin.Engine, db *sql.DB) {
	var result string
	// const endpoint = "get-signatureimage/:param/fetch-data"
	const endpoint = "8a69ed635862b0554748/:param/8a69ed635862b0554748"
	const query = `SELECT 
	IFNULL(image, '') AS result 
	FROM esign 
	WHERE employeeid = ?`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
