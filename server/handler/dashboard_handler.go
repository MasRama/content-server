package handler

import (
	"net/http"

	"github.com/goplease-game/content-server/app"
	"github.com/goplease-game/content-server/app/ds"
	"github.com/goplease-game/content-server/frontend"
	"github.com/goplease-game/content-server/frontend/layout"
	"github.com/goplease-game/content-server/frontend/page"
)

// Dashboard salty dashboard.
func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.Start(r.Context(), "Dashboard")
	defer span.End()

	user := ds.UserFromContext(ctx)
	if user == nil || !user.IsAdmin {
		Abort(w, r, app.ErrUnauthorized())
		return
	}

	RenderTempl(ctx, w, layout.Dashboard(layout.Data{
		Title: "Dashboard",
		Body:  page.Home(page.HomeData{}),
		User:  frontend.NewUser(ds.UserFromContext(r.Context())),
	}))
}
