package usecase

import (
	"context"
	"fmt"

	"github.com/adopabianko/fleet-service/internal/domain/vehicle"
	"github.com/adopabianko/fleet-service/internal/infrastructure/rabbitmq"
	"github.com/adopabianko/fleet-service/internal/service"
)

type VehicleUsecase struct {
	Repo      vehicle.Repository
	Geofence  *service.GeofenceService
	Publisher *rabbitmq.Publisher
}

func NewVehicleUsecase(r vehicle.Repository, g *service.GeofenceService, p *rabbitmq.Publisher) *VehicleUsecase {
	return &VehicleUsecase{
		Repo:      r,
		Geofence:  g,
		Publisher: p,
	}
}

func (u *VehicleUsecase) HandleLocation(ctx context.Context, loc vehicle.Location) error {
	if err := u.Repo.Insert(ctx, loc); err != nil {
		return err
	}

	fmt.Println(u.Geofence.Describe(loc.Latitude, loc.Longitude))

	if u.Geofence.Inside(loc.Latitude, loc.Longitude) {
		fmt.Println("vehicle entered geofence:", loc.VehicleID)

		event := map[string]interface{}{
			"vehicle_id": loc.VehicleID,
			"event":      "geofence_entry",
			"location":   loc,
			"timestamp":  loc.Timestamp,
		}

		if err := u.Publisher.Publish(event); err != nil {
			fmt.Println("failed to publish event:", err)
			return err
		}

		fmt.Println("geofence event published to RabbitMQ for:", loc.VehicleID)
	} else {
		fmt.Printf("vehicle %s is outside geofence radius\n", loc.VehicleID)
	}

	return nil
}
