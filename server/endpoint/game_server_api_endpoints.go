package endpoint

// GameServerAPIEndpoints registers API routes for game server.
func (r *Router) GameServerAPIEndpoints() {
	r.Group("gs", r.mw.GameServerAuth).
		POST("/game-score/", r.handler.CreateGameScore)
}
