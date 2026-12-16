package endpoints

import (
	"database/sql"
	"errors"
	"net/http"
	loaders "ocbo-server/loaders/shield"
	"strings"

	"github.com/gin-gonic/gin"
)

func PostFixPops(router *gin.Engine, db *sql.DB, dbpop *sql.DB) {
	router.POST("/api/fix-pops", func(c *gin.Context) {
		loaders.LoadHeaderShield(c)

		type PostOP struct {
			Data  string `json:"application"`
			Data2 string `json:"afnum"`
			Data3 string `json:"afext"`
			Data4 string `json:"date"`
		}
		var postOp PostOP
		if err := c.ShouldBindJSON(&postOp); err != nil {
			c.String(http.StatusBadRequest, "Invalid request body")
			return
		}

		var popsCount int
		var optn string
		var date string
		var datetime string
		var customerid int
		var name string
		var address string
		var employee string
		accountCodes := []string{}
		amounts := []string{}
		gflgu := []string{}
		gfdpwh := []string{}
		tfbo := []string{}

		// Check POPS Record

		countErr := dbpop.QueryRow("SELECT COUNT(OrderPayId) FROM orderpaydetail WHERE OPRefId = ?", postOp.Data).Scan(&popsCount)
		if countErr != nil {
			c.AbortWithError(http.StatusInternalServerError, countErr)
			c.String(http.StatusInternalServerError, countErr.Error())
			return
		}

		if popsCount > 0 {
			c.AbortWithError(http.StatusInternalServerError, errors.New("POPS record already exist"))
			c.String(http.StatusInternalServerError, "POPS record already exist")
			return
		}

		// Check OPTN

		optnCheckErr := db.QueryRow("SELECT DISTINCT IFNULL(optn, '') FROM electrical_orderofpayment_new WHERE electricalid = (SELECT electricalid FROM electrical WHERE electricalNo = ?)", postOp.Data).Scan(&optn)
		if optnCheckErr != nil {
			c.AbortWithError(http.StatusInternalServerError, optnCheckErr)
			c.String(http.StatusInternalServerError, optnCheckErr.Error())
			return
		}

		if optn == "" {
			newOptn := "M" + strings.ReplaceAll(optn, "-", "")
			optn = newOptn
		}

		// Get Date

		getDateErr := db.QueryRow("SELECT IFNULL(DATE_FORMAT(txndate, '%Y-%m-%d'), '') AS date, txndate FROM electricaldocflowtxn WHERE electricalid = (SELECT electricalid FROM electrical WHERE electricalNo = ?) AND is_tag = 95;", postOp.Data).Scan(&date, &datetime)
		if getDateErr != nil {
			c.AbortWithError(http.StatusInternalServerError, getDateErr)
			c.String(http.StatusInternalServerError, getDateErr.Error())
			return
		}

		// Get CustomerID

		getCusErr := db.QueryRow("SELECT customerid from electrical WHERE electricalNo = ?", postOp.Data).Scan(&customerid)
		if getCusErr != nil {
			c.AbortWithError(http.StatusInternalServerError, getCusErr)
			c.String(http.StatusInternalServerError, getCusErr.Error())
			return
		}

		// Get Name and Address

		getNameAddErr := db.QueryRow("SELECT IF(c.firstName IS NULL OR c.firstName = '', c.lastName, CONCAT(UPPER(c.firstName), ' ', IF(c.middleInitial IS NULL OR c.middleInitial = '', '', CONCAT(UPPER(c.middleInitial), '. ')), c.lastName) ) AS name, address FROM customer c WHERE customerid = ?", customerid).Scan(&name, &address)
		if getNameAddErr != nil {
			c.AbortWithError(http.StatusInternalServerError, getNameAddErr)
			c.String(http.StatusInternalServerError, getNameAddErr.Error())
			return
		}

		// Get Assessor

		getAssessorErr := db.QueryRow("SELECT DISTINCT e.employeename FROM electrical_orderofpayment_new o JOIN employee e ON o.assessedbyid = e.employeeid WHERE electricalid = (SELECT electricalid FROM electrical WHERE electricalNo = ?)", postOp.Data).Scan(&employee)
		if getAssessorErr != nil {
			c.AbortWithError(http.StatusInternalServerError, getAssessorErr)
			c.String(http.StatusInternalServerError, getAssessorErr.Error())
			return
		}

		// Get OP Data

		var accountcode string
		var amount, lgu, dpwh, bo string

		getOpData, getOpDataErr := db.Query("SELECT r.accountcode, o.amount, o.amt_Gflgu, o.amt_Gfdpwh, o.amt_Tfbo FROM electrical_orderofpayment_new o JOIN ref_bldgcomputationsheet r ON o.ref_bldgcomputationsheetid = r.ref_bldgcomputationsheetid WHERE o.electricalid = (SELECT electricalid FROM electrical WHERE electricalNo = ?)", postOp.Data)
		if getOpDataErr != nil {
			c.AbortWithError(http.StatusBadRequest, getOpDataErr)
			c.String(http.StatusBadRequest, getOpDataErr.Error())
			return
		}

		for getOpData.Next() {
			getOpDataErr2 := getOpData.Scan(&accountcode, &amount, &lgu, &dpwh, &bo)
			if getOpDataErr2 != nil {
				c.AbortWithError(http.StatusBadRequest, getOpDataErr2)
				c.String(http.StatusBadRequest, getOpDataErr2.Error())
				return
			}
			accountCodes = append(accountCodes, accountcode)
			amounts = append(amounts, amount)
			gfdpwh = append(gfdpwh, dpwh)
			gflgu = append(gflgu, lgu)
			tfbo = append(tfbo, bo)
		}

		// Posting Data

		var affected int

		for i := 0; i < len(amounts); i++ {
			dbinsertpops, dbinsertpopsErr := dbpop.Prepare(`INSERT INTO orderpaydetail (OrderPayId, OPRefId, OPSysId, OfficeCode, OPDate, OPValidDate, TranRefId, AcctRefId, AcctFullName, AcctAddress, AcctDetail1, AccountCode, OldAccountCode, AmountBasic, Amt_GFLGU, Amt_GFDPWH, Amt_TFBO, Amt_TF, AmountInt, AmountSurc, AppliedYr, AppliedQrtrFrm, AppliedQrtrTo, OPPostedBy, OPPostDate, OPPostSysId, AFNum, AFExt, IssueDate, Pay_For, PayHdr_PayHdrId, Optn, HeadFullName, HeadDesig, AssessedByFullName, AssessedByDesig) 
			VALUES (NULL, ?, 'IIPS', '8751', ?, NULL, '58.69.136.59', ?, ?, ?, NULL, ?, NULL, ?, ?, ?, ?, NULL, NULL, NULL, NULL, NULL, NULL, ?, ?, NULL, ?, ?, ?, NULL, 0, ?, NULL, NULL, NULL, NULL)`)
			if dbinsertpopsErr != nil {
				c.AbortWithError(http.StatusInternalServerError, dbinsertpopsErr)
				c.String(http.StatusInternalServerError, dbinsertpopsErr.Error())
				return
			}
			defer dbinsertpops.Close()

			dbinsertpopsExec, dbinsertpopsExecErr := dbinsertpops.Exec(postOp.Data, date, customerid, name, address, accountCodes[i], amounts[i], gflgu[i], gfdpwh[i], tfbo[i], employee, datetime, postOp.Data2, postOp.Data3, postOp.Data4, optn)
			if dbinsertpopsExecErr != nil {
				c.AbortWithError(http.StatusInternalServerError, dbinsertpopsExecErr)
				c.String(http.StatusInternalServerError, dbinsertpopsExecErr.Error())
				return
			}

			dbinsertpopsExecAffect, dbinsertpopsExecAffectErr := dbinsertpopsExec.RowsAffected()
			if dbinsertpopsExecAffectErr != nil {
				c.AbortWithError(http.StatusInternalServerError, dbinsertpopsExecAffectErr)
				c.String(http.StatusInternalServerError, dbinsertpopsExecAffectErr.Error())
				return
			}

			if dbinsertpopsExecAffect > 0 {
				affected++
			}

		}

		if affected == len(accountCodes) {
			c.String(http.StatusOK, "Success on Fixing POPS")
		} else {
			c.String(http.StatusInternalServerError, "Failed on Fixing POPS")
		}

	})
}
