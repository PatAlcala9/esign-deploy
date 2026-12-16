package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func CheckDocflowPrintingOccupancy(engine *gin.Engine, db *sql.DB) {
	var result string
	// const endpoint = "check-docflowprinting-occupancy/:param/:param2/fetch-data"
	const endpoint = "6b923b6527147ac1ef9c/:param/:param2/6b923b6527147ac1ef9c"
	const query = `SELECT 
	is_approve AS result 
	FROM occupancydocflowtxn 
	WHERE occupancyreceivingid = (SELECT occupancyid FROM occupancy WHERE controlNo = ?) and remarks = ?`
	var values = []any{}
	var wildcards = []bool{false, false}
	var outputs = []string{"result"}
	var targets = []any{&result}

	functions.CreateApiRow(endpoint, query, values, wildcards, outputs, targets, engine, db)

}
