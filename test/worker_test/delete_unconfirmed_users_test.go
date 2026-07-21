package worker_test

import (
	"testing"
	"time"

	"github.com/goplease-game/content-server/app/ds"
	"github.com/goplease-game/content-server/test"
	deleteunconfirmedusers "github.com/goplease-game/content-server/worker/delete_unconfirmed_users"
)

func TestDeleteUnconfirmedUsers(t *testing.T) {
	user := create(t, ds.User{
		EmailConfirmed: false,
		CreatedAt:      time.Now().Add(-25 * time.Hour),
	})

	runJob(t, deleteunconfirmedusers.NewJob())

	test.AssertInDB(t, tt.DB, "users", test.Data{
		"id":              user.ID,
		"deleted_at":      test.NotNull,
		"email_confirmed": false,
	})
}
