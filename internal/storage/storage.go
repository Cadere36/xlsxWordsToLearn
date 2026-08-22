package storage

import (
	"database/sql"
	"time"
	"xlsxWordsToLearn/internal/model"

	_ "modernc.org/sqlite"
)

func NewDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if err = db.Ping(); err != nil {
		return nil, err
	}
	if err = createTables(db); err != nil {
		return nil, err
	}
	return db, nil
}

func createTables(db *sql.DB) error {
	schema := `
CREATE TABLE IF NOT EXISTS themes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name VARCHAR(128) NOT NULL DEFAULT "",
    created_at CHAR(8) NOT NULL DEFAULT ""
);
CREATE TABLE IF NOT EXISTS units (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    theme_id INTEGER NOT NULL DEFAULT 0,
    name VARCHAR(128) NOT NULL DEFAULT ""
);
CREATE TABLE IF NOT EXISTS words (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    unit_id INTEGER NOT NULL DEFAULT 0,
    term VARCHAR(256) NOT NULL DEFAULT "",
    definition VARCHAR(256) NOT NULL DEFAULT "",
    answer VARCHAR(256) NOT NULL DEFAULT ""
);
CREATE INDEX IF NOT EXISTS idx_units_theme ON units (theme_id);
CREATE INDEX IF NOT EXISTS idx_words_unit ON words (unit_id);
`

	_, err := db.Exec(schema)
	if err != nil {
		return err
	}
	return nil
}

func saveWord(db *sql.DB, unitID int64, term, definition, answer string) error {

	exists, err := wordExist(db, unitID, term)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	_, err = db.Exec("INSERT INTO words(unit_id, term, definition, answer) VALUES(?, ?, ?, ?)",
		unitID, term, definition, answer)
	if err != nil {
		return err
	}
	return nil
}

func SaveThemes(db *sql.DB, themes []model.Theme) error {
	for _, theme := range themes {
		themeID, err := getThemeID(db, theme.Name)
		if err != nil {
			return err
		}
		for _, unit := range theme.Units {
			unitID, err := getUnitID(db, themeID, unit.Name)
			if err != nil {
				return err
			}
			for _, word := range unit.Words {
				err := saveWord(db, unitID, word.Term, word.Definition, word.Answer)
				if err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func wordExist(db *sql.DB, unitID int64, term string) (bool, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM words WHERE term = ? AND unit_id = ?", term, unitID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func getThemeID(db *sql.DB, name string) (int64, error) {
	var id int64
	err := db.QueryRow("SELECT id FROM themes WHERE name = ?", name).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}
	res, err := db.Exec("INSERT INTO themes(name,created_at) VALUES(?, ?)", name, time.Now().Format("20060102"))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func getUnitID(db *sql.DB, themeID int64, name string) (int64, error) {
	var id int64
	err := db.QueryRow("SELECT id FROM units WHERE theme_id = ? AND name = ?", themeID, name).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}
	res, err := db.Exec("INSERT INTO units(theme_id, name) VALUES(?, ?)", themeID, name)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func GetWords(db *sql.DB, unitID int64) ([]model.Word, error) {
	words := make([]model.Word, 0)
	rows, err := db.Query("SELECT id, unit_id, term, definition, answer FROM words WHERE unit_id = ?", unitID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		w := model.Word{}
		err = rows.Scan(&w.ID, &w.UnitID, &w.Term, &w.Definition, &w.Answer)
		if err != nil {
			return nil, err
		}

		words = append(words, w)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return words, nil
}

func GetThemes(db *sql.DB) ([]model.Theme, error) {
	themes := make([]model.Theme, 0)
	rows, err := db.Query("SELECT id, name, created_at FROM themes")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		t := model.Theme{}
		err = rows.Scan(&t.ID, &t.Name, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		themes = append(themes, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return themes, nil
}

func GetUnits(db *sql.DB, themeID int64) ([]model.Unit, error) {
	units := make([]model.Unit, 0)
	rows, err := db.Query("SELECT id, theme_id, name FROM units WHERE theme_id = ?", themeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		u := model.Unit{}
		err = rows.Scan(&u.ID, &u.ThemeID, &u.Name)
		if err != nil {
			return nil, err
		}
		units = append(units, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return units, nil

}

func Clear(db *sql.DB) error {
	_, err := db.Exec("DELETE FROM words; DELETE FROM units; DELETE FROM themes;", 0)
	return err
}
