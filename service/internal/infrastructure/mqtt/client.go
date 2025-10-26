package mqtt

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"time"

	"github.com/adopabianko/fleet-service/internal/domain/vehicle"
	"github.com/adopabianko/fleet-service/internal/usecase"
	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type MQTTClient struct {
	broker string
	uc     *usecase.VehicleUsecase
	client mqtt.Client
}

type PublisherMock struct {
	broker string
	client mqtt.Client
}

var topicRegex = regexp.MustCompile(`^/fleet/vehicle/([^/]+)/location$`)

func NewClient(broker string, uc *usecase.VehicleUsecase) (*MQTTClient, error) {
	if broker == "" {
		broker = "tcp://mosquitto:1883"
	}
	opts := mqtt.NewClientOptions().AddBroker(broker).SetClientID("clean-fleet-subscriber")
	c := mqtt.NewClient(opts)
	return &MQTTClient{broker: broker, uc: uc, client: c}, nil
}

func (m *MQTTClient) Start(ctx context.Context) error {
	if token := m.client.Connect(); token.Wait() && token.Error() != nil {
		return token.Error()
	}
	if token := m.client.Subscribe("/fleet/vehicle/+/location", 0, m.messageHandler); token.Wait() && token.Error() != nil {
		return token.Error()
	}
	fmt.Println("MQTT connected")
	<-ctx.Done()
	return nil
}

func (m *MQTTClient) Stop() {
	if m.client.IsConnected() {
		m.client.Disconnect(250)
	}
}

func (m *MQTTClient) messageHandler(client mqtt.Client, msg mqtt.Message) {
	matches := topicRegex.FindStringSubmatch(msg.Topic())
	if len(matches) != 2 {
		return
	}
	var l vehicle.Location
	if err := json.Unmarshal(msg.Payload(), &l); err != nil {
		fmt.Println("invalid payload:", err)
		return
	}
	l.VehicleID = matches[1]
	ctx := context.Background()
	if err := m.uc.HandleLocation(ctx, l); err != nil {
		fmt.Println("usecase error:", err)
	}
}

func NewPublisherMock(broker string) *PublisherMock {
	if broker == "" {
		broker = "tcp://mosquitto:1883"
	}
	opts := mqtt.NewClientOptions().AddBroker(broker).SetClientID("publisher-mock")
	c := mqtt.NewClient(opts)
	return &PublisherMock{broker: broker, client: c}
}

func (p *PublisherMock) Run(ctx context.Context) {
	if token := p.client.Connect(); token.Wait() && token.Error() != nil {
		panic(token.Error())
	}
	vehicleID := "B1234XYZ"
	for {
		select {
		case <-ctx.Done():
			return
		default:
			payload := map[string]interface{}{
				"vehicle_id": vehicleID,
				"latitude":   -6.2088,
				"longitude":  106.8456,
				"timestamp":  time.Now().Unix(),
			}
			b, _ := json.Marshal(payload)
			topic := fmt.Sprintf("/fleet/vehicle/%s/location", vehicleID)
			p.client.Publish(topic, 0, false, b)
			time.Sleep(2 * time.Second)
		}
	}
}
