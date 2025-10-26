package pkgdb

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgresPool(ctx context.Context, url string) (*pgxpool.Pool, error) {
	if url == "" {
		url = "postgres://fleet:fleetpass@postgres:5432/fleetdb?sslmode=disable"
	}
	var pool *pgxpool.Pool
	var err error

	for i := 0; i < 10; i++ {
		pool, err = pgxpool.New(ctx, url)
		if err == nil {
			ctx2, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			if err2 := pool.Ping(ctx2); err2 == nil {
				return pool, nil
			} else {
				err = err2
			}
		}
		fmt.Println("waiting for postgres...", i+1, err)
		time.Sleep(2 * time.Second)
	}
	return nil, err
}
