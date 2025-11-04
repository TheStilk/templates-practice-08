package external

import "errors"

type ExternalLogisticsServiceA struct{}

func (e ExternalLogisticsServiceA) ShipItem(itemId int) (string, error) {
	if itemId <= 0 {
		return "", errors.New("invalid item ID")
	}
	return "Shipped item A-" + string(rune('0'+itemId%10)), nil
}

func (e ExternalLogisticsServiceA) TrackShipment(shipmentId int) (string, error) {
	if shipmentId <= 0 {
		return "", errors.New("invalid shipment ID")
	}
	return "A-Tracking: DELIVERED", nil
}

type ExternalLogisticsServiceB struct{}

func (e ExternalLogisticsServiceB) SendPackage(packageInfo string) (string, error) {
	if packageInfo == "" {
		return "", errors.New("empty package info")
	}
	return "B-Package dispatched: " + packageInfo, nil
}

func (e ExternalLogisticsServiceB) CheckPackageStatus(trackingCode string) (string, error) {
	if trackingCode == "" {
		return "", errors.New("empty tracking code")
	}
	return "B-Status: ON_THE_WAY", nil
}

type ExternalLogisticsServiceC struct{}

func (e ExternalLogisticsServiceC) Dispatch(orderRef string, weight float64) (string, error) {
	if orderRef == "" || weight <= 0 {
		return "", errors.New("invalid dispatch parameters")
	}
	return "C-Dispatched " + orderRef + " (" + string(rune('0'+int(weight)%10)) + "kg)", nil
}

func (e ExternalLogisticsServiceC) Query(orderRef string) (string, error) {
	if orderRef == "" {
		return "", errors.New("empty order ref")
	}
	return "C-Status: RECEIVED", nil
}

func (e ExternalLogisticsServiceC) EstimateCost(weight float64, distance int) float64 {
	return weight*2.5 + float64(distance)*0.1
}
