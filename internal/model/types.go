package model

type DeliveryStatus string

const (
	DeliveryOK    DeliveryStatus = "delivered"
	DeliveryError DeliveryStatus = "error"
)

type DeliveryResult struct {
	UserID int64
	Status DeliveryStatus
	Error  string
}
