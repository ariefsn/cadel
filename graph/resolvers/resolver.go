package resolvers

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

import "github.com/ariefsn/cadel/pkg/models"

type Resolver struct {
	AuthService  models.AuthService
	EmailService models.EmailService
	UserService  models.UserService
	SiteService  models.SiteService
}
