package directives

import (
	"context"
	"errors"
	"fmt"

	"github.com/99designs/gqlgen/graphql"
	"github.com/ariefsn/cadel/pkg/constant"
	"github.com/ariefsn/cadel/pkg/helper"
	"github.com/ariefsn/cadel/pkg/logger"
	"github.com/ariefsn/cadel/pkg/models"
	"github.com/casbin/casbin/v2"
)

type DirectiveFunc func(ctx context.Context, obj any, next graphql.Resolver) (res any, err error)

func ProtectedWithCasbin(userRepo models.UserRepository, enforcer *casbin.Enforcer) DirectiveFunc {
	return func(ctx context.Context, obj any, next graphql.Resolver) (any, error) {
		token := helper.AccessTokenFromContext(ctx)

		if token == "" {
			return nil, errors.New("unauthorized")
		}

		claims, err := helper.JwtVerify[helper.JwtClaims](token)

		if err != nil {
			return nil, err
		}

		if !claims.IsAccessToken() {
			return nil, errors.New("invalid access token")
		}

		// check blacklist status
		if err := userRepo.CheckBlacklistToken(ctx, string(claims.Kind), claims.Jti); err != nil {
			return nil, err
		}

		fieldCtx := graphql.GetFieldContext(ctx)
		fieldName := fieldCtx.Field.Name // Operation name
		parent := fieldCtx.Object        // Query | Mutation
		sub := fmt.Sprintf("user:%s", claims.Role)

		ok, err := enforcer.Enforce(sub, parent, fieldName)
		if err != nil {
			return nil, err
		}

		if !ok {
			err = errors.New("unauthorized: role not allowed")
			logger.Error(err, models.M{
				"sub":    sub,
				"parent": parent,
				"field":  fieldName,
			})
			return nil, err
		}

		newCtx := context.WithValue(ctx, constant.JwtClaimsCtxKey, claims)

		return next(newCtx)
	}
}
