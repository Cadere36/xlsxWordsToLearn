package training

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"xlsxWordsToLearn/internal/model"
)

func readInput() string {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	return scanner.Text()
}

func Run(words []model.Word) {
	for _, word := range words {
		fmt.Println("Переведи:", word.Term)
		answer := readInput()
		if checkAnswer(answer, word.Answer) {
			fmt.Println("Верно")
		} else {
			fmt.Println("Неверно, правильно:", word.Answer)
		}
	}
}

func checkAnswer(userInput, correct string) bool {
	userInput = strings.TrimSpace(strings.ToLower(userInput))
	variants := strings.Split(correct, ";")
	for _, v := range variants {
		v = strings.TrimSpace(strings.ToLower(v))
		if userInput == v {
			return true
		}
	}
	return false
}
