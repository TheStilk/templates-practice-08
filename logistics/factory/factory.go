package factory

import (
	"errors"
	"prac08/adapter"
	"prac08/delivery"
	"prac08/internal"
)

func DeliveryServiceFactory(serviceType string) (delivery.IInternalDeliveryService, error) {
	switch serviceType {
	case "internal":
		return internal.InternalDeliveryService{}, nil
	case "externalA":
		return adapter.NewLogisticsAdapterA(), nil
	case "externalB":
		return adapter.NewLogisticsAdapterB(), nil
	case "externalC":
		return adapter.NewLogisticsAdapterC(), nil
	default:
		return nil, errors.New("unknown delivery service type")
	}
}
