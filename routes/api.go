package routes

import (
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/apiuploads"
	"app/handlers/mcp"
	"app/handlers/whisparrwebhooks"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Post("/whisparr/{secret}", whisparrwebhooks.Store)

	route.Middleware(auth.Via(apitokens.User)).Group(func(route *routing.Router) {
		route.Post("/mcp", mcp.Store)
		route.Get("/mcp", mcp.Index)
		route.Post("/mcp/{token}", mcp.Store)
		route.Get("/mcp/{token}", mcp.Index)
	})

	route.Middleware(auth.Via(apitokens.Uploader)).Group(func(route *routing.Router) {
		route.Post("/uploads/{library}", apiuploads.Store).
			Limits(web.Limits{Uploads: 20 << 30, Files: 1}).
			Timeout(time.Hour)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
