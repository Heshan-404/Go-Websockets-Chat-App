package main

import (
	"backend/db"
	"backend/internal/user"
	"backend/router"
	"log"
)

func main() {
	dbConnection, err := db.NewDBConnection()
	if err != nil {
		log.Fatal("Failed to initialize DB Connection : ", err)
	}

	userRep := user.NewRepository(dbConnection.GetDB())
	userService := user.NewService(userRep)
	userHandler := user.NewHandler(userService)

	router.InitRouter(userHandler)
	err = router.Start("localhost:8120")
	if err != nil {
		log.Fatal("Failed to start server : ", err.Error())
		return
	}

}
