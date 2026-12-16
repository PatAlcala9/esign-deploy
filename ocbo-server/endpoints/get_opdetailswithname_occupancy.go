package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetOPDetailsWithNameOccupancy(engine *gin.Engine, db *sql.DB) {
	var result, result2, result3, result4, result5, result6, result7 string
	const method = "get"
	// const name = "get-opdetailswithname-occupancy"
	const endpoint = "28f6c55c9123e46460ff/:param/28f6c55c9123e46460ff"
	const query = `SELECT 
	IFNULL(r.locationofconstruction, '') AS result, 
	IFNULL(CONCAT(ro.occupancy, ' - ', rot.occupancyType), '') AS result2, 
	IFNULL(em.employeename, '') AS result3, 
	IFNULL(o.amount, '') AS result4, 
	IFNULL(o.assessedDate, '') AS result5, 
	IFNULL(oc.occupancyid, 0) AS result6, 
  IF(c.firstName IS NULL OR c.firstName = '', c.lastName, CONCAT(c.firstName, ' ', IF(c.middleInitial IS NULL OR c.middleInitial = '', '', CONCAT(c.middleInitial, '. ')), c.lastName)) AS result7 
	FROM occupancy oc 
  LEFT JOIN receiving r ON oc.bldgApplicationNo = r.applicationNo 
  LEFT JOIN ref_occupancy_type rot ON oc.ref_occupancy_typeid = rot.ref_occupancy_typeid 
  LEFT JOIN ref_occupancy ro ON rot.ref_occupancyid  = ro.ref_occupancyid 
  LEFT JOIN occupancy_orderofpayment o ON oc.occupancyid = o.occupancyid 
  LEFT JOIN employee em ON o.assessedbyid = em.employeeid 
  LEFT JOIN customer c ON oc.customerid = c.customerid 
	WHERE oc.controlNo = ?`
	var value = []any{}
	var wildcards = []bool{false}
	var outputs = []string{"result", "result2", "result3", "result4", "result5", "result6", "result7"}
	var targets = []any{&result, &result2, &result3, &result4, &result5, &result6, &result7}

	functions.CreateApi(method, endpoint, query, value, wildcards, outputs, targets, engine, db)
}
