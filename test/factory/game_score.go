package factory

import (
	"context"
	"time"

	"github.com/goplease-game/content-server/app/ds"
	"github.com/goplease-game/content-server/test/factory/random"
)

// NewGameScore ...
func (f *Factory) NewGameScore(overrideOpt ...ds.GameScore) (m *ds.GameScore) {
	m = &ds.GameScore{
		ID:        ds.NilID,
		UserID:    ds.NilID,
		Round:     random.Int(10, 20),
		Score:     random.Int(1000, 10000),
		CreatedAt: time.Now(),
	}

	if len(overrideOpt) == 1 {
		merge(m, overrideOpt[0])
	}

	return
}

// CreateGameScore ...
func (f *Factory) CreateGameScore(overrideOpt ...ds.GameScore) (m *ds.GameScore, err error) {
	m = f.NewGameScore(overrideOpt...)

	if m.UserID.IsNil() {
		u, err := f.CreateUser()
		if err != nil {
			return nil, err
		}

		m.UserID = u.ID
	}

	err = f.repo.CreateGameScore(context.Background(), m)
	return
}
