package main

import (
	"fmt"
	"log"
	"prac08/factory"
)

func processOrder(serviceType, orderId string) {
	service, err := factory.DeliveryServiceFactory(serviceType)
	if err != nil {
		log.Fatalf("Failed to create service: %v", err)
	}

	msg, err := service.DeliverOrder(orderId)
	if err != nil {
		log.Printf("Delivery error for %s: %v", orderId, err)
		return
	}
	fmt.Println(msg)

	status, err := service.GetDeliveryStatus(orderId)
	if err != nil {
		log.Printf("Status error for %s: %v", orderId, err)
	} else {
		fmt.Println(status)
	}

	cost, err := service.CalculateCost(orderId)
	if err != nil {
		log.Printf("Cost calculation error for %s: %v", orderId, err)
	} else {
		fmt.Printf("Delivery cost: %.2ftg\n", cost)
	}
	fmt.Println("-----")
}

func main() {
	processOrder("internal", "ORD-1001")
	processOrder("externalA", "ORD-2002")
	processOrder("externalB", "PKG-3003")
	processOrder("externalC", "REF-4004")
}
