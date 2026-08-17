package main

import (
	"log"
	"xlsxWordsToLearn/internal/storage"
	"xlsxWordsToLearn/internal/web"
)

func main() {
	db, err := storage.NewDB("slova.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := web.Start(db); err != nil {
		log.Fatal(err)
	}
}
