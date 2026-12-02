package model

import "time"

type OrderWithdraw struct {
	UserID    uint64
	Number    string
	Sum       Money
	CreatedAt time.Time
}

func CreateNewWithdraw(userID uint64, number string, sum float64) *OrderWithdraw {
	return &OrderWithdraw{
		UserID:    userID,
		Number:    number,
		Sum:       Money(sum),
		CreatedAt: time.Now(),
	}
}
