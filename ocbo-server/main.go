package main

import (
	"database/sql"
	"log"
	"strconv"

	configs "ocbo-server/configs"
	functions "ocbo-server/functions"

	api "ocbo-server/loaders/api"
	cors "ocbo-server/loaders/cors"
	statics "ocbo-server/loaders/statics"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	env := configs.Environment

	conn, connPops, err := functions.GetConnectionStrings(env)
	if err != nil {
		panic(err)
	}

	db, err := sql.Open("mysql", conn)
	if err != nil {
		panic(err)
	}
	dbpop, err := sql.Open("mysql", connPops)
	if err != nil {
		panic(err)
	}

	defer db.Close()
	defer dbpop.Close()

	router := gin.Default()

	cors.LoadCors(router, env)
	statics.LoadStatics(router)
	api.LoadApi(router, db, dbpop)

	router.Run(":" + strconv.Itoa(configs.Port))
}
