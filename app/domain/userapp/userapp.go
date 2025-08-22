// Package userapp provides application layer for user management.
package userapp

import (
	"github.com/jay/dataform-cli/business/domain/userbus"
)

// App represents the user application layer.
type App struct {
	userBus *userbus.Business
}

// NewApp constructs a new user application instance.
func NewApp(userBus *userbus.Business) *App {
	return &App{
		userBus: userBus,
	}
}