package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
	"github.com/philosowaffle/traggo/config/mode"
	"github.com/rs/zerolog"
)

var (
	prefix        = "traggo"
	files         = []string{".env.development.local", ".env.development", ".env.local", ".env"}
	absoluteFiles = []string{"/etc/traggo/server.ini"}
	osExecutable  = os.Executable
	osStat        = os.Stat
)

// Config represents the application configuration.
type Config struct {
	Port                   int           `default:"3030"`
	LogLevel               LogLevel      `default:"info" split_words:"true"`
	DefaultUserName        string        `default:"admin" split_words:"true"`
	DefaultUserPass        string        `default:"admin" split_words:"true"`
	PassStrength           int           `default:"10" split_words:"true"`
	DatabaseDialect        string        `default:"sqlite3" split_words:"true"`
	DatabaseConnection     string        `default:"data/traggo.db" split_words:"true"`
	GraphQLMaxBodyBytes    int64         `default:"262144" envconfig:"GRAPHQL_MAX_BODY_BYTES"`
	GraphQLComplexityLimit int           `default:"500" envconfig:"GRAPHQL_COMPLEXITY_LIMIT"`
	CookieForceSecure      bool          `default:"false" split_words:"true"`
	LoginMaxAttempts       int           `default:"10" split_words:"true"`
	LoginAttemptWindow     time.Duration `default:"15m" split_words:"true"`
	ReadHeaderTimeout      time.Duration `default:"5s" split_words:"true"`
	ReadTimeout            time.Duration `default:"30s" split_words:"true"`
	WriteTimeout           time.Duration `default:"60s" split_words:"true"`
	IdleTimeout            time.Duration `default:"120s" split_words:"true"`
	ShutdownTimeout        time.Duration `default:"5s" split_words:"true"`
}

// Get loads the application config.
func Get() (Config, []FutureLog) {
	var logs []FutureLog
	dir, log := getExecutableOrWorkDir()
	if log != nil {
		logs = append(logs, *log)
	}

	for _, file := range getFiles(dir) {
		_, fileErr := osStat(file)
		if fileErr == nil {
			if err := godotenv.Load(file); err != nil {
				logs = append(logs, FutureLog{
					Level: zerolog.FatalLevel,
					Msg:   fmt.Sprintf("cannot load file %s: %s", file, err)})
			} else {
				logs = append(logs, FutureLog{
					Level: zerolog.DebugLevel,
					Msg:   fmt.Sprintf("Loading file %s", file)})
			}
		} else if os.IsNotExist(fileErr) {
			continue
		} else {
			logs = append(logs, FutureLog{
				Level: zerolog.WarnLevel,
				Msg:   fmt.Sprintf("cannot read file %s because %s", file, fileErr)})
		}
	}

	config := Config{}
	err := envconfig.Process(prefix, &config)
	if err != nil {
		logs = append(logs, FutureLog{
			Level: zerolog.FatalLevel,
			Msg:   fmt.Sprintf("cannot parse env params: %s", err)})
	} else {
		if config.GraphQLMaxBodyBytes <= 0 {
			logs = append(logs, FutureLog{
				Level: zerolog.FatalLevel,
				Msg:   fmt.Sprintf("TRAGGO_GRAPHQL_MAX_BODY_BYTES must be greater than 0, got %d", config.GraphQLMaxBodyBytes)})
		}
		if config.GraphQLComplexityLimit < 0 {
			logs = append(logs, FutureLog{
				Level: zerolog.FatalLevel,
				Msg:   fmt.Sprintf("TRAGGO_GRAPHQL_COMPLEXITY_LIMIT must be 0 or greater, got %d", config.GraphQLComplexityLimit)})
		}
		if config.LoginMaxAttempts < 0 {
			logs = append(logs, FutureLog{
				Level: zerolog.FatalLevel,
				Msg:   fmt.Sprintf("TRAGGO_LOGIN_MAX_ATTEMPTS must be 0 or greater, got %d", config.LoginMaxAttempts)})
		}
		if config.LoginAttemptWindow <= 0 {
			logs = append(logs, FutureLog{
				Level: zerolog.FatalLevel,
				Msg:   fmt.Sprintf("TRAGGO_LOGIN_ATTEMPT_WINDOW must be greater than 0, got %s", config.LoginAttemptWindow)})
		}
		for _, d := range []struct {
			name string
			v    time.Duration
		}{
			{"TRAGGO_READ_HEADER_TIMEOUT", config.ReadHeaderTimeout},
			{"TRAGGO_READ_TIMEOUT", config.ReadTimeout},
			{"TRAGGO_WRITE_TIMEOUT", config.WriteTimeout},
			{"TRAGGO_IDLE_TIMEOUT", config.IdleTimeout},
			{"TRAGGO_SHUTDOWN_TIMEOUT", config.ShutdownTimeout},
		} {
			if d.v <= 0 {
				logs = append(logs, FutureLog{
					Level: zerolog.FatalLevel,
					Msg:   fmt.Sprintf("%s must be greater than 0, got %s", d.name, d.v)})
			}
		}
	}

	return config, logs
}

func getExecutableOrWorkDir() (string, *FutureLog) {
	dir, err := getExecutableDir()
	// when using `go run main.go` the executable lives in th temp directory therefore the env.development
	// will not be read, this enforces that the current work directory is used in dev mode.
	if err != nil || mode.Get() == mode.Dev {
		return filepath.Dir("."), err
	}
	return dir, nil
}

func getExecutableDir() (string, *FutureLog) {
	ex, err := osExecutable()
	if err != nil {
		return "", &FutureLog{
			Level: zerolog.ErrorLevel,
			Msg:   "Could not get path of executable using working directory instead. " + err.Error()}
	}
	return filepath.Dir(ex), nil
}

func getFiles(relativeTo string) []string {
	var result []string
	for _, file := range files {
		result = append(result, filepath.Join(relativeTo, file))
	}
	homeDir, err := os.UserHomeDir()
	if err == nil {
		result = append(result, filepath.Join(homeDir, ".config/traggo/server.ini"))
	}
	result = append(result, absoluteFiles...)
	return result
}
