package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetListOPRePrintingOccupancy(engine *gin.Engine, db *sql.DB) {
	var result, result2 string
	const method = "get"
	// const endpoint = "get-listopreprinting-occupancy"
	const endpoint = "70a6646fc9559aebfe66"
	const query = `SELECT DISTINCT 
  IFNULL(o.occupancyid, '') AS result, 
  IF(c.firstName IS NULL OR c.firstName = '', c.lastName, CONCAT(c.firstName, ' ', IF(c.middleInitial IS NULL OR c.middleInitial = '', '', CONCAT(c.middleInitial, '. ')), c.lastName) ) AS result2
  FROM occupancy o 
  JOIN customer c ON o.customerid = c.customerid 
  LEFT JOIN ref_occupancy_type rot ON o.ref_occupancy_typeid = rot.ref_occupancy_typeid 
  LEFT JOIN ref_occupancy ro ON rot.ref_occupancyid = ro.ref_occupancyid
  JOIN occupancydocflowtxn od ON o.occupancyid = od.occupancyreceivingid 
  RIGHT JOIN (SELECT occupancyreceivingid, MAX(occupancydocflowtxnid) AS latest_occupancydocflowtxnid FROM occupancydocflowtxn GROUP BY occupancyreceivingid) latest_doc ON od.occupancyreceivingid = latest_doc.occupancyreceivingid  AND od.occupancydocflowtxnid = latest_doc.latest_occupancydocflowtxnid
  WHERE remarks = ? AND is_approve = 0 ORDER BY o.controlNo ASC`
	var value = []any{"ORDER OF PAYMENT RELEASE FOR BUREAU OF FIRE"}
	var wildcards = []bool{false}
	var outputs = []string{"result", "result2"}
	var targets = []any{&result, &result2}

	functions.CreateApi(method, endpoint, query, value, wildcards, outputs, targets, engine, db)
}
