package model

type Theme struct {
	ID        int
	Name      string
	CreatedAt string
	Units     []Unit
}

type Unit struct {
	ID      int
	ThemeID int
	Name    string
	Words   []Word
}

type Word struct {
	ID         int
	UnitID     int
	Term       string
	Definition string
	Answer     string
}
