package application

import "github.com/QMEOWQ/urlShortener/internal/mw"

// initRouter initializes the http router
func (a *Application) initRouter() {
	// user authentication /api/auth
	u := a.e.Group("/api/auth")

	// user login and registration
	u.POST("/login", a.userHandler.Login)
	u.POST("/register", a.userHandler.Register)
	u.POST("/forget", a.userHandler.ForgetPassword)
	u.POST("register/:email", a.userHandler.SendEmailCode)

	a.e.GET("/:code", a.urlHandler.RedirectURL)

	// need jwt authentication
	url := a.e.Group("/api", mw.JWTAuther(a.jwt))
	url.POST("/url", a.urlHandler.CreateURL)
	url.GET("/urls", a.urlHandler.GetURLs)
	url.DELETE("/url/:code", a.urlHandler.DeleteURL)
	url.PATCH("/url/:code", a.urlHandler.UpdateURLDuration)
}
