package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/config"
	"github.com/philosowaffle/traggo/config/mode"
	"github.com/philosowaffle/traggo/database"
	"github.com/philosowaffle/traggo/device"
	"github.com/philosowaffle/traggo/export"
	"github.com/philosowaffle/traggo/graphql"
	"github.com/philosowaffle/traggo/health"
	"github.com/philosowaffle/traggo/logger"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/oidc"
	"github.com/philosowaffle/traggo/server"
	"github.com/philosowaffle/traggo/ui"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

var (
	// BuildMode will be set via ldflags
	BuildMode = mode.Dev
	// BuildCommit will be set via ldflags
	BuildCommit = "-"
	// BuildVersion will be set via ldflags
	BuildVersion = "develop"
	// BuildDate will be set via ldflags
	BuildDate = "unknown"
)

func main() {
	mode.Set(BuildMode)

	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(runHealthcheck())
	}

	version := model.Version{Commit: BuildCommit, BuildDate: BuildDate, Name: BuildVersion}

	conf, errs := config.Get()
	logger.Init(conf.LogLevel.AsZeroLogLevel())
	log.Info().Str("commit", BuildCommit).Str("buildDate", BuildDate).Str("buildMode", BuildMode).Str("version", BuildVersion).Msg("Traggo")

	exit := false
	for _, err := range errs {
		log.WithLevel(err.Level).Msg(err.Msg)
		exit = exit || err.Level == zerolog.FatalLevel || err.Level == zerolog.PanicLevel
	}
	if exit {
		os.Exit(1)
	}
	log.Debug().Interface("config", conf).Msg("Using")

	db := initDatabase(conf)

	stopCleanUp := initCleanUp(db)

	router, err := initRouter(db, conf, version)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize the router")
	}

	log.Info().Int("port", conf.Port).Msg("Start listening")
	opts := server.Options{
		Port:              conf.Port,
		ReadHeaderTimeout: conf.ReadHeaderTimeout,
		ReadTimeout:       conf.ReadTimeout,
		WriteTimeout:      conf.WriteTimeout,
		IdleTimeout:       conf.IdleTimeout,
		ShutdownTimeout:   conf.ShutdownTimeout,
	}
	if err := server.Start(router, opts); err != nil {
		log.Fatal().Err(err).Msg("Server Error")
	}
	stopCleanUp <- true
}

func runHealthcheck() int {
	conf, errs := config.Get()
	for _, err := range errs {
		if err.Level == zerolog.FatalLevel || err.Level == zerolog.PanicLevel {
			fmt.Fprintln(os.Stderr, err.Msg)
			return 1
		}
	}
	url := fmt.Sprintf("http://127.0.0.1:%d%s", conf.Port, health.Path)
	if err := health.Check(url, 3*time.Second); err != nil {
		fmt.Fprintf(os.Stderr, "healthcheck failed: %s\n", err)
		return 1
	}
	return 0
}

func initRouter(db *gorm.DB, conf config.Config, version model.Version) (http.Handler, error) {
	var resolverOpts []graphql.Option
	if conf.OIDC.DisablePasswordLogin {
		resolverOpts = append(resolverOpts, graphql.WithPasswordLoginDisabled())
	}
	gqlHandler := graphql.Handler(
		"/graphql",
		graphql.NewResolver(db, conf.PassStrength, version, device.NewLoginLimiter(conf.LoginMaxAttempts, conf.LoginAttemptWindow), resolverOpts...),
		graphql.NewDirective(),
		graphql.Limits{
			MaxBodyBytes:    conf.GraphQLMaxBodyBytes,
			ComplexityLimit: conf.GraphQLComplexityLimit,
		})

	router := mux.NewRouter()
	router.Use(auth.Middleware(db, auth.Options{ForceSecureCookie: conf.CookieForceSecure}))
	router.HandleFunc("/graphql", gqlHandler)
	router.Handle("/export/timespans", export.Handler(db)).Methods(http.MethodGet)
	if err := oidc.Register(router, db, conf.OIDC, conf.PassStrength); err != nil {
		return nil, err
	}
	ui.Register(router)
	return health.Wrap(router), nil
}

func initDatabase(conf config.Config) *gorm.DB {
	db, err := database.New(conf.DatabaseDialect, conf.DatabaseConnection)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to the database")
	}
	created, err := database.EnsureDefaultUser(db, conf.DefaultUserName, conf.DefaultUserPass, conf.PassStrength)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to ensure default user")
	}
	if created {
		log.Info().Msg("Creating default user.")
	}

	return db
}

func initCleanUp(db *gorm.DB) chan<- bool {
	stopCleanUp := make(chan bool)
	go auth.CleanUp(db, time.Minute*10, stopCleanUp)
	return stopCleanUp
}
