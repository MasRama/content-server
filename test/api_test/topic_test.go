package api_test

import (
	"testing"

	"github.com/goplease-game/content-server/app/ds"
	"github.com/goplease-game/content-server/server/request"
	"github.com/goplease-game/content-server/server/response"
	"github.com/goplease-game/content-server/test"
	"github.com/goplease-game/content-server/test/factory"
	"github.com/stretchr/testify/assert"
)

func TestFilterTopics(t *testing.T) {
	login(t)

	_, err := factory.Ten(tt.Factory.CreateTopic, ds.Topic{
		Type: ds.EntityTypePage,
	})
	test.CheckErr(t, err)

	req := Query{
		Path: "topics",
		Params: request.FilterTopics{
			PerPage: 10,
			Type:    ds.EntityTypePage,
		},
	}

	var resp response.FilterTopics
	GET(t, req, &resp)

	assert.Len(t, resp.Data, 10)

	t.Run("pagination", func(t *testing.T) {
		req.Params = request.FilterTopics{
			Page:    2,
			PerPage: 3,
			Type:    ds.EntityTypePage,
		}

		GET(t, req, &resp)
		assert.Len(t, resp.Data, 3)
	})
}
