package delivery

type IInternalDeliveryService interface {
	DeliverOrder(orderId string) (string, error)
	GetDeliveryStatus(orderId string) (string, error)
	CalculateCost(orderId string) (float64, error)
}
