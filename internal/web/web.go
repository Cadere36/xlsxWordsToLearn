package web

import (
	"database/sql"
	"fmt"
	"html/template"
	"math/rand"
	"net/http"
	"strconv"
	"time"
	"xlsxWordsToLearn/internal/scanner"
	"xlsxWordsToLearn/internal/storage"
	"xlsxWordsToLearn/internal/training"
)

type trainPageData struct {
	Term    string
	UnitID  int64
	WordIdx int
	Seed    int64
	Correct int
}

type checkPageData struct {
	Correct     bool
	RightAnswer string
	UnitID      int64
	NextIdx     int
	Seed        int64
	Score       int
}

type donePageData struct {
	Correct int
	Total   int
}

func Start(db *sql.DB) error {
	http.Handle("/static/", http.StripPrefix("/static/",
		http.FileServer(http.Dir("internal/web/static"))))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		themes, err := storage.GetThemes(db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		tmpl, err := template.ParseFiles("internal/web/templates/home.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, themes)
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

		tmpl, err := template.ParseFiles("internal/web/templates/units.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, units)

	})
	http.HandleFunc("/train", func(w http.ResponseWriter, r *http.Request) {

		correctStr := r.URL.Query().Get("correct")
		correct, _ := strconv.Atoi(correctStr)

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

		seedStr := r.URL.Query().Get("seed")
		seed, _ := strconv.ParseInt(seedStr, 10, 64)
		if seed == 0 {
			seed = time.Now().UnixNano()
			http.Redirect(w, r, fmt.Sprintf("/train?unit=%d&word=%d&seed=%d", unitID, wordIdx, seed), http.StatusSeeOther)
			return
		}
		rnd := rand.New(rand.NewSource(seed))
		rnd.Shuffle(len(words), func(i, j int) {
			words[i], words[j] = words[j], words[i]
		})

		if wordIdx >= len(words) {
			data := donePageData{
				Correct: correct,
				Total:   len(words),
			}
			tmpl, err := template.ParseFiles("internal/web/templates/done.html")
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			tmpl.Execute(w, data)
			return
		}

		word := words[wordIdx]
		data := trainPageData{
			Term:    word.Term,
			UnitID:  unitID,
			WordIdx: wordIdx,
			Seed:    seed,
			Correct: correct,
		}
		tmpl, err := template.ParseFiles("internal/web/templates/train.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, data)

	})
	http.HandleFunc("/check", func(w http.ResponseWriter, r *http.Request) {

		answer := r.FormValue("answer")
		unitStr := r.FormValue("unit")
		wordStr := r.FormValue("word")
		seedStr := r.FormValue("seed")

		unitID, err := strconv.ParseInt(unitStr, 10, 64)
		if err != nil {
			http.Error(w, "неверный юнит", http.StatusBadRequest)
			return
		}
		wordIdx, _ := strconv.Atoi(wordStr)
		seed, _ := strconv.ParseInt(seedStr, 10, 64)

		words, err := storage.GetWords(db, unitID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		rnd := rand.New(rand.NewSource(seed))
		rnd.Shuffle(len(words), func(i, j int) {
			words[i], words[j] = words[j], words[i]
		})

		if wordIdx >= len(words) {
			http.Error(w, "слово вне диапазона", http.StatusBadRequest)
			return
		}
		word := words[wordIdx]

		isCorrect := training.Check(answer, word.Answer)
		correctStr := r.FormValue("correct")
		correct, _ := strconv.Atoi(correctStr)
		if isCorrect {
			correct++
		}

		data := checkPageData{
			Correct:     isCorrect,
			RightAnswer: word.Answer,
			UnitID:      unitID,
			NextIdx:     wordIdx + 1,
			Seed:        seed,
			Score:       correct,
		}
		tmpl, err := template.ParseFiles("internal/web/templates/check.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, data)
	})
	http.HandleFunc("/refresh", func(w http.ResponseWriter, r *http.Request) {
		if err := storage.Clear(db); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		themes, err := scanner.Scan("xlsxWordsToLearn_data")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := storage.SaveThemes(db, themes); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	fmt.Println("Сервер запущен на http://localhost:8080")
	return http.ListenAndServe(":8080", nil)

}
