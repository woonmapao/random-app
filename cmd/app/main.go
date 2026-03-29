package main

import (
	"errors"
	"log"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/gofiber/template/html/v2"
	"github.com/joho/godotenv"
	gormlogger "gorm.io/gorm/logger"

	"github.com/woonmapao/random-app/internal/application/service"
	"github.com/woonmapao/random-app/internal/config"
	"github.com/woonmapao/random-app/internal/infrastructure/database"
	apphandler "github.com/woonmapao/random-app/internal/infrastructure/handler"
	"github.com/woonmapao/random-app/internal/infrastructure/middleware"
	"github.com/woonmapao/random-app/internal/infrastructure/repository"
	apptemplates "github.com/woonmapao/random-app/templates"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	db, err := database.OpenPostgres(cfg.DatabaseURL, gormlogger.Warn)
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	jwtMgr := middleware.NewManager(cfg.JWTSecret)
	authSvc := service.NewAuthService(userRepo, jwtMgr)

	engine := html.NewFileSystem(http.FS(apptemplates.Files), ".html")

	app := fiber.New(fiber.Config{
		Views: engine,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			var fe *fiber.Error
			if errors.As(err, &fe) {
				code = fe.Code
			}
			return c.Status(code).SendString(err.Error())
		},
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(requestid.New())

	templates := apphandler.NewTemplateHandler()
	authHTTP := apphandler.NewAuthHandler(authSvc)

	app.Get("/", templates.Index)
	app.Get("/register", templates.RegisterPage)
	app.Post("/api/register", authHTTP.APIRegister)
	app.Post("/api/login", authHTTP.APILogin)
	app.Post("/api/refresh", authHTTP.Refresh)

	app.Get("/dashboard", templates.Dashboard)
	app.Get("/api/me", jwtMgr.RequireAccess(), authHTTP.Me)

	log.Printf("listening on %s", cfg.Port)
	log.Fatal(app.Listen(cfg.Port))
}
