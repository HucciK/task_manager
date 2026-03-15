package app

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"os/signal"
	"syscall"
	"task_manager/internal/config"
	tasksRepository "task_manager/internal/repository/tasks"
	mysqlTasksStorage "task_manager/internal/repository/tasks/mysql"
	teamsRepository "task_manager/internal/repository/teams"
	mysqlTeamsStorage "task_manager/internal/repository/teams/mysql"
	userRepository "task_manager/internal/repository/user"
	mysqlUserStorage "task_manager/internal/repository/user/mysql"
	"task_manager/internal/repository/user/redis"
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

func (a *App) Run() error {
	// todo parse config PATH
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cfg, err := config.Load("/Users/lifeofhucci/task_manager/config.yaml")
	if err != nil {
		return err
	}
	// TODO: Initialize dependencies
	// - MySQL connection pool
	db, err := mysqlConn.NewMySQLDatabase(ctx, &cfg.Database)
	if err != nil {
		return err
	}
	defer db.Close()
	if err = migrations(db); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	// - Redis client
	rdb, err := redisConn.NewRedis(ctx)
	if err != nil {
		return err
	}
	defer rdb.Close()

	// - Repositories
	userCache := redis.NewUserCache(rdb)
	userStorage := mysqlUserStorage.NewUserStorage(db)
	usersRepo := userRepository.NewRepository(userCache, userStorage)
	teamsRepo := teamsRepository.NewRepository(mysqlTeamsStorage.NewTeamStorage(db))
	tasksRepo := tasksRepository.NewRepository(mysqlTasksStorage.NewTaskStorage(db))
	// - Services
	authService := service.NewAuthService()
	usersService := service.NewUserService(usersRepo)
	teamsService := service.NewTeamsService(teamsRepo)
	tasksService := service.NewTasksService(tasksRepo)
	// - UseCases
	usersUsecase := usecase.NewUserUsecase(authService, usersService)
	teamsUsecase := usecase.NewTeamsUsecase(teamsService, usersService)
	tasksUsecase := usecase.NewTasksUsecase(tasksService, teamsService)
	// - Handlers
	usersHandler := user.NewHandler(usersUsecase)
	teamsHandler := teams.NewHandler(teamsUsecase)
	tasksHandler := tasks.NewHandler(tasksUsecase)
	// - Middlewares
	authMiddleware := middleware.NewAuthMiddleware(authService)
	// - Router
	v1Router := v1.NewV1Router(usersHandler, teamsHandler, tasksHandler, authMiddleware)
	server := http.NewHTTPServer(v1Router)
	go func() {
		if err := server.Run(); err != nil {
			// todo
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	if err := server.Shutdown(ctx); err != nil {
	}
	return nil
}

func migrations(db *sql.DB) error {
	driver, err := mysql.WithInstance(db, &mysql.Config{})
	if err != nil {
		return err
	}
	m, err := migrate.NewWithDatabaseInstance(
		"file://../../migrations", // todo path to migrations
		"mysql",
		driver,
	)
	if err != nil {
		return err
	}
	return m.Up()
}
