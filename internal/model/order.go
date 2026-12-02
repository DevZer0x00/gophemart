package model

import (
	"time"
)

type OrderStatus string

type Money float64

const (
	StatusNew        OrderStatus = "NEW"
	StatusInvalid    OrderStatus = "INVALID"
	StatusProcessing OrderStatus = "PROCESSING"
	StatusProcessed  OrderStatus = "PROCESSED"
)

// Order модель заказа пользователя
type Order struct {
	UserID    uint64
	Number    string
	Status    OrderStatus
	Accrual   Money
	CreatedAt time.Time
	UpdatedAt time.Time
}

func CreateNewOrder(userID uint64, number string) *Order {
	return &Order{
		UserID:    userID,
		Number:    number,
		Status:    StatusNew,
		Accrual:   Money(0),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}
