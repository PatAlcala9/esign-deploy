package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetListOPPrintingElectrical(engine *gin.Engine, db *sql.DB) {
	var result, result2 string
	const method = "get"
	// const endpoint = "get-listopprinting-electrical"
	const endpoint = "3a6b7c295ec69763503d"
	const query = `SELECT 
  IFNULL(e.electricalno, '') AS result, 
  IF(c.firstName IS NULL OR c.firstName = '', c.lastName, CONCAT(c.firstName, ' ', IF(c.middleInitial IS NULL OR c.middleInitial = '', '', CONCAT(c.middleInitial, '. ')), c.lastName) ) AS result2 
  FROM iips.electrical e 
  LEFT JOIN iips.customer c ON e.customerid = c.customerid 
  RIGHT JOIN iips.ref_elec_occupancy ec ON e.ref_elec_occupancyid = ec.ref_elec_occupancyid 
  LEFT JOIN iips.electricaldocflowtxn ed ON e.electricalid = ed.electricalid 
  LEFT JOIN esign_transactions et ON e.electricalNo = et.referenceNo 
  RIGHT JOIN (SELECT electricalid, MAX(electricaldocflowtxnid) AS latest_electricaldocflowtxnid FROM electricaldocflowtxn GROUP BY electricalid) latest_doc ON ed.electricalid = latest_doc.electricalid AND ed.electricaldocflowtxnid = latest_doc.latest_electricaldocflowtxnid 
  WHERE remarks = ? AND is_approve = 0 ORDER BY e.electricalno ASC`
	var value = []any{"FOR ELECTRICAL ORDER OF PAYMENT PRINTING"}
	var wildcards = []bool{false}
	var outputs = []string{"result", "result2"}
	var targets = []any{&result, &result2}

	functions.CreateApi(method, endpoint, query, value, wildcards, outputs, targets, engine, db)
}
