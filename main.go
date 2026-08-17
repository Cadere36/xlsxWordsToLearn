package main

import (
	"fmt"
	"xlsxWordsToLearn/internal/storage"
	"xlsxWordsToLearn/internal/training"
)

func main() {
	db, err := storage.NewDB("slova.db")
	if err != nil {
		fmt.Println("Ошибка БД:", err)
		return
	}
	defer db.Close()

	words, err := storage.GetWords(db, 6)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}

	training.Run(words)
}
