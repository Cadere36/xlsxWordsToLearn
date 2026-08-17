package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"xlsxWordsToLearn/internal/storage"
	"xlsxWordsToLearn/internal/training"
)

func readNumber() int {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	num, _ := strconv.Atoi(scanner.Text())
	return num
}

func main() {
	db, err := storage.NewDB("slova.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	themes, err := storage.GetThemes(db)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Выбери тему:")

	for i, theme := range themes {

		fmt.Printf("%d. %s\n", i+1, theme.Name)
	}

	choice := readNumber()
	if choice < 1 || choice > len(themes) {
		fmt.Println("Такой темы нет")
		return
	}

	theme := themes[choice-1]

	units, err := storage.GetUnits(db, int64(theme.ID))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Выбери юнит:")
	for i, unit := range units {
		fmt.Printf("%d. %s\n", i+1, unit.Name)
	}
	choice = readNumber()
	if choice < 1 || choice > len(units) {
		fmt.Println("Такого юнита нет")
		return
	}
	unit := units[choice-1]

	words, err := storage.GetWords(db, int64(unit.ID))
	if err != nil {
		log.Fatal(err)
	}
	training.Run(words)
}
