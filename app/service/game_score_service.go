package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/goplease-game/content-server/app"
	"github.com/goplease-game/content-server/app/ds"
)

var (
	// ErrUnknownLeaderboardType ...
	ErrUnknownLeaderboardType = errors.New("unknown leaderboard type")
)

// Leaderboard returns the top game scores for the specified leaderboard period.
func (s *Service) Leaderboard(ctx context.Context, t ds.LeaderboardType) (data []ds.GameScore, err error) {
	ctx, span := s.tracer.Start(ctx, "Leaderboard")
	defer span.End()

	f := ds.GameScoresFilter{
		Page:           1,
		PerPage:        100,
		OrderBy:        "score",
		OrderDirection: "desc",
	}

	now := time.Now()

	var from time.Time
	switch t {
	case ds.LeaderboardTypeToday:
		from = app.StartOfDay(now)
	case ds.LeaderboardTypeWeek:
		from = app.StartOfWeek(now)
	case ds.LeaderboardTypeMonth:
		from = app.StartOfMonth(now)
	case ds.LeaderboardTypeYear:
		from = app.StartOfYear(now)
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnknownLeaderboardType, t)
	}

	f.DTFilter = ds.DtBetween(from, now)

	data, _, err = s.db.FilterGameScores(ctx, f)
	return
}

// CreateGameScore creates a new game score.
func (s *Service) CreateGameScore(ctx context.Context, gs *ds.GameScore) (err error) {
	ctx, span := s.tracer.Start(ctx, "CreateGameScore")
	defer span.End()

	_, err = s.GetUserByID(ctx, gs.UserID)
	if err != nil {
		return
	}

	return s.db.CreateGameScore(ctx, gs)
}
