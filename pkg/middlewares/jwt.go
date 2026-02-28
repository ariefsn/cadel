package middlewares

import (
	"context"
	"net/http"
	"strings"

	"github.com/ariefsn/cadel/pkg/constant"
	"github.com/ariefsn/cadel/pkg/helper"
)

func Jwt() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			accessToken := r.Header.Get(string(constant.HeaderAuthorization))

			if accessToken == "" {
				helper.ResponseJsonError(w, constant.ResponseStatusRequiredAccessToken, constant.ResponseStatusRequiredAccessToken.String(), http.StatusBadRequest)
				return
			}

			if accessToken != "" {
				splitted := strings.Split(accessToken, " ")
				if len(splitted) > 1 {
					accessToken = splitted[1]
				}

				// TODO: Check blacklist
				claims, err := helper.JwtVerify[helper.JwtClaims](accessToken)
				if err != nil {
					helper.ResponseJsonError(w, constant.ResponseStatusInvalidAccessToken, constant.ResponseStatusInvalidAccessToken.String(), http.StatusBadRequest)
					return
				}

				if !claims.IsAccessToken() {
					helper.ResponseJsonError(w, constant.ResponseStatusInvalidAccessToken, constant.ResponseStatusInvalidAccessToken.String(), http.StatusBadRequest)
					return
				}

				newCtx := context.WithValue(r.Context(), constant.JwtClaimsCtxKey, claims)
				r = r.WithContext(newCtx)
			}

			next.ServeHTTP(w, r)
		})
	}
}
