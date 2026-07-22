package request

import (
	"time"

	"github.com/goplease-game/content-server/app/ds"
)

// CreateGameScore represents a game score entry to be created.
type CreateGameScore struct {
	UserID    ds.ID     `json:"user_id"`
	Round     int       `json:"round"`
	Score     int       `json:"score"`
	CreatedAt time.Time `json:"created_at"`
}

// ToGameScore converts the CreateGameScore request into an GameScore model.
func (r *CreateGameScore) ToGameScore() *ds.GameScore {
	return &ds.GameScore{
		ID:        ds.NewID(),
		UserID:    r.UserID,
		Round:     r.Round,
		Score:     r.Score,
		CreatedAt: r.CreatedAt,
	}
}
