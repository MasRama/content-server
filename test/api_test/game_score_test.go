package api_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/goplease-game/content-server/app"
	"github.com/goplease-game/content-server/app/ds"
	"github.com/goplease-game/content-server/server/handler"
	"github.com/goplease-game/content-server/server/request"
	"github.com/goplease-game/content-server/test"
	"github.com/goplease-game/content-server/test/factory/random"
	"github.com/stretchr/testify/assert"
)

func TestCreateGameScore(t *testing.T) {
	app.Config().GameServerAuthToken = random.String(8)

	user := create[ds.User](t)
	req := request.CreateGameScore{
		UserID:    user.ID,
		CreatedAt: time.Now(),
		Round:     random.Int(10, 20),
		Score:     random.Int(1000, 2000),
	}

	var resp ds.Page
	Request(t, RequestArgs{
		method:       http.MethodPost,
		path:         "/gs/game-score/",
		body:         req,
		bearerToken:  app.Config().GameServerAuthToken,
		bindResponse: &resp,
		assertStatus: http.StatusOK,
	})

	// check entity created
	test.AssertInDB(t, tt.DB, "game_scores", test.Data{
		"round":      req.Round,
		"score":      req.Score,
		"user_id":    req.UserID,
		"created_at": test.NotNull,
	})
}

func TestLeaderboards(t *testing.T) {
	_, err := tt.DB.Exec(context.Background(), "TRUNCATE TABLE game_scores CASCADE")
	test.CheckErr(t, err)

	containsScoreID := func(res []ds.GameScore, id ds.ID) bool {
		for _, s := range res {
			if s.ID == id {
				return true
			}
		}
		return false
	}

	t.Run("today", func(t *testing.T) {
		now := time.Now()

		inScore := create(t, ds.GameScore{CreatedAt: now})
		outScore := create(t, ds.GameScore{CreatedAt: app.StartOfDay(now).Add(-time.Second)})

		var res []ds.GameScore
		Request(t, RequestArgs{
			method:       http.MethodGet,
			path:         "leaderboard/today/",
			bindResponse: &res,
			assertStatus: http.StatusOK,
		})

		assert.True(t, containsScoreID(res, inScore.ID), "score created today should be in the leaderboard")
		assert.False(t, containsScoreID(res, outScore.ID), "score created before today should not be in the leaderboard")
	})

	t.Run("week", func(t *testing.T) {
		now := time.Now()

		inScore := create(t, ds.GameScore{CreatedAt: app.StartOfWeek(now)})
		outScore := create(t, ds.GameScore{CreatedAt: app.StartOfWeek(now).Add(-time.Second)})

		var res []ds.GameScore
		Request(t, RequestArgs{
			method:       http.MethodGet,
			path:         "leaderboard/week/",
			bindResponse: &res,
			assertStatus: http.StatusOK,
		})

		assert.True(t, containsScoreID(res, inScore.ID), "score created at the start of the week should be in the leaderboard")
		assert.False(t, containsScoreID(res, outScore.ID), "score created before the start of the week should not be in the leaderboard")
	})

	t.Run("month", func(t *testing.T) {
		now := time.Now()

		inScore := create(t, ds.GameScore{CreatedAt: app.StartOfMonth(now)})
		outScore := create(t, ds.GameScore{CreatedAt: app.StartOfMonth(now).Add(-time.Second)})

		var res []ds.GameScore
		Request(t, RequestArgs{
			method:       http.MethodGet,
			path:         "leaderboard/month/",
			bindResponse: &res,
			assertStatus: http.StatusOK,
		})

		assert.True(t, containsScoreID(res, inScore.ID), "score created at the start of the month should be in the leaderboard")
		assert.False(t, containsScoreID(res, outScore.ID), "score created before the start of the month should not be in the leaderboard")
	})

	t.Run("year", func(t *testing.T) {
		now := time.Now()

		inScore := create(t, ds.GameScore{CreatedAt: app.StartOfYear(now)})
		outScore := create(t, ds.GameScore{CreatedAt: app.StartOfYear(now).Add(-time.Second)})

		var res []ds.GameScore
		Request(t, RequestArgs{
			method:       http.MethodGet,
			path:         "leaderboard/year/",
			bindResponse: &res,
			assertStatus: http.StatusOK,
		})

		assert.True(t, containsScoreID(res, inScore.ID), "score created at the start of the year should be in the leaderboard")
		assert.False(t, containsScoreID(res, outScore.ID), "score created before the start of the year should not be in the leaderboard")
	})

	t.Run("ordered by score desc", func(t *testing.T) {
		now := time.Now()

		low := create(t, ds.GameScore{CreatedAt: now, Score: 100})
		mid := create(t, ds.GameScore{CreatedAt: now, Score: 200})
		high := create(t, ds.GameScore{CreatedAt: now, Score: 300})

		var res []ds.GameScore
		Request(t, RequestArgs{
			method:       http.MethodGet,
			path:         "leaderboard/today/",
			bindResponse: &res,
			assertStatus: http.StatusOK,
		})

		indexOf := func(id ds.ID) int {
			for i, s := range res {
				if s.ID == id {
					return i
				}
			}
			return -1
		}

		highIdx, midIdx, lowIdx := indexOf(high.ID), indexOf(mid.ID), indexOf(low.ID)

		if !assert.NotEqual(t, -1, highIdx, "high score not found in leaderboard") ||
			!assert.NotEqual(t, -1, midIdx, "mid score not found in leaderboard") ||
			!assert.NotEqual(t, -1, lowIdx, "low score not found in leaderboard") {
			return
		}

		assert.Less(t, highIdx, midIdx, "higher score should come before lower score")
		assert.Less(t, midIdx, lowIdx, "higher score should come before lower score")
	})

	t.Run("unknown leaderboard type", func(t *testing.T) {
		var resp handler.Error
		Request(t, RequestArgs{
			method:       http.MethodGet,
			path:         "leaderboard/unknown-type/",
			bindResponse: &resp,
			assertStatus: http.StatusInternalServerError,
		})
	})
}
