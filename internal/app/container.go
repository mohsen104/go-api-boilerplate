package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	contract "github.com/yourorg/my-app/internal/contracts/notification"
	"github.com/yourorg/my-app/internal/modules/auth"
	"github.com/yourorg/my-app/internal/modules/notification"
	"github.com/yourorg/my-app/internal/modules/user"
	"github.com/yourorg/my-app/internal/platform/middleware"
	"github.com/yourorg/my-app/internal/platform/observability/metrics"
	"github.com/yourorg/my-app/internal/platform/security"
	apperrors "github.com/yourorg/my-app/pkg/errors"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/yourorg/my-app/docs"
	"github.com/yourorg/my-app/internal/modules/file"
	"github.com/yourorg/my-app/internal/modules/item"
	"github.com/yourorg/my-app/internal/platform/health"
)

// registerRoutes constructs feature dependencies in the composition root.
func registerRoutes(engine *gin.Engine, a *App, observability *metrics.Metrics) {
	healthHandler := health.NewHandler(a.DB, a.Cache, a.Config.App.Version)
	if a.Storage != nil {
		healthHandler.AddDependency("object_storage", a.Storage)
	}
	health.RegisterRoutes(engine, healthHandler)
	repo := item.NewRepository(a.DB.Pool)
	service := item.NewService(repo)
	api := engine.Group(fmt.Sprintf("/api/%s", a.Config.App.APIVersion))
	item.RegisterRoutes(api, item.NewHandler(service))
	users := user.NewRepository(a.DB.Pool)
	profiles := auth.NewProfileCache(a.Cache, a.Config.Auth.ProfileCacheTTL)
	userService := user.NewService(users, a.TxManager, profiles)
	jwt := security.NewJWTManager(a.Config.JWT.Secret, a.Config.JWT.Issuer, a.Config.JWT.AccessTokenTTL).WithAudience(a.Config.JWT.Audience)
	authService := auth.NewService(auth.NewRepository(a.DB.Pool), users, a.TxManager, jwt, auth.NewLoginGuard(a.Cache, a.Config.Auth), profiles, a.Logger, *a.Config)
	// Both token validation and an active-account check apply to every protected route.
	authenticate := middleware.AuthenticateAccount(jwt, accountChecker{users})
	user.RegisterRoutes(api, user.NewHandler(userService), authenticate)
	initializeNotifications(a)
	if a.Notifications != nil {
		notification.RegisterRoutes(api, a.Notifications.Handler, authenticate, a.Config.Notification.AdminEnabled)
	}

	if a.Storage != nil {
		files := file.NewService(file.NewRepository(a.DB.Pool), a.Storage, a.TxManager, a.Config.Files, a.Logger)
		file.RegisterRoutes(api, file.NewHandler(files, a.Config.Files).WithDownloadObserver(observability), authenticate)
		a.BackgroundTasks = append(a.BackgroundTasks, files.RunCleanup)
	}
	// Public auth endpoints are registered separately from protected profile/session routes.
	auth.RegisterRoutes(api, auth.NewHandler(authService), authenticate, auth.RateLimiter(a.Cache, a.Logger, "login", a.Config.Auth.LoginRateLimit, a.Config.Auth.RateLimitWindow, true), auth.RateLimiter(a.Cache, a.Logger, "register", a.Config.Auth.RegisterRateLimit, a.Config.Auth.RateLimitWindow, true))
	if !a.Config.IsProduction() {
		docs.SwaggerInfo.BasePath = fmt.Sprintf("/api/%s", a.Config.App.APIVersion)
		engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}
}

type accountChecker struct{ repo user.Repository }

func (a accountChecker) Active(ctx context.Context, id uuid.UUID) (bool, error) {
	_, err := a.repo.GetByID(ctx, id)
	if errors.Is(err, user.ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}

// Product adapters are configured before NewServer; neither roles nor admin rights are inferred.
type notificationResolver struct{ app *App }

func (r notificationResolver) Resolve(ctx context.Context, target contract.Target) ([]uuid.UUID, error) {
	if r.app.NotificationResolver == nil {
		return nil, apperrors.NewBadRequestError("group/role recipient resolution is not configured")
	}
	return r.app.NotificationResolver.Resolve(ctx, target)
}

type notificationAuthorizer struct{ app *App }

func (a notificationAuthorizer) CanManageNotifications(ctx context.Context, user uuid.UUID) (bool, error) {
	if a.app.NotificationAuthorizer == nil {
		return false, nil
	}
	return a.app.NotificationAuthorizer.CanManageNotifications(ctx, user)
}
func initializeNotifications(a *App) {
	if !a.Config.Notification.Enabled || a.Notifications != nil {
		return
	}
	a.Notifications = notification.NewModule(a.DB.Pool, a.Cache, a.TxManager, a.Config.Notification, a.Logger, notificationResolver{a}, notificationAuthorizer{a})
	a.BackgroundTasks = append(a.BackgroundTasks, a.Notifications.Run, a.Notifications.Service.RunRetention)
}
