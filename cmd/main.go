package main

import (
	"MoodTracker/internal/api"
	"MoodTracker/internal/storage"
	"database/sql"
	"log"
)

func main() {
	db, err := sql.Open("posgres", "host=localhost user=postgres dbname=moodtracker sslmode=disable")

	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	authStorage := storage.NewPostgresStorage(db)
	moodStorage := storage.NewPostgresStorage(db) 

	myAPI := api.NewAPI(":8080", authStorage, moodStorage)
	myAPI.SettleRoutes()

	log.Println("Server started on :8080")
	if err := myAPI.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}