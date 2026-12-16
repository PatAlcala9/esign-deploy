package endpoints

import (
	"database/sql"
	functions "ocbo-server/functions/api"

	"github.com/gin-gonic/gin"
)

func GetListOPApprovalMechanical(engine *gin.Engine, db *sql.DB) {
	var result, result2 string
	const method = "get"
	// const name = "get-listopapproval-mechanical"
	const endpoint = "ecb4eff422707e15cc1f"
	const query = `SELECT 
  IFNULL(m.mechApplicationNo, '') AS result, 
  IF(c.firstName IS NULL OR c.firstName = '', c.lastName, CONCAT(c.firstName, ' ', IF(c.middleInitial IS NULL OR c.middleInitial = '', '', CONCAT(c.middleInitial, '. ')), c.lastName) ) AS result2 
  FROM mechanical m 
  LEFT JOIN customer c ON m.customerid = c.customerid 
  LEFT JOIN mechanicaldocflowtxn md ON m.mechanicalid = md.mechanicalid 
  RIGHT JOIN (SELECT mechanicalid, MAX(mechanicaldocflowtxnid) AS latest_mechanicaldocflowtxnid FROM mechanicaldocflowtxn GROUP BY mechanicalid) latest_doc ON md.mechanicalid = latest_doc.mechanicalid AND md.mechanicaldocflowtxnid = latest_doc.latest_mechanicaldocflowtxnid 
  WHERE remarks = ? AND is_approve = 0 ORDER BY md.txndate ASC`
	var value = []any{"FOR MECHANICAL ORDER OF PAYMENT APPROVAL"}
	var wildcards = []bool{false}
	var outputs = []string{"result", "result2"}
	var targets = []any{&result, &result2}

	functions.CreateApi(method, endpoint, query, value, wildcards, outputs, targets, engine, db)
}
