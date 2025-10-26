package main

import (
	"encoding/json"
	"fmt"

	"github.com/streadway/amqp"
)

func main() {
	conn, _ := amqp.Dial("amqp://guest:guest@localhost:5672/")
	defer conn.Close()
	ch, _ := conn.Channel()
	defer ch.Close()

	msgs, _ := ch.Consume("geofence_alerts", "", true, false, false, false, nil)

	fmt.Println("Listening for geofence events...")
	for msg := range msgs {
		var event map[string]interface{}
		_ = json.Unmarshal(msg.Body, &event)
		fmt.Printf("Received event: %+v\n", event)
	}
}
