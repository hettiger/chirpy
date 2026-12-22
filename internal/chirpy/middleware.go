package chirpy

import (
	"context"
	"net/http"
	"runtime/debug"

	"github.com/google/uuid"
	"github.com/hettiger/chirpy/internal/auth"
)

func (srv *server) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		srv.state.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

type contextKey string

const ctxKeyAuthUserID contextKey = "authUserID"

func (srv *server) middlewareAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		accessToken, err := auth.GetBearerToken(r.Header)
		if err != nil {
			srv.respondWithUnauthorizedError(w)
			return
		}

		userID, err := auth.ValidateJWT(accessToken, srv.config.jwtSecret)
		if err != nil {
			srv.respondWithUnauthorizedError(w)
			return
		}

		ctx := context.WithValue(r.Context(), ctxKeyAuthUserID, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

// authUserID returns the ID of the authenticated user.
//
// It panics if the request did not pass through middlewareAuth. This is a
// programmer error, and panicking keeps call sites free of error handling.
func authUserID(r *http.Request) uuid.UUID {
	id, ok := r.Context().Value(ctxKeyAuthUserID).(uuid.UUID)
	if !ok {
		panic("authUserID called without middlewareAuth")
	}
	return id
}

// middlewareRecover logs panics an responds with internal server errors
func (srv *server) middlewareRecover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				if rec == http.ErrAbortHandler {
					panic(rec)
				}

				srv.logger.Printf("panic: %v\n%s", rec, debug.Stack())
				srv.respondWithInternalServerError(w)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
