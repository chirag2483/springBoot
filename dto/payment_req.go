package dto

type PaymentRequest struct {
	UserId   int64  `json:"user_id"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}
