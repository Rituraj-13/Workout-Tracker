package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/Rituraj-13/workout-tracker/internal/store"
	"github.com/Rituraj-13/workout-tracker/internal/tokens"
	"github.com/Rituraj-13/workout-tracker/internal/utils"
)

type UserMiddleware struct {
	UserStore store.UserStore
}

type contextKey string

// UserContextKey is the key used to store the user in the request context
const UserContextKey = contextKey("userKey")

// SetUser is a helper function to set the user in the request context
func SetUser(r *http.Request, user *store.User) *http.Request {
	ctx := context.WithValue(r.Context(), UserContextKey, user)
	return r.WithContext(ctx)
}

// GetUser is a helper function to get the user from the request context
func GetUser(r *http.Request) *store.User {
	user, ok := r.Context().Value(UserContextKey).(*store.User)
	if !ok {
		panic("missing user in request") 
	}
	return user
}

// Authenticate is a middleware that checks for the presence of an Authorization header and validates the token
func (um *UserMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Authorization")
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			// No token provided, set user to AnnonymousUser and continue
			r = SetUser(r, store.AnnonymousUser)
			next.ServeHTTP(w, r)
			return
		}

		headerParts := strings.Split(authHeader, " ")
		if len(headerParts) != 2 || headerParts[0] != "Bearer" {
			utils.WriteJSON(w, http.StatusUnauthorized, utils.Envelope{"error": "Invalid Authorization header format"})
			return
		}

		token := headerParts[1]
		user, err := um.UserStore.GetUserToken(tokens.ScopeAuth, token)
		if err != nil {
			utils.WriteJSON(w, http.StatusUnauthorized, utils.Envelope{"error": "Invalid token"})
			return
		}

		if user == nil {
			utils.WriteJSON(w, http.StatusUnauthorized, utils.Envelope{"error": "Invalid token"})
			return
		}

		r = SetUser(r, user)
		next.ServeHTTP(w, r)
		return
	})
}

func (um *UserMiddleware) RequireUser(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := GetUser(r)
		if user.IsAnnonymous() {
			utils.WriteJSON(w, http.StatusUnauthorized, utils.Envelope{"error": "You must be authenticated to access this resource"})
			return
		}
		next.ServeHTTP(w, r)
	}
}