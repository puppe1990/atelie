package app

import (
	"net/http"

	"github.com/puppe1990/cais/pkg/cais"
	caisjobs "github.com/puppe1990/cais/pkg/cais/jobs"
	"github.com/puppe1990/cais/pkg/cais/middleware"
	"github.com/puppe1990/cais/pkg/cais/session"

	"github.com/puppe1990/atelie/internal/handlers"
	"github.com/puppe1990/atelie/internal/jobs"
	"github.com/puppe1990/atelie/internal/tiktok"
)

func registerRoutes(r *cais.Router, deps Deps, cfg cais.Config) {
	home := handlers.NewHomeHandler(deps.Renderer, deps.Site, deps.Catalog, cfg, deps.Inertia)
	contact := handlers.NewContactHandler(deps.Renderer, deps.Store, deps.Site, deps.Catalog, cfg, deps.Inertia)
	auth := handlers.NewAuthHandler(deps.Renderer, deps.Store, deps.Site, deps.Store.Sessions(), cfg, deps.Catalog, deps.Inertia)
	jobStore := caisjobs.NewStore(deps.Store.DB())
	enqueue := jobs.CaisEnqueuer{Jobs: jobStore}
	dashboard := handlers.NewDashboardHandler(deps.Store, enqueue, deps.Site, cfg, deps.Inertia)
	cockpit := handlers.NewCockpitHandler(deps.Store, deps.Site, cfg, deps.Inertia)
	skus := handlers.NewSKUHandler(deps.Store, deps.Site, cfg, deps.Inertia)
	finance := handlers.NewFinanceHandler(deps.Store, deps.Site, cfg, deps.Inertia)
	factory := handlers.NewFactoryHandler(deps.Store, deps.Site, cfg, deps.Inertia)
	conteudo := handlers.NewContentHandler(deps.Store, deps.Site, cfg, deps.Inertia)
	anuncios := handlers.NewAdHandler(deps.Store, deps.Site, cfg, deps.Inertia)
	channels := handlers.NewChannelHandler(deps.Store, enqueue, deps.Site, cfg, deps.Inertia)
	tts := tiktok.LoadConfig()
	shop := handlers.NewShopHandlerWithTikTok(deps.Store, enqueue, deps.Site, cfg, tts.Ready(), deps.Inertia)
	oauth := handlers.NewTikTokOAuthHandler(deps.Store, enqueue, tts, cfg, deps.Inertia)
	creator := handlers.NewCreatorHandler(deps.Store, deps.Site, cfg, deps.Inertia)
	insights := handlers.NewInsightsHandler(deps.Store, deps.Site, cfg, deps.Inertia)

	loginLimit := middleware.NewRateLimiter(10, cfg)
	resetLimit := middleware.NewRateLimiter(10, cfg)
	contactLimit := middleware.NewRateLimiter(20, cfg)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := session.UserID(r); !ok {
			home.ServeHTTP(w, r)
			return
		}
		cockpit.ServeHTTP(w, r)
	})
	r.Get("/contact", contact.Get)
	r.Post("/contact", contactLimit.Middleware(http.HandlerFunc(contact.Post)).ServeHTTP)
	r.Get("/login", auth.Login)
	r.Post("/login", loginLimit.Middleware(http.HandlerFunc(auth.LoginPost)).ServeHTTP)
	r.Get("/signup", auth.SignUp)
	r.Post("/signup", loginLimit.Middleware(http.HandlerFunc(auth.SignUpPost)).ServeHTTP)
	r.Get("/forgot-password", auth.ForgotPassword)
	r.Post("/forgot-password", resetLimit.Middleware(http.HandlerFunc(auth.ForgotPasswordPost)).ServeHTTP)
	r.Get("/reset-password", auth.ResetPassword)
	r.Post("/reset-password", resetLimit.Middleware(http.HandlerFunc(auth.ResetPasswordPost)).ServeHTTP)
	r.Post("/logout", auth.LogoutPost)
	r.Get("/dashboard", middleware.RequireAuthFunc("/login", cockpit.ServeHTTP))
	r.Get("/ranking", middleware.RequireAuthFunc("/login", dashboard.ServeHTTP))
	r.Get("/skus", middleware.RequireAuthFunc("/login", skus.Index))
	r.Post("/skus", middleware.RequireAuthFunc("/login", skus.Create))
	r.Get("/dre", middleware.RequireAuthFunc("/login", finance.DRE))
	r.Post("/dre", middleware.RequireAuthFunc("/login", finance.BookSave))
	r.Get("/caixa", middleware.RequireAuthFunc("/login", finance.Cash))
	r.Post("/caixa", middleware.RequireAuthFunc("/login", finance.CashCreate))
	r.Get("/fabrica", middleware.RequireAuthFunc("/login", factory.Show))
	r.Get("/conteudo", middleware.RequireAuthFunc("/login", conteudo.Index))
	r.Post("/conteudo", middleware.RequireAuthFunc("/login", conteudo.Create))
	r.Get("/anuncios", middleware.RequireAuthFunc("/login", anuncios.Index))
	r.Post("/anuncios", middleware.RequireAuthFunc("/login", anuncios.Create))
	r.Get("/shops/new", shop.New)
	r.Post("/shops", shop.Create)
	r.Post("/shops/{id}/sync", cais.IntParam("id", shop.Sync))
	r.Get("/tiktok/connect", oauth.Connect)
	r.Get("/tiktok/callback", oauth.Callback)
	r.Post("/channels/{channel}/connect", middleware.RequireAuthFunc("/login", cais.StringParam("channel", channels.Connect)))
	r.Get("/creators/{id}", middleware.RequireAuthFunc("/login", cais.IntParam("id", creator.Show)))
	r.Get("/orders", middleware.RequireAuthFunc("/login", insights.Orders))
	r.Get("/products", middleware.RequireAuthFunc("/login", insights.Products))
	r.Get("/mix", middleware.RequireAuthFunc("/login", insights.Mix))
	r.Get("/risco", middleware.RequireAuthFunc("/login", insights.Risk))
	r.Get("/horarios", middleware.RequireAuthFunc("/login", insights.Hours))
	r.Get("/lives", middleware.RequireAuthFunc("/login", insights.Lives))
	r.Get("/pares", middleware.RequireAuthFunc("/login", insights.Pairs))
}
