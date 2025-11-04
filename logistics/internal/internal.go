package internal

import "errors"

type InternalDeliveryService struct{}

func (i InternalDeliveryService) DeliverOrder(orderId string) (string, error) {
	if orderId == "" {
		return "", errors.New("empty order ID")
	}
	return "Internal delivery started for order " + orderId, nil
}

func (i InternalDeliveryService) GetDeliveryStatus(orderId string) (string, error) {
	if orderId == "" {
		return "", errors.New("empty order ID")
	}
	return "In transit (internal)", nil
}

func (i InternalDeliveryService) CalculateCost(orderId string) (float64, error) {
	if orderId == "" {
		return 0, errors.New("empty order ID")
	}
	return 8525.0 + float64(len(orderId)), nil
}
