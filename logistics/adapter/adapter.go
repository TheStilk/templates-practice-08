package adapter

import (
	"errors"
	"fmt"
	"prac08/external"
)

type LogisticsAdapterA struct {
	service external.ExternalLogisticsServiceA
}

func NewLogisticsAdapterA() LogisticsAdapterA {
	return LogisticsAdapterA{service: external.ExternalLogisticsServiceA{}}
}

func (a LogisticsAdapterA) DeliverOrder(orderId string) (string, error) {
	if orderId == "" {
		return "", errors.New("order ID required for adapter A")
	}
	itemId := len(orderId)
	msg, err := a.service.ShipItem(itemId)
	if err != nil {
		return "", fmt.Errorf("adapter A delivery failed: %w", err)
	}
	return "AdapterA: " + msg, nil
}

func (a LogisticsAdapterA) GetDeliveryStatus(orderId string) (string, error) {
	if orderId == "" {
		return "", errors.New("order ID required for adapter A")
	}
	status, err := a.service.TrackShipment(len(orderId))
	if err != nil {
		return "", fmt.Errorf("adapter A status failed: %w", err)
	}
	return "AdapterA: " + status, nil
}

func (a LogisticsAdapterA) CalculateCost(orderId string) (float64, error) {
	if orderId == "" {
		return 0, errors.New("order ID required for cost calculation")
	}
	return 660.0 + float64(len(orderId)*3), nil
}

type LogisticsAdapterB struct {
	service external.ExternalLogisticsServiceB
}

func NewLogisticsAdapterB() LogisticsAdapterB {
	return LogisticsAdapterB{service: external.ExternalLogisticsServiceB{}}
}

func (b LogisticsAdapterB) DeliverOrder(orderId string) (string, error) {
	if orderId == "" {
		return "", errors.New("order ID required for adapter B")
	}
	msg, err := b.service.SendPackage(orderId)
	if err != nil {
		return "", fmt.Errorf("adapter B delivery failed: %w", err)
	}
	return "AdapterB: " + msg, nil
}

func (b LogisticsAdapterB) GetDeliveryStatus(orderId string) (string, error) {
	if orderId == "" {
		return "", errors.New("order ID required for adapter B")
	}
	status, err := b.service.CheckPackageStatus(orderId)
	if err != nil {
		return "", fmt.Errorf("adapter B status failed: %w", err)
	}
	return "AdapterB: " + status, nil
}

func (b LogisticsAdapterB) CalculateCost(orderId string) (float64, error) {
	if orderId == "" {
		return 0, errors.New("order ID required")
	}
	return 11000.0 + float64(len(orderId)), nil
}

type LogisticsAdapterC struct {
	service external.ExternalLogisticsServiceC
}

func NewLogisticsAdapterC() LogisticsAdapterC {
	return LogisticsAdapterC{service: external.ExternalLogisticsServiceC{}}
}

func (c LogisticsAdapterC) DeliverOrder(orderId string) (string, error) {
	if orderId == "" {
		return "", errors.New("order ID required for adapter C")
	}
	msg, err := c.service.Dispatch(orderId, float64(len(orderId)))
	if err != nil {
		return "", fmt.Errorf("adapter C delivery failed: %w", err)
	}
	return "AdapterC: " + msg, nil
}

func (c LogisticsAdapterC) GetDeliveryStatus(orderId string) (string, error) {
	if orderId == "" {
		return "", errors.New("order ID required for adapter C")
	}
	status, err := c.service.Query(orderId)
	if err != nil {
		return "", fmt.Errorf("adapter C status failed: %w", err)
	}
	return "AdapterC: " + status, nil
}

func (c LogisticsAdapterC) CalculateCost(orderId string) (float64, error) {
	if orderId == "" {
		return 0, errors.New("order ID required")
	}
	cost := c.service.EstimateCost(float64(len(orderId)), len(orderId)*10)
	return cost, nil
}
