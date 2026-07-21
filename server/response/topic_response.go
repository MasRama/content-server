package response

import "github.com/goplease-game/content-server/app/ds"

// FilterTopics represents a paginated collection of topics returned by a filter operation.
type FilterTopics struct {
	Data  []ds.Topic `json:"data"`
	Count int        `json:"count"`
}
