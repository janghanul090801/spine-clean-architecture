package application

import (
	"os"

	"github.com/NARUBROWN/spine"
	echoplatform "github.com/NARUBROWN/spine-echo-platform"
	playground "github.com/NARUBROWN/spine-validator-playground"
	"github.com/NARUBROWN/spine/pkg/boot"
	"github.com/NARUBROWN/spine/pkg/constructor"
	"github.com/janghanul090801/spine-clean-architecture/config"
	controller2 "github.com/janghanul090801/spine-clean-architecture/controller"
	"github.com/janghanul090801/spine-clean-architecture/infra/database"
	"github.com/janghanul090801/spine-clean-architecture/infra/model"
	"github.com/janghanul090801/spine-clean-architecture/infra/repository"
	"github.com/janghanul090801/spine-clean-architecture/interceptor"
	"github.com/janghanul090801/spine-clean-architecture/internal/logger"
	"github.com/janghanul090801/spine-clean-architecture/usecase"
)

func BuildApplication() (spine.App, boot.Options, error) {
	config.NewEnv()

	if err := logger.InitLogger(&config.E); err != nil {
		return nil, boot.Options{}, err
	}

	db, err := database.NewDB()
	if err != nil {
		return nil, boot.Options{}, err
	}

	db.RegisterModel(
		(*model.UserModel)(nil),
		(*model.TaskModel)(nil),
	)
	appDB = db

	engine, err := playground.New()
	if err != nil {
		_ = db.Close()
		return nil, boot.Options{}, err
	}

	app := spine.New(echoplatform.Option(), spine.WithValidator(engine))

	app.Constructor(
		// DB
		constructor.Custom(provideDatabase),

		// etc.
		constructor.Custom(provideLogger),
		constructor.Custom(provideContextTimeout),

		// Repository
		constructor.Custom(repository.NewUserRepository),
		constructor.Custom(repository.NewTaskRepository),

		// UseCase
		constructor.Custom(usecase.NewTaskUseCase),
		constructor.Custom(usecase.NewAuthUseCase),
		constructor.Custom(usecase.NewProfileUseCase),

		// Controller
		constructor.Controller(&controller2.TaskController{}),
		constructor.Controller(&controller2.ProfileController{}),
		constructor.Controller(&controller2.AuthController{}),

		// Interceptor
		constructor.Interceptor(&interceptor.TxInterceptor{}),
		constructor.Interceptor(&interceptor.AuthInterceptor{}),
	)

	app.Interceptor(
		interceptor.NewCORSInterceptor(),
		interceptor.NewRateLimitInterceptor(),
		interceptor.NewErrorInterceptor(),
	)

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	options := boot.Options{
		Address:                ":" + port,
		EnableGracefulShutdown: true,
		HTTP: &boot.HTTPOptions{
			OpenAPI: boot.OpenAPIOptions{
				Enabled: true,
				Path:    "/openapi.json",
				Title:   "Spine Clean Architecture API",
				Version: "1.0.0",
			},
		},
	}

	return app, options, nil
}
