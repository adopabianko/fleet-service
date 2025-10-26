package vehicle

import "context"

type Repository interface {
	Insert(ctx context.Context, loc Location) error
	GetLast(ctx context.Context, vehicleID string) (*Location, error)
	GetHistory(ctx context.Context, vehicleID string, start, end int64) ([]Location, error)
}
