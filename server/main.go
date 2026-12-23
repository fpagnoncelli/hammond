package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"hammond/controllers"
	"hammond/db"
	"hammond/service"

	"github.com/gin-contrib/location"
	"github.com/gin-gonic/gin"
	"github.com/go-co-op/gocron/v2"
	_ "github.com/joho/godotenv/autoload"
)

func main() {
	var err error
	db.DB, err = db.Init()
	if err != nil {
		log.Printf("cannot open the database: %v", err)
	} else {
		db.Migrate()
	}
	r := gin.New()
	// Attachment links carry the access token in the query string: keep it out of the log.
	r.Use(gin.LoggerWithConfig(gin.LoggerConfig{
		SkipQueryString: true,
		SkipPaths:       []string{healthLivePath, healthReadyPath},
		// The address of a calendar is a secret.
		Skip: func(c *gin.Context) bool { return strings.HasPrefix(c.Request.URL.Path, "/api/calendar/") },
	}))
	// Registered before setupSettings so probes never touch the settings table.
	registerHealth(r)

	r.Use(compress())
	// Inside the compression, which would answer 200 after a panic.
	r.Use(gin.Recovery())
	r.Use(setupSettings())
	r.Use(location.Default())
	r.Use(securityHeaders("./dist"))
	registerFrontend(r, "./dist")
	// Shares are taken by the service worker; without it, just open the app.
	r.POST("/share-target", func(c *gin.Context) { c.Redirect(http.StatusSeeOther, "/") })
	router := r.Group("/api", controllers.LimitBody)

	controllers.RegisterAnonController(router)
	controllers.RegisterAnonMasterConroller(router)
	controllers.RegisterSetupController(router)
	controllers.RegisterOIDCController(router)
	controllers.RegisterCalendarController(router)

	router.Use(controllers.AuthMiddleware, controllers.RecordChanges)
	controllers.RegisterUserController(router)
	controllers.RegisterMastersController(router)
	controllers.RegisterAuthController(router)
	controllers.RegisterVehicleController(router)
	controllers.RegisterFilesController(router)
	controllers.RegisteImportController(router)
	controllers.RegisterReportsController(router)
	controllers.RegisterBackupController(router)
	controllers.RegisterReminderController(router)
	controllers.RegisterApiKeyController(router)
	controllers.RegisterOdoReadingController(router)

	go assetEnv()
	scheduler := initCron()

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// Stop cleanly on SIGTERM (docker stop, Kubernetes) and Ctrl+C.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("Listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown: %v", err)
	}
	if scheduler != nil {
		if err := scheduler.Shutdown(); err != nil {
			log.Printf("scheduler shutdown: %v", err)
		}
	}
	if db.DB != nil {
		if sqlDB, err := db.DB.DB(); err == nil {
			sqlDB.Close()
		}
	}
	log.Println("Stopped")
}
func setupSettings() gin.HandlerFunc {
	return func(c *gin.Context) {

		setting := db.GetOrCreateSetting()
		c.Set("setting", setting)
		c.Writer.Header().Set("X-Clacks-Overhead", "GNU Terry Pratchett")

		c.Next()
	}
}

func initCron() gocron.Scheduler {
	scheduler, err := gocron.NewScheduler()
	if err != nil {
		log.Printf("cannot start scheduler: %v", err)
		return nil
	}
	hourly := func(name string, task func()) {
		if _, err := scheduler.NewJob(
			gocron.DurationJob(time.Hour),
			gocron.NewTask(task),
			gocron.WithSingletonMode(gocron.LimitModeReschedule),
			gocron.WithStartAt(gocron.WithStartImmediately()),
		); err != nil {
			log.Printf("cannot schedule %s: %v", name, err)
		}
	}
	if service.GetBackupConfig().Scheduled {
		hourly("backups", func() {
			if err := service.CreateScheduledBackup(); err != nil {
				log.Printf("backup failed: %v", err)
			}
		})
	} else {
		log.Println("Scheduled backups disabled (DISABLE_BACKUPS=true)")
	}
	hourly("automatic expenses", service.RecordDueExpenses)
	hourly("notifications", func() { service.NotifyReminders(time.Now()) })
	scheduler.Start()
	return scheduler
}

func assetEnv() {
	log.Println("Config Dir: ", os.Getenv("CONFIG"))
	log.Println("Assets Dir: ", os.Getenv("DATA"))
}
