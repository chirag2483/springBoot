package models

type Payment struct {
	ID        int64
	UserID    int64
	Amount    int
	Currency  string
	Status    string
	CreatedAt int64
}
