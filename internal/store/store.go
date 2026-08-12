package store

import (
	"database/sql"
	"expense-tracker/internal/model"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	s, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	_, err = s.Exec(`
	CREATE TABLE IF NOT EXISTS expenses (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		amount INTEGER NOT NULL,
		description TEXT,
		date TEXT NOT NULL,
		source TEXT NOT NULL
	);`)
	if err != nil {
		return nil, err
	}
	return &Store{db: s}, nil
}

func (s *Store) Add(e model.Expense) (int64, error) {
	res, err := s.db.Exec(`
	INSERT INTO expenses (amount, description, date, source)
	VALUES (?, ?, ?, ?)
	`, e.Amount, e.Description, e.Date, e.Source)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}


func (s *Store) List(from, to string) ([]model.Expense, error) {
	rows, err := s.db.Query(`
	SELECT id, amount, description, date, source
	FROM expenses
	WHERE date BETWEEN ? AND ?
	ORDER BY date
	`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var expenses []model.Expense
	for rows.Next() {
		var e model.Expense
		if err := rows.Scan(&e.ID, &e.Amount, &e.Description, &e.Date, &e.Source); err != nil {
			return nil, err
		}
		expenses = append(expenses, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return expenses, nil

}