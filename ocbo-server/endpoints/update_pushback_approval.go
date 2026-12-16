package endpoints

import (
	"database/sql"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	loaders "ocbo-server/loaders/shield"

	"github.com/gin-gonic/gin"
)

func UpdatePushBackApproval(router *gin.Engine, db *sql.DB) {
	router.POST("/api/returnto-approval", func(c *gin.Context) {
		loaders.LoadHeaderShield(c)

		type PostOP struct {
			Data string `json:"application"`
		}
		var postOp PostOP
		if err := c.ShouldBindJSON(&postOp); err != nil {
			c.String(http.StatusBadRequest, "Invalid request body")
			return
		}

		resp, err := http.Get("https://gateway.davaocity.gov.ph/api/pops/voidOP.ashx?oprefid=" + postOp.Data)
		if err != nil {
			c.AbortWithError(http.StatusBadRequest, err)
			c.String(http.StatusBadRequest, err.Error())
			return
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			c.AbortWithError(http.StatusInternalServerError, err)
			c.String(http.StatusInternalServerError, err.Error())
			return
		}

		var bodyString = string(body)

		if strings.Contains(bodyString, "paid") {
			c.AbortWithError(http.StatusInternalServerError, errors.New(string(body)))
			c.String(http.StatusInternalServerError, string(body))
			return
		}

		currentTime := time.Now()
		var id int
		idErr := db.QueryRow("SELECT electricalid FROM electrical WHERE electricalNo = ?", postOp.Data).Scan(&id)
		if idErr != nil {
			c.AbortWithError(http.StatusInternalServerError, errors.New("No electrical record found"))
			c.String(http.StatusInternalServerError, "No electrical record found")
			return
		}

		// const query = "DELETE FROM esign_transactions WHERE referenceNo = ?"

		dbdeletetra, dbdeletetraErr := db.Prepare("DELETE FROM esign_transactions WHERE referenceNo = ?")
		if dbdeletetraErr != nil {
			c.AbortWithError(http.StatusInternalServerError, dbdeletetraErr)
			c.String(http.StatusInternalServerError, dbdeletetraErr.Error())
			return
		}
		defer dbdeletetra.Close()

		dbdeletetraExec, dbdeletetraExecErr := dbdeletetra.Exec(postOp.Data)
		if dbdeletetraExecErr != nil {
			c.AbortWithError(http.StatusInternalServerError, dbdeletetraExecErr)
			c.String(http.StatusInternalServerError, dbdeletetraExecErr.Error())
			return
		}

		_, dbdeletetraExecAffectErr := dbdeletetraExec.RowsAffected()
		if dbdeletetraExecAffectErr != nil {
			c.AbortWithError(http.StatusInternalServerError, dbdeletetraExecAffectErr)
			c.String(http.StatusInternalServerError, dbdeletetraExecAffectErr.Error())
			return
		}

		// if dbdeletetraExecAffect < 0 {
		// 	// c.AbortWithError(http.StatusInternalServerError, dbdeletetraExecAffectErr)
		// 	// c.String(http.StatusInternalServerError, dbdeletetraExecAffectErr.Error())
		// 	// return
		// }

		// const query = "DELETE FROM esign_lock WHERE referenceNo = ?"

		dbdeletelock, dbdeletelockErr := db.Prepare("DELETE FROM esign_lock WHERE referenceNo = ?")
		if dbdeletelockErr != nil {
			c.AbortWithError(http.StatusInternalServerError, dbdeletelockErr)
			c.String(http.StatusInternalServerError, dbdeletelockErr.Error())
			return
		}
		defer dbdeletelock.Close()

		dbdeletelockExec, dbdeletelockExecErr := dbdeletelock.Exec(postOp.Data)
		if dbdeletelockExecErr != nil {
			c.AbortWithError(http.StatusInternalServerError, dbdeletelockExecErr)
			c.String(http.StatusInternalServerError, dbdeletelockExecErr.Error())
			return
		}

		_, dbdeletelockExecAffectErr := dbdeletelockExec.RowsAffected()
		if dbdeletelockExecAffectErr != nil {
			c.AbortWithError(http.StatusInternalServerError, dbdeletelockExecAffectErr)
			c.String(http.StatusInternalServerError, dbdeletelockExecAffectErr.Error())
			return
		}

		// if dbdeletelockExecAffect > 0 {
		// 	c.String(http.StatusOK, "Success on Returning to Approval")
		// } else {
		// 	c.AbortWithError(http.StatusInternalServerError, dbdeletelockExecAffectErr)
		// 	c.String(http.StatusInternalServerError, dbdeletelockExecAffectErr.Error())
		// 	return
		// }

		dbupdateop, dbupdateopErr := db.Prepare("UPDATE electrical_orderofpayment_new SET is_approve = 0, is_release = 0, popstransmitted = 0 WHERE is_paid = 0 AND electricalid = (SELECT electricalid FROM electrical WHERE electricalNo = ?)")
		if dbupdateopErr != nil {
			c.AbortWithError(http.StatusInternalServerError, dbupdateopErr)
			c.String(http.StatusInternalServerError, dbupdateopErr.Error())
			return
		}
		defer dbupdateop.Close()

		dbupdateopExec, dbupdateopExecErr := dbupdateop.Exec(postOp.Data)
		if dbupdateopExecErr != nil {
			c.AbortWithError(http.StatusInternalServerError, dbupdateopExecErr)
			c.String(http.StatusInternalServerError, dbupdateopExecErr.Error())
			return
		}

		_, dbupdateopExecAffectErr := dbupdateopExec.RowsAffected()
		if dbupdateopExecAffectErr != nil {
			c.AbortWithError(http.StatusInternalServerError, dbupdateopExecAffectErr)
			c.String(http.StatusInternalServerError, dbupdateopExecAffectErr.Error())
			return
		}

		// if dbupdateopExecAffect < 0 {
		// 	// c.AbortWithError(http.StatusInternalServerError, dbupdateopExecAffectErr)
		// 	// c.String(http.StatusInternalServerError, dbupdateopExecAffectErr.Error())
		// 	// return
		// }

		// const query = `INSERT INTO electricaldocflowtxn
		// (electricaldocflowtxnid, electricalid, txndate, remarks, comments, is_tag, tagword, is_approve, employeeid, is_delete) VALUES
		// (NULL, ?, ?, ?, NULL, ?, ?, ?, ?, 0)`

		dbinsertdoc, dbinsertdocErr := db.Prepare("INSERT INTO electricaldocflowtxn (electricaldocflowtxnid, electricalid, txndate, remarks, comments, is_tag, tagword, is_approve, employeeid, is_delete) VALUES (NULL, ?, ?, ?, NULL, ?, ?, ?, ?, 0)")
		if dbinsertdocErr != nil {
			c.AbortWithError(http.StatusInternalServerError, dbinsertdocErr)
			c.String(http.StatusInternalServerError, dbinsertdocErr.Error())
			return
		}
		defer dbinsertdoc.Close()

		dbinsertdocExec, dbinsertdocExecErr := dbinsertdoc.Exec(id, currentTime.Format("2006-01-02 15:04:05"), "ELECTRICAL ORDER OF PAYMENT VOIDED", "173", "ELECOPVOIDED", "1", "2")
		if dbinsertdocExecErr != nil {
			c.AbortWithError(http.StatusInternalServerError, dbinsertdocExecErr)
			c.String(http.StatusInternalServerError, dbinsertdocExecErr.Error())
			return
		}

		_, dbinsertdocExecAffectErr := dbinsertdocExec.RowsAffected()
		if dbinsertdocExecAffectErr != nil {
			c.AbortWithError(http.StatusInternalServerError, dbinsertdocExecAffectErr)
			c.String(http.StatusInternalServerError, dbinsertdocExecAffectErr.Error())
			return
		}

		// if dbinsertdocExecAffect2 == 0 {
		// 	// c.AbortWithError(http.StatusInternalServerError, dbinsertdocExecAffectErr2)
		// 	// c.String(http.StatusInternalServerError, dbinsertdocExecAffectErr2.Error())
		// 	// return
		// }

		dbupdatedocprint, dbupdatedocprintErr := db.Prepare("UPDATE electricaldocflowtxn SET is_approve = 1 WHERE remarks = 'FOR ELECTRICAL ORDER OF PAYMENT PRINTING' AND electricalid = (SELECT electricalid FROM electrical WHERE electricalNo = ?)")
		if dbupdatedocprintErr != nil {
			c.AbortWithError(http.StatusInternalServerError, dbupdatedocprintErr)
			c.String(http.StatusInternalServerError, dbupdatedocprintErr.Error())
			return
		}
		defer dbupdatedocprint.Close()

		dbupdatedocprintExec, dbupdatedocprintExecErr := dbupdatedocprint.Exec(postOp.Data)
		if dbupdatedocprintExecErr != nil {
			c.AbortWithError(http.StatusInternalServerError, dbupdatedocprintExecErr)
			c.String(http.StatusInternalServerError, dbupdatedocprintExecErr.Error())
			return
		}

		_, dbupdatedocprintExecAffectErr := dbupdatedocprintExec.RowsAffected()
		if dbupdatedocprintExecAffectErr != nil {
			c.AbortWithError(http.StatusInternalServerError, dbupdatedocprintExecAffectErr)
			c.String(http.StatusInternalServerError, dbupdatedocprintExecAffectErr.Error())
			return
		}

		// if dbupdatedocprintExecAffect < 0 {
		// 	// c.AbortWithError(http.StatusInternalServerError, dbupdatedocprintExecAffectErr)
		// 	// c.String(http.StatusInternalServerError, dbupdatedocprintExecAffectErr.Error())
		// 	// return
		// }

		// await updateDocflow(division, application, 'FOR ELECTRICAL OFFICIAL RECEIPT VALIDATION')

		dbupdatedocval, dbupdatedocvalErr := db.Prepare("UPDATE electricaldocflowtxn SET is_approve = 1 WHERE remarks = 'FOR ELECTRICAL OFFICIAL RECEIPT VALIDATION' AND electricalid = (SELECT electricalid FROM electrical WHERE electricalNo = ?)")
		if dbupdatedocvalErr != nil {
			c.AbortWithError(http.StatusInternalServerError, dbupdatedocvalErr)
			c.String(http.StatusInternalServerError, dbupdatedocvalErr.Error())
			return
		}
		defer dbupdatedocval.Close()

		dbupdatedocvalExec, dbupdatedocvalExecErr := dbupdatedocval.Exec(postOp.Data)
		if dbupdatedocvalExecErr != nil {
			c.AbortWithError(http.StatusInternalServerError, dbupdatedocvalExecErr)
			c.String(http.StatusInternalServerError, dbupdatedocvalExecErr.Error())
			return
		}

		_, dbupdatedocvalExecAffectErr := dbupdatedocvalExec.RowsAffected()
		if dbupdatedocvalExecAffectErr != nil {
			c.AbortWithError(http.StatusInternalServerError, dbupdatedocvalExecAffectErr)
			c.String(http.StatusInternalServerError, dbupdatedocvalExecAffectErr.Error())
			return
		}

		// if dbupdatedocvalExecAffect < 0 {
		// 	// c.AbortWithError(http.StatusInternalServerError, dbupdatedocvalExecAffectErr)
		// 	// c.String(http.StatusInternalServerError, dbupdatedocvalExecAffectErr.Error())
		// 	// return
		// }

		// if dbinsertdocExecAffect < 0 {
		// 	// c.AbortWithError(http.StatusInternalServerError, dbinsertdocExecAffectErr)
		// 	// c.String(http.StatusInternalServerError, dbinsertdocExecAffectErr.Error())
		// 	// return
		// }

		dbinsertdoc2, dbinsertdocErr2 := db.Prepare("INSERT INTO electricaldocflowtxn (electricaldocflowtxnid, electricalid, txndate, remarks, comments, is_tag, tagword, is_approve, employeeid, is_delete) VALUES (NULL, ?, ?, ?, NULL, ?, ?, ?, ?, 0)")
		if dbinsertdocErr2 != nil {
			c.AbortWithError(http.StatusInternalServerError, dbinsertdocErr2)
			c.String(http.StatusInternalServerError, dbinsertdocErr2.Error())
			return
		}
		defer dbinsertdoc2.Close()

		dbinsertdocExec2, dbinsertdocExecErr2 := dbinsertdoc2.Exec(id, currentTime.Format("2006-01-02 15:04:05"), "FOR ELECTRICAL ORDER OF PAYMENT APPROVAL", "94", "ELECOPAPPROVE", "0", "2")
		if dbinsertdocExecErr2 != nil {
			c.AbortWithError(http.StatusInternalServerError, dbinsertdocExecErr2)
			c.String(http.StatusInternalServerError, dbinsertdocExecErr2.Error())
			return
		}

		dbinsertdocExecAffect, dbinsertdocExecAffectErr2 := dbinsertdocExec2.RowsAffected()
		if dbinsertdocExecAffectErr2 != nil {
			c.AbortWithError(http.StatusInternalServerError, dbinsertdocExecAffectErr2)
			c.String(http.StatusInternalServerError, dbinsertdocExecAffectErr2.Error())
			return
		}

		if dbinsertdocExecAffect > 0 {
			c.String(http.StatusOK, "Success on Pushing Back to Approval")
		} else {
			c.String(http.StatusInternalServerError, "Failed on Pushing Back to Approval")
		}

	})
}
