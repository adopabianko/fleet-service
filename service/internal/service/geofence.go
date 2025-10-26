package service

import (
	"fmt"
	"math"
)

type GeofenceService struct {
	Lat float64
	Lon float64
	R   float64
}

func NewGeofenceService(lat, lon, radius float64) *GeofenceService {
	return &GeofenceService{Lat: lat, Lon: lon, R: radius}
}

func (g *GeofenceService) Distance(lat, lon float64) float64 {
	const Rearth = 6371000.0
	toRad := func(d float64) float64 { return d * math.Pi / 180 }
	dLat := toRad(lat - g.Lat)
	dLon := toRad(lon - g.Lon)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(toRad(g.Lat))*math.Cos(toRad(lat))*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return Rearth * c
}

func (g *GeofenceService) Inside(lat, lon float64) bool {
	return g.Distance(lat, lon) <= g.R
}

func (g *GeofenceService) Describe(lat, lon float64) string {
	dist := g.Distance(lat, lon)
	status := "outside"
	if dist <= g.R {
		status = "inside"
	}
	return fmt.Sprintf("[%.2fm] vehicle is %s the geofence radius (<= %.2fm)", dist, status, g.R)
}
