package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetSignedDate(engine *gin.Engine, db *sql.DB) {
	var result string
	// const endpoint = "get-signeddate/:param/:param2/fetch-data"
	const endpoint = "d31b9704d7c5d43704b6/:param/:param2/d31b9704d7c5d43704b6"
	const query = `SELECT 
	IFNULL(date_signed, '') AS result 
	FROM esign_transactions 
	WHERE esignid = ? AND referenceNo = ?`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
