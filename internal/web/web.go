package web

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"xlsxWordsToLearn/internal/storage"
	"xlsxWordsToLearn/internal/training"
)

func Start(db *sql.DB) error {

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		themes, err := storage.GetThemes(db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		fmt.Fprintln(w, "<h1>Темы</h1>")
		for _, t := range themes {
			fmt.Fprintf(w, `<a href="/units?theme=%d">%s</a><br>`, t.ID, t.Name)
		}
	})

	http.HandleFunc("/units", func(w http.ResponseWriter, r *http.Request) {
		themeStr := r.URL.Query().Get("theme")
		themeID, err := strconv.ParseInt(themeStr, 10, 64)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		units, err := storage.GetUnits(db, themeID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		fmt.Fprintln(w, "<h1>Юниты<h1>")
		for _, u := range units {
			fmt.Fprintf(w, `<a href="/train?unit=%d">%s</a><br>`, u.ID, u.Name)
		}

	})
	http.HandleFunc("/train", func(w http.ResponseWriter, r *http.Request) {

		unitStr := r.URL.Query().Get("unit")
		unitID, err := strconv.ParseInt(unitStr, 10, 64)
		if err != nil {
			http.Error(w, "неверный юнит", http.StatusBadRequest)
			return
		}

		words, err := storage.GetWords(db, unitID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if len(words) == 0 {
			fmt.Fprintln(w, "В этом юните нет слов")
			return
		}

		wordStr := r.URL.Query().Get("word")
		wordIdx, _ := strconv.Atoi(wordStr)

		if wordIdx >= len(words) {
			fmt.Fprintln(w, "<h1>Тренировка окончена!</h1>")
			fmt.Fprintln(w, `<a href="/">На главную</a>`)
			return
		}

		word := words[wordIdx]
		fmt.Fprintf(w, "<h1>Переведи: %s</h1>", word.Term)
		fmt.Fprintf(w, `
        <form action="/check" method="post">
            <input type="hidden" name="unit" value="%d">
            <input type="hidden" name="word" value="%d">
            <input type="text" name="answer" autofocus>
            <button type="submit">Проверить</button>
        </form>`, unitID, wordIdx)
	})
	http.HandleFunc("/check", func(w http.ResponseWriter, r *http.Request) {

		answer := r.FormValue("answer") // что ввёл пользователь
		unitStr := r.FormValue("unit")  // id юнита (из скрытого поля)
		wordStr := r.FormValue("word")  // номер слова (из скрытого поля)

		unitID, err := strconv.ParseInt(unitStr, 10, 64)
		if err != nil {
			http.Error(w, "неверный юнит", http.StatusBadRequest)
			return
		}
		wordIdx, _ := strconv.Atoi(wordStr)

		words, err := storage.GetWords(db, unitID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if wordIdx >= len(words) {
			http.Error(w, "слово вне диапазона", http.StatusBadRequest)
			return
		}
		word := words[wordIdx]

		if training.Check(answer, word.Answer) {
			fmt.Fprintf(w, "<h1>Верно!</h1>")
		} else {
			fmt.Fprintf(w, "<h1>Неверно. Правильно: %s</h1>", word.Answer)
		}

		// ссылка на следующее слово
		fmt.Fprintf(w, `<a href="/train?unit=%d&word=%d">Дальше</a>`, unitID, wordIdx+1)
	})

	fmt.Println("Сервер запущен на http://localhost:8080")
	return http.ListenAndServe(":8080", nil)
}
