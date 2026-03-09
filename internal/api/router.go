package api

import (
	"github.com/gofiber/fiber/v3"
	sqlc "github.com/nadhir-dev/url-shortener/db/sqlc"
	http "github.com/nadhir-dev/url-shortener/internal/delivery/http"
	"github.com/nadhir-dev/url-shortener/internal/infastructure/database"
	"github.com/nadhir-dev/url-shortener/internal/middlewares"
)



func DefineRoutes(app *fiber.App , queries *sqlc.Queries) {
	authMiddlewares:= middlewares.Authetication{UserRepo: database.UserRepo{Query: queries}}

	//users
	usersHandler :=http.NewUserHandler(queries)
	usersRouter:=app.Group("/users")
	
	usersRouter.Post("/signup",usersHandler.Signup)
	usersRouter.Post("/signin",usersHandler.Signin)
	usersRouter.Patch("/me",authMiddlewares.Protect(true), usersHandler.UpdateProfile)
	usersRouter.Delete("/me",authMiddlewares.Protect(true), usersHandler.DeleteAccount)
	usersRouter.Post("/upgrade",authMiddlewares.Protect(true), usersHandler.UpgradePlan)
	usersRouter.Delete("/downgrade",authMiddlewares.Protect(true), usersHandler.DowngradePlan)

	//links
	linkHandler :=http.NewLinkHandler(queries)
	linkRouter:=app.Group("/links")

	linkRouter.Post("/",authMiddlewares.Protect(true), linkHandler.AddNewLink)
	linkRouter.Get("/",authMiddlewares.Protect(true), linkHandler.GetMyLinks)
	linkRouter.Get("/:id",authMiddlewares.Protect(false), linkHandler.GetLink)
	linkRouter.Patch("/:id",authMiddlewares.Protect(true), linkHandler.UpdateLink)
	linkRouter.Delete("/:id",authMiddlewares.Protect(true), linkHandler.DeleteLink)
	linkRouter.Patch("/:id/pause",authMiddlewares.Protect(true), linkHandler.PauseLink)
	linkRouter.Patch("/:id/resume",authMiddlewares.Protect(true), linkHandler.ResumeLink)

	//redirect
	redirectHandler :=http.NewRedirectRouter(queries)
	redirectRouter:=app.Group("/")

	redirectRouter.All("/to/:signature",authMiddlewares.Protect(false), redirectHandler.Redirect)
	redirectRouter.All("/redirect/:id",authMiddlewares.Protect(false), redirectHandler.RedirectById)

}