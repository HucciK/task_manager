package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"task_manager/internal/config"
	"task_manager/internal/metrics"
	tasksRepository "task_manager/internal/repository/tasks"
	mysqlTasksStorage "task_manager/internal/repository/tasks/mysql"
	taskCache "task_manager/internal/repository/tasks/redis"
	teamsRepository "task_manager/internal/repository/teams"
	mysqlTeamsStorage "task_manager/internal/repository/teams/mysql"
	teamCache "task_manager/internal/repository/teams/redis"
	userRepository "task_manager/internal/repository/user"
	mysqlUserStorage "task_manager/internal/repository/user/mysql"
	userCache "task_manager/internal/repository/user/redis"
	"task_manager/internal/service"
	"task_manager/internal/transport/http"
	"task_manager/internal/transport/http/v1"
	"task_manager/internal/transport/http/v1/handlers/tasks"
	"task_manager/internal/transport/http/v1/handlers/teams"
	"task_manager/internal/transport/http/v1/handlers/user"
	"task_manager/internal/transport/http/v1/middleware"
	"task_manager/internal/usecase"
	mysqlConn "task_manager/pkg/mysql"
	redisConn "task_manager/pkg/redis"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/rs/zerolog"
)

type App struct {
	logger zerolog.Logger
}

func NewApp(logger zerolog.Logger) *App {
	return &App{
		logger: logger,
	}
}

func (a *App) Run(configPath string) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	db, err := mysqlConn.NewMySQLDatabase(ctx, &cfg.Database)
	if err != nil {
		return fmt.Errorf("connect mysql: %w", err)
	}
	defer db.Close()

	if err = migrations(db, cfg.Database.MigrationsPath); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrations: %w", err)
	}

	rdb, err := redisConn.NewRedis(ctx, &cfg.Redis)
	if err != nil {
		return fmt.Errorf("connect redis: %w", err)
	}
	defer rdb.Close()

	usersCache := userCache.NewUserCache(rdb)
	teamsCache := teamCache.NewTeamCache(rdb)
	tasksCache := taskCache.NewTaskCache(rdb)

	usersStorage := mysqlUserStorage.NewUserStorage(db)
	teamsStorage := mysqlTeamsStorage.NewTeamStorage(db)
	tasksStorage := mysqlTasksStorage.NewTaskStorage(db)

	usersRepo := userRepository.NewRepository(usersCache, usersStorage)
	teamsRepo := teamsRepository.NewRepository(teamsCache, teamsStorage)
	tasksRepo := tasksRepository.NewRepository(tasksCache, tasksStorage)

	authService := service.NewAuthService(cfg.JWT.Secret, cfg.JWT.Expiration)
	usersService := service.NewUserService(usersRepo)
	teamsService := service.NewTeamsService(teamsRepo)
	tasksService := service.NewTasksService(tasksRepo)

	usersUsecase := usecase.NewUserUsecase(authService, usersService)
	teamsUsecase := usecase.NewTeamsUsecase(teamsService, usersService)
	tasksUsecase := usecase.NewTasksUsecase(tasksService, teamsService)

	usersHandler := user.NewHandler(usersUsecase)
	teamsHandler := teams.NewHandler(teamsUsecase)
	tasksHandler := tasks.NewHandler(tasksUsecase)

	authMiddleware := middleware.NewAuthMiddleware(authService)
	metricsMiddleware := middleware.NewMetricsMiddleware()

	v1Router := v1.NewV1Router(usersHandler, teamsHandler, tasksHandler, authMiddleware, metricsMiddleware)
	v1Router.Handle("/metrics", metrics.NewPrometheusHandler())
	server := http.NewHTTPServer(v1Router)

	go func() {
		if err := server.Run(); err != nil {
			a.logger.Error().Err(err).Msg("server stopped")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	if err := server.Shutdown(ctx); err != nil {
		a.logger.Error().Err(err).Msg("shutdown error")
	}
	return nil
}

func migrations(db *sql.DB, migrationsPath string) error {
	driver, err := mysql.WithInstance(db, &mysql.Config{})
	if err != nil {
		return err
	}
	p := fmt.Sprintf("file://%s", migrationsPath)
	m, err := migrate.NewWithDatabaseInstance(p, "mysql", driver)
	if err != nil {
		return err
	}
	return m.Up()
}
