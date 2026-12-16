package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetOPDetailsOccupancy(engine *gin.Engine, db *sql.DB) {
	var result, result2, result3, result4, result5, result6 string
	const method = "get"
	// const name = "get-opdetails-occupancy"
	const endpoint = "185caa987eba4376ba0d/:param/185caa987eba4376ba0d"
	const query = `SELECT 
	IFNULL(r.locationofconstruction, '') AS result, 
	IFNULL(CONCAT(ro.occupancy, ' - ', rot.occupancyType), '') AS result2, 
	IFNULL(em.employeename, '') AS result3, 
	IFNULL(o.amount, '') AS result4, 
	IFNULL(o.assessedDate, '') AS result5, 
	IFNULL(oc.occupancyid, 0) AS result6
	FROM occupancy oc 
	LEFT JOIN receiving r ON oc.bldgApplicationNo = r.applicationNo 
	JOIN ref_occupancy_type rot ON oc.ref_occupancy_typeid = rot.ref_occupancy_typeid JOIN ref_occupancy ro ON rot.ref_occupancyid  = ro.ref_occupancyid JOIN occupancy_orderofpayment o ON oc.occupancyid = o.occupancyid JOIN employee em ON o.assessedbyid = em.employeeid 
	WHERE oc.controlNo = ?`
	var value = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result", "result2", "result3", "result4", "result5", "result6"}
	var targets = []any{&result, &result2, &result3, &result4, &result5, &result6}

	functions.CreateApi(method, endpoint, query, value, wildcards, outputs, targets, engine, db)
}
