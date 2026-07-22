package handler

import (
	"net/http"

	"github.com/goplease-game/content-server/app/ds"
	"github.com/goplease-game/content-server/server/request"
)

// CreateGameScore is the API handler to store game score.
func (h *Handler) CreateGameScore(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.Start(r.Context(), "CreateGameScore")
	defer span.End()

	var req request.CreateGameScore
	res := handleJSON(w, r, &req)
	if res.Aborted() {
		return
	}

	err := h.service.CreateGameScore(ctx, req.ToGameScore())
	if err != nil {
		res.Abort(err)
		return
	}

	res.jsonSuccess()
}

// Leaderboard is the API handler to retrieve leaderboard.
func (h *Handler) Leaderboard(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.Start(r.Context(), "Leaderboard")
	defer span.End()

	t := r.PathValue("type")
	data, err := h.service.Leaderboard(ctx, ds.LeaderboardType(t))
	if err != nil {
		Abort(w, r, err)
		return
	}

	jsonOK(w, data)
}
