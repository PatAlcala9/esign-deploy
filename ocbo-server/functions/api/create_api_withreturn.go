package functions

import (
	"database/sql"
	"fmt"
	loaders "ocbo-server/loaders/shield"

	// "strconv"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func CreateApiWithReturn(endpoint string, query string, value []any, wildcards []bool, output []string, target []any, router *gin.Engine, db *sql.DB) string {
	var result string
	router.GET("/api/"+endpoint, func(c *gin.Context) {
		loaders.LoadHeaderShield(c)

		param := c.Param("param")
		param2 := c.Param("param2")
		param3 := c.Param("param3")
		param4 := c.Param("param4")

		var err error
		var queryParams []any
		if param != "" {
			if len(wildcards) > 0 && wildcards[0] {
				queryParams = append(queryParams, "%"+param+"%")
			} else {
				queryParams = append(queryParams, param)
			}
		}
		if param2 != "" {
			if len(wildcards) > 1 && wildcards[1] {
				queryParams = append(queryParams, "%"+param2+"%")
			} else {
				queryParams = append(queryParams, param2)
			}
		}
		if param3 != "" {
			if len(wildcards) > 2 && wildcards[2] {
				queryParams = append(queryParams, "%"+param3+"%")
			} else {
				queryParams = append(queryParams, param3)
			}
		}
		if param4 != "" {
			if len(wildcards) > 3 && wildcards[3] {
				queryParams = append(queryParams, "%"+param4+"%")
			} else {
				queryParams = append(queryParams, param4)
			}
		}

		if len(queryParams) > 0 {
			err = db.QueryRow(query, queryParams...).Scan(target...)
		} else {
			err = db.QueryRow(query, value...).Scan(target...)
		}
		var noRows bool
		if err != nil {
			if err == sql.ErrNoRows {
				noRows = true
			} else {
				// c.AbortWithError(http.StatusBadRequest, err)
				// c.String(http.StatusBadRequest, err.Error())
				// return
				result = ""
			}
		}
		if noRows {
			result = ""
		} else {
			// output := gin.H{"result": target[0]}
			// for i, t := range target[1:] {
			// 	output["result"+strconv.Itoa(i+2)] = t
			// }
			// c.JSON(http.StatusOK, output)
			result = fmt.Sprintf("%v", target[0])
		}
	})
	return result
}
