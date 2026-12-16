package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func CheckIfApprovalOccupancy(engine *gin.Engine, db *sql.DB) {
	var result string
	// const endpoint = "check-ifapproval-occupancy/:param/:param2/fetch-data"
	const endpoint = "e9b9c18b8b915066aa83/:param/:param2/e9b9c18b8b915066aa83"
	const query = `SELECT 
	IFNULL(is_approve, 0) AS result 
	FROM occupancydocflowtxn 
	WHERE remarks = ? AND occupancyreceivingid = (SELECT occupancyid FROM occupancy WHERE controlNo = ?)`
	var values = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)
}
