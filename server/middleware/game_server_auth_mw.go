package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/goplease-game/content-server/app"
	"github.com/goplease-game/content-server/server/handler"
)

// GameServerAuth authenticates requests from the game server using a shared token.
func (mw *Middleware) GameServerAuth(next handler.Fn) handler.Fn {
	return func(w http.ResponseWriter, r *http.Request) {
		token := handler.GetAuthToken(r)
		expected := app.Config().GameServerAuthToken

		if token == "" || expected == "" {
			handler.Abort(w, r, app.ErrUnauthorized())
			return
		}

		if subtle.ConstantTimeCompare([]byte(token), []byte(expected)) != 1 {
			handler.Abort(w, r, app.ErrUnauthorized())
			return
		}

		next(w, r)
	}
}
