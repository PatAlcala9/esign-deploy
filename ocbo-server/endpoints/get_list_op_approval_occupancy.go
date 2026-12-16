package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetListOPApprovalOccupancy(engine *gin.Engine, db *sql.DB) {
	var result, result2 string
	const method = "get"
	// const name = "get-listopapproval-occupancy"
	const endpoint = "8b4522124dc77a61ff73"
	const query = `SELECT 
  IFNULL(o.controlNo, '') AS result, 
  IF(c.firstName IS NULL OR c.firstName = '', c.lastName, CONCAT(c.firstName, ' ', IF(c.middleInitial IS NULL OR c.middleInitial = '', '', CONCAT(c.middleInitial, '. ')), c.lastName) ) AS result2 
  FROM occupancy o 
  RIGHT JOIN customer c ON o.customerid = c.customerid 
  LEFT JOIN occupancydocflowtxn od ON o.occupancyid = od.occupancyreceivingid 
  RIGHT JOIN (SELECT occupancyreceivingid, MAX(occupancydocflowtxnid) AS latest_occupancydocflowtxnid FROM occupancydocflowtxn GROUP BY occupancyreceivingid) latest_doc ON od.occupancyreceivingid = latest_doc.occupancyreceivingid AND od.occupancydocflowtxnid = latest_doc.latest_occupancydocflowtxnid 
  WHERE (remarks = ? OR remarks = ?) AND od.is_approve = 0 ORDER BY od.txndate DESC`
	var value = []any{"FOR OCCUPANCY RECOMMENDING APPROVAL", "FOR ADDITIONAL ORDER OF PAYMENT RECOMMENDING APPROVAL"}
	var wildcards = []bool{false}
	var outputs = []string{"result", "result2"}
	var targets = []any{&result, &result2}

	functions.CreateApi(method, endpoint, query, value, wildcards, outputs, targets, engine, db)
}
