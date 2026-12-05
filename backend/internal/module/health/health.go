package health

import "context"

const (
	Path         = "/health"
	DatabasePath = "/health/database"
)

// Pinger reports whether RowFerry's database answers.
type Pinger interface {
	Ping(ctx context.Context) error
}
