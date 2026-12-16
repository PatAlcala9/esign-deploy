package connection

import (
	functions "ocbo-server/functions/connection"
	"os"
)

func ConnectionString() string {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	database := os.Getenv("DB_DATABASE")

	connectionString := functions.CreateConnection(host, port, user, password, database)
	return connectionString
}

func ConnectionStringPops() string {
	host := os.Getenv("DB_POPS_HOST")
	port := os.Getenv("DB_POPS_PORT")
	user := os.Getenv("DB_POPS_USER")
	password := os.Getenv("DB_POPS_PASSWORD")
	database := os.Getenv("DB_POPS_DATABASE")

	connectionStringPops := functions.CreateConnection(host, port, user, password, database)
	return connectionStringPops
}

func ConnectionStringServer() string {
	host := os.Getenv("DB_HOST_PROD")
	port := os.Getenv("DB_PORT_PROD")
	user := os.Getenv("DB_USER_PROD")
	password := os.Getenv("DB_PASSWORD_PROD")
	database := os.Getenv("DB_DATABASE_PROD")

	connectionStringServer := functions.CreateConnection(host, port, user, password, database)
	return connectionStringServer
}

func ConnectionStringPopsServer() string {
	host := os.Getenv("DB_POPS_HOST_PROD")
	port := os.Getenv("DB_POPS_PORT_PROD")
	user := os.Getenv("DB_POPS_USER_PROD")
	password := os.Getenv("DB_POPS_PASSWORD_PROD")
	database := os.Getenv("DB_POPS_DATABASE_PROD")

	connectionStringPopsServer := functions.CreateConnection(host, port, user, password, database)
	return connectionStringPopsServer
}
