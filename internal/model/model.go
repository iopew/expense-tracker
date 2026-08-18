package model

type Expense struct {
	ID          int64
	Amount      int64
	Description string
	Date        string
	Source      string
}

type Summary struct {
	Count int64
	Total int64
	Max   int64
}
