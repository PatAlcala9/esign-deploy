package functions

import (
	"database/sql"
	"net/http"
	loaders "ocbo-server/loaders/shield"
	"strconv"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func CreateApiRow(endpoint string, query string, value []any, wildcards []bool, output []string, target []any, router *gin.Engine, db *sql.DB) {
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
				c.AbortWithError(http.StatusBadRequest, err)
				c.String(http.StatusBadRequest, err.Error())
				return
			}
		}
		// if err != nil {
		// 	c.AbortWithError(http.StatusBadRequest, err)
		// 	c.String(http.StatusBadRequest, err.Error())
		// 	return
		// }
		//
		if noRows {
			output := gin.H{"result": "0"}
			c.JSON(http.StatusOK, output)
		} else {
			output := gin.H{"result": target[0]}
			for i, t := range target[1:] {
				output["result"+strconv.Itoa(i+2)] = t
			}
			c.JSON(http.StatusOK, output)
		}
	})
}
