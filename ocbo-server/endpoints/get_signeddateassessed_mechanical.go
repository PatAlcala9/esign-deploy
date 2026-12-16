package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetSignedDateAssessedMechanical(engine *gin.Engine, db *sql.DB) {
	var result string
	// const endpoint = "get-signeddateassessed-mechanical/:param/fetch-data"
	const endpoint = "d1abe72bab9358720de3/:param/d1abe72bab9358720de3"
	const query = `SELECT 
	IFNULL(txndate, '') AS result 
	FROM mechanicaldocflowtxn 
	WHERE mechanicalid = ? AND remarks = "FOR MECHANICAL ORDER OF PAYMENT APPROVAL"`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
