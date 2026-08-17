package scanner

import (
	"os"
	"path/filepath"
	"strings"
	"xlsxWordsToLearn/internal/model"

	"github.com/xuri/excelize/v2"
)

func ReadUnit(path string) ([]model.Word, error) {
	file, err := excelize.OpenFile(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	sheetName := file.GetSheetList()[0]

	rows, err := file.GetRows(sheetName)
	if err != nil {
		return nil, err
	}

	var words []model.Word
	for i, row := range rows {
		if i == 0 {
			continue
		}
		if len(row) < 3 {
			continue
		}
		word := model.Word{
			Term:       row[0],
			Definition: row[1],
			Answer:     row[2],
		}
		words = append(words, word)
	}
	return words, nil
}

func Scan(root string) ([]model.Theme, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var themes []model.Theme

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		theme := model.Theme{
			Name: entry.Name(),
		}

		themePath := filepath.Join(root, entry.Name())
		files, err := os.ReadDir(themePath)
		if err != nil {
			return nil, err
		}
		for _, file := range files {
			name := file.Name()
			if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "~$") {
				continue
			}
			if filepath.Ext(name) != ".xlsx" {
				continue
			}
			unitPath := filepath.Join(themePath, name)
			words, err := ReadUnit(unitPath)
			if err != nil {
				return nil, err
			}
			unit := model.Unit{
				Name:  name,
				Words: words,
			}
			theme.Units = append(theme.Units, unit)
		}
		themes = append(themes, theme)

	}
	return themes, nil
}
