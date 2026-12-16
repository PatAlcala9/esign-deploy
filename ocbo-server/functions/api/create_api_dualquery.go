package functions

import (
	"database/sql"
	"fmt"
	"net/http"
	loaders "ocbo-server/loaders/shield"
	"strings"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func CreateApiDualQuery(endpoint string, queries []string, values []any, output string, target *string, router *gin.Engine, db *sql.DB) {
	var intFirstResult int
	var stringFirstResult string
	router.GET("/api/"+endpoint, func(c *gin.Context) {
		loaders.LoadHeaderShield(c)

		param := c.Param("param")
		fmt.Println(queries[0])

		if strings.Contains(strings.ToUpper(queries[0]), "COUNT") {
			err := db.QueryRow(queries[0], param).Scan(&intFirstResult)
			if err != nil {
				c.AbortWithError(http.StatusBadRequest, err)
				c.String(http.StatusBadRequest, err.Error())
				return
			}
			fmt.Println(intFirstResult)

			if intFirstResult != 0 {
				err := db.QueryRow(queries[1], param).Scan(&target)
				if err != nil {
					c.AbortWithError(http.StatusBadRequest, err)
					c.String(http.StatusBadRequest, err.Error())
					return
				}

				c.JSON(http.StatusOK, gin.H{
					"result": output,
				})
			} else {
				c.JSON(http.StatusBadRequest, gin.H{
					"result": intFirstResult,
				})
			}
		} else {
			err := db.QueryRow(queries[0], param).Scan(&stringFirstResult)
			if err != nil {
				c.AbortWithError(http.StatusBadRequest, err)
				c.String(http.StatusBadRequest, err.Error())
				return
			}

			if stringFirstResult != "" {
				err := db.QueryRow(queries[1], param).Scan(&target)
				if err != nil {
					c.AbortWithError(http.StatusBadRequest, err)
					c.String(http.StatusBadRequest, err.Error())
					return
				}

				c.JSON(http.StatusOK, gin.H{
					"result": output,
				})
			} else {
				c.JSON(http.StatusBadRequest, gin.H{
					"result": stringFirstResult,
				})
			}
		}

	})
}

// case "check-qr":
// 			var count int
// 			err := db.QueryRow("SELECT COUNT(esignid) AS result FROM esign WHERE SUBSTR(signature, 36) = ?", data).Scan(&count)
// 			if err != nil {
// 				c.AbortWithError(http.StatusBadRequest, err)
// 				c.String(http.StatusBadRequest, err.Error())
// 				return
// 			}
// 			if count > 0 {
// 				err := db.QueryRow("SELECT IFNULL(e.employeename, '') AS result FROM esign es JOIN employee e ON es.employeeid = e.employeeid WHERE SUBSTR(signature, 36) = ?", data).Scan(&result)
// 				if err != nil {
// 					c.AbortWithError(http.StatusBadRequest, err)
// 					c.String(http.StatusBadRequest, err.Error())
// 					return
// 				}

// 				c.JSON(http.StatusOK, gin.H{
// 					"result": result,
// 				})
// 			} else {
// 				c.JSON(http.StatusBadRequest, gin.H{
// 					"result": count,
// 				})
// 			}
