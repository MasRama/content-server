package repo

import (
	"context"
	"fmt"

	"github.com/goplease-game/content-server/app/ds"
)

// FilterGameScores retrieves a paginated list of GameScore matching the given filter.
func (r *Repo) FilterGameScores(ctx context.Context, f ds.GameScoresFilter) (data []ds.GameScore, count int, err error) {
	_, span := r.tracer.Start(ctx, "FilterGameScores")
	defer span.End()

	count, err = r.filter("game_scores").
		columns(`*`).
		dtRange("created_at", f.DTFilter).
		order(f.OrderBy, f.OrderDirection).
		paginate(f.Page, f.PerPage).
		withoutSoftDelete().
		scan(ctx, &data)
	if err != nil {
		err = fmt.Errorf("filter game scores: %w", err)
	}

	return
}

// CreateGameScore inserts a new GameScore record into the database.
func (r *Repo) CreateGameScore(ctx context.Context, s *ds.GameScore) error {
	_, span := r.tracer.Start(ctx, "CreateGameScore")
	defer span.End()

	if s.ID.IsNil() {
		s.ID = ds.NewID()
	}

	return r.insert(ctx, "game_scores", data{
		"id":         s.ID,
		"user_id":    s.UserID,
		"round":      s.Round,
		"score":      s.Score,
		"created_at": s.CreatedAt,
	})
}
