package ds

import (
	"time"

	z "github.com/Oudwins/zog"
)

// GameScore defines the data structure for a game score.
type GameScore struct {
	ID        ID        `json:"id"`
	UserID    ID        `json:"user_id"`
	Round     int       `json:"round"`
	Score     int       `json:"score"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateRules provides the validation map used when saving GameScore.
func (p *GameScore) CreateRules() z.Shape {
	return z.Shape{
		"UserID":    z.String().Trim().Required(),
		"Round":     z.Int().Required(),
		"Score":     z.Int().Required(),
		"CreatedAt": z.Time().Required(),
	}
}

// GameScoresFilter is used to filter and paginate scores.
type GameScoresFilter struct {
	Page           int
	PerPage        int
	DTFilter       *FilterDT
	OrderBy        string
	OrderDirection string
}

// LeaderboardType defines the time period for leaderboard results.
type LeaderboardType string

// Supported leaderboard time periods.
const (
	LeaderboardTypeToday LeaderboardType = "today"
	LeaderboardTypeWeek  LeaderboardType = "week"
	LeaderboardTypeMonth LeaderboardType = "month"
	LeaderboardTypeYear  LeaderboardType = "year"
)
