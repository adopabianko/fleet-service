package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	internaldb "github.com/adopabianko/fleet-service/internal/infrastructure/db"
	httpdelivery "github.com/adopabianko/fleet-service/internal/infrastructure/http"
	inframqtt "github.com/adopabianko/fleet-service/internal/infrastructure/mqtt"
	infrarabbit "github.com/adopabianko/fleet-service/internal/infrastructure/rabbitmq"
	"github.com/adopabianko/fleet-service/internal/service"
	"github.com/adopabianko/fleet-service/internal/usecase"
	pkgdb "github.com/adopabianko/fleet-service/pkg/db"
	"github.com/gin-gonic/gin"
)

func runServer(ctx context.Context) error {
	pool, err := pkgdb.NewPostgresPool(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}

	rmq, err := infrarabbit.NewPublisher(os.Getenv("RABBITMQ_URL"))
	if err != nil {
		return err
	}
	defer rmq.Close()

	repo := internaldb.NewPostgresVehicleRepository(pool)
	geofence := service.NewGeofenceService(-6.2088, 106.8456, 50)
	uc := usecase.NewVehicleUsecase(repo, geofence, rmq)

	mqttClient, err := inframqtt.NewClient(os.Getenv("MQTT_BROKER"), uc)
	if err != nil {
		return err
	}
	go func() {
		if err := mqttClient.Start(ctx); err != nil {
			log.Println("mqtt error:", err)
		}
	}()

	r := gin.Default()
	httpdelivery.NewVehicleHandler(r, uc)
	httpdelivery.NewHealthHandler(r)
	go func() {
		if err := r.Run(":8080"); err != nil {
			log.Println("HTTP server stopped:", err)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	<-sig

	fmt.Println("shutting down")
	mqttClient.Stop()
	rmq.Close()
	pool.Close()
	return nil
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "publisher" {
		ctx := context.Background()
		broker := os.Getenv("MQTT_BROKER")
		if broker == "" {
			broker = "tcp://mosquitto:1883"
		}
		p := inframqtt.NewPublisherMock(broker)
		p.Run(ctx)
		return
	}

	ctx := context.Background()
	if err := runServer(ctx); err != nil {
		fmt.Println("error:", err)
		time.Sleep(2 * time.Second)
		os.Exit(1)
	}
}
