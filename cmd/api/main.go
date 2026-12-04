package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"greenlight.kotbarsik96.net/internal/data"
	"greenlight.kotbarsik96.net/internal/env"
	"greenlight.kotbarsik96.net/internal/mailer"
)

const version = "1.0.0"

type config struct {
	port int
	env  string // "dev" | "prod"

	db struct {
		dsn          string
		maxOpenConns int
		maxIdleConns int
		maxIdleTime  time.Duration
	}

	limiter struct {
		rps     float64
		burst   int
		enabled bool
	}

	smtp struct {
		host     string
		port     int
		username string
		password string
		sender   string
	}

	cors struct {
		trustedOrigins []string
	}
}

type application struct {
	config config
	logger *slog.Logger
	models data.Models
	mailer *mailer.Mailer
	wg     sync.WaitGroup
}

func openDB(cfg config) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.db.dsn)
	fmt.Println(cfg.db.dsn)
	if err != nil {
		return nil, err
	}

	// максимальное количество открытых (используемых + ожидающих) соединений.
	// при передаче значения <=0 лимит отсутствует
	db.SetMaxOpenConns(cfg.db.maxOpenConns)

	// максимальное количество ожидающих соединений.
	// при передаче значения <= 0 лимито отсутствует
	db.SetMaxIdleConns(cfg.db.maxIdleConns)

	// максимальное время ожидания для соединения.
	// значение <= 0 означает, что закрываться соединения из-за превышения времени ожидания не будут
	db.SetConnMaxIdleTime(cfg.db.maxIdleTime)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
	}))

	err := godotenv.Load()
	if err != nil {
		logger.Error("не удалось загрузить переменные окружения")
		os.Exit(1)
	}

	var cfg config

	cfg.cors.trustedOrigins = strings.Fields(os.Getenv("GREENLIGHT_TRUSTED_ORIGINS"))

	flag.IntVar(&cfg.port, "port", env.GetInt("GREENLIGHT_APP_PORT"), "Порт API сервера")
	flag.StringVar(&cfg.env, "env", os.Getenv("GREENLIGHT_APP_ENV"), "Окружение: dev | prod")

	// db
	flag.StringVar(&cfg.db.dsn, "db-dsn", os.Getenv("GREENLIGHT_DB_DSN"), "Ссылка (DSN) на подключение к базе данных")
	flag.IntVar(&cfg.db.maxOpenConns, "db-max-open-conns", env.GetInt("GRENLIGHT_DB_MAX_OPEN_CONNS"), "максимальное количество открытых соединений в PostgreSQL")
	flag.IntVar(&cfg.db.maxIdleConns, "db-max-idle-conns", env.GetInt("GRENLIGHT_DB_MAX_IDLE_CONNS"), "максимальное количество соединений в режиме ожидания в PostgreSQL")
	flag.DurationVar(&cfg.db.maxIdleTime, "db-max-idle-time", time.Duration(env.GetInt("GREENLIGHT_DB_MAX_IDLE_MINUTES"))*time.Minute, "максимальное время режима ожидания для PostgreSQL. Можно передавать значения в формате 300ms, 5s, 2h45m, etc")

	flag.Float64Var(&cfg.limiter.rps, "limiter-rps", env.GetFloat64("GREENLIGHT_LIMITER_RPS"), "максимальное количество запросов в секунду для rate-limiter'а")
	flag.IntVar(&cfg.limiter.burst, "limiter-burst", env.GetInt("GREENLIGHT_LIMITER_BURST"), "максимальное значение burst-запросов для rate-limiter'а")
	flag.BoolVar(&cfg.limiter.enabled, "enabled", env.GetBool("GREENLIGHT_LIMITER_ENABLED"), "включен ли rate-limiter")

	flag.StringVar(&cfg.smtp.host, "smtp-host", os.Getenv("GREENLIGHT_SMTP_HOST"), "хост SMTP")
	flag.IntVar(&cfg.smtp.port, "smtp-port", env.GetInt("GREENLIGHT_SMTP_PORT"), "порт SMTP")
	flag.StringVar(&cfg.smtp.username, "smtp-username", os.Getenv("GREENLIGHT_SMTP_USERNAME"), "имя пользователя SMTP")
	flag.StringVar(&cfg.smtp.password, "smtp-password", os.Getenv("GREENLIGHT_SMTP_PASSWORD"), "пароль пользователя SMTP")
	flag.StringVar(&cfg.smtp.sender, "smtp-sender", os.Getenv("GREENLIGHT_SMTP_SENDER"), "отправитель SMTP")

	// функция не вызывается, когда флаг не передан: используется значение по умолчанию
	flag.Func("cors-trusted-origins", "Список доверенных CORS-origin'ов через пробел", func(val string) error {
		cfg.cors.trustedOrigins = strings.Fields(val)
		return nil
	})

	flag.Parse()

	db, err := openDB(cfg)
	if err != nil {
		logger.Error("не удалось установить соединение с базой данных: " + err.Error())
		os.Exit(1)
	}

	defer db.Close()

	logger.Info("установлено соединение с базой данных")

	mailer, err := mailer.New(cfg.env, cfg.smtp.host, cfg.smtp.port, cfg.smtp.username, cfg.smtp.password, cfg.smtp.sender)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	app := &application{
		config: cfg,
		logger: logger,
		models: data.NewModels(db),
		mailer: mailer,
	}

	err = app.serve()
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
}
