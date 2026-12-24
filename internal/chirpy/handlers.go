package chirpy

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/hettiger/chirpy/internal/auth"
	"github.com/hettiger/chirpy/internal/database"
	"github.com/lib/pq"
)

func (srv *server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (srv *server) handleGetChirps(w http.ResponseWriter, r *http.Request) {
	var authorID uuid.NullUUID
	if r.URL.Query().Has("author_id") {
		if id, err := uuid.Parse(r.URL.Query().Get("author_id")); err == nil {
			authorID.UUID = id
			authorID.Valid = true
		} else {
			srv.respondWithError(w, http.StatusBadRequest, "author_id is not a valid UUID")
			return
		}
	}

	sort := database.SortOrderAsc
	if r.URL.Query().Has("sort") {
		sortRAW := r.URL.Query().Get("sort")
		if sortRAW != "asc" && sortRAW != "desc" {
			srv.respondWithError(w, http.StatusBadRequest, "sort must be asc or desc")
			return
		}
		sort = database.SortOrder(sortRAW)
	}

	chirps, err := srv.database.GetChirps(r.Context(), database.GetChirpsParams{
		AuthorID: authorID,
		Sort:     sort,
	})
	if err != nil {
		srv.logger.Printf("error getting all chirps: %s", err)
		srv.respondWithInternalServerError(w)
		return
	}

	srv.respondWithJSON(w, http.StatusOK, newChirpsFromDB(chirps))
}

func (srv *server) handleGetChirp(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		srv.respondWithError(w, http.StatusBadRequest, "Invalid chirp ID")
		return
	}

	chirp, err := srv.database.GetChirp(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			srv.respondWithNotFoundError(w, "Chirp")
		} else {
			srv.logger.Printf("error getting chirp: %s", err)
			srv.respondWithInternalServerError(w)
		}
		return
	}

	srv.respondWithJSON(w, http.StatusOK, newChirpFromDB(chirp))
}

func (srv *server) handleDeleteChirp(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		srv.respondWithError(w, http.StatusBadRequest, "Invalid chirp ID")
		return
	}

	userID := authUserID(r)

	chirp, err := srv.database.GetChirp(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			srv.respondWithNotFoundError(w, "Chirp")
		} else {
			srv.logger.Printf("error getting chirp: %s", err)
			srv.respondWithInternalServerError(w)
		}
		return
	}

	if chirp.UserID != userID {
		srv.respondWithForbiddenError(w)
		return
	}

	if err := srv.database.DeleteChirp(r.Context(), chirp.ID); err != nil {
		srv.logger.Printf("error deleting chirp: %s", err)
		srv.respondWithInternalServerError(w)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (srv *server) handleCreateChirp(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}

	userID := authUserID(r)

	params, err := decodeRequestBody[parameters](r, srv.logger)
	if err != nil {
		srv.respondWithDecodeError(w)
		return
	}

	cleanedBody := strings.TrimSpace(cleanProfanity(params.Body))

	if cleanedBody == "" {
		srv.respondWithError(w, http.StatusBadRequest, "Chirp body must not be empty")
		return
	}

	if utf8.RuneCountInString(cleanedBody) > srv.config.chirpMaxLen {
		srv.respondWithError(w, http.StatusBadRequest, "Chirp is too long")
		return
	}

	chirp, err := srv.database.CreateChirp(r.Context(), database.CreateChirpParams{
		Body:   cleanedBody,
		UserID: userID,
	})
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code.Name() == "foreign_key_violation" {
			srv.respondWithUnauthorizedError(w) // stale token; the user does no longer exist.
		} else {
			srv.logger.Printf("error creating chirp: %s", err)
			srv.respondWithInternalServerError(w)
		}
		return
	}

	srv.respondWithJSON(w, http.StatusCreated, newChirpFromDB(chirp))
}

func (srv *server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	params, err := decodeRequestBody[parameters](r, srv.logger)
	if err != nil {
		srv.respondWithDecodeError(w)
		return
	}

	hashedPassword, err := auth.HashPassword(params.Password)
	if err != nil {
		srv.logger.Printf("error hashing password: %s", err)
		srv.respondWithInternalServerError(w)
		return
	}

	user, err := srv.database.CreateUser(r.Context(), database.CreateUserParams{
		Email:          params.Email,
		HashedPassword: hashedPassword,
	})
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code.Name() == "unique_violation" {
			srv.respondWithError(w, http.StatusConflict, "A user with this email does already exist")
		} else {
			srv.logger.Printf("error creating user: %s", err)
			srv.respondWithInternalServerError(w)
		}
		return
	}

	srv.respondWithJSON(w, http.StatusCreated, newUserFromDB(user))
}

func (srv *server) handleUpdateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	userID := authUserID(r)

	params, err := decodeRequestBody[parameters](r, srv.logger)
	if err != nil {
		srv.respondWithDecodeError(w)
		return
	}

	hashedPassword, err := auth.HashPassword(params.Password)
	if err != nil {
		srv.logger.Printf("error hashing password: %s", err)
		srv.respondWithInternalServerError(w)
		return
	}

	dbUser, err := srv.database.UpdateUser(r.Context(), database.UpdateUserParams{
		ID:             userID,
		Email:          params.Email,
		HashedPassword: hashedPassword,
	})
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code.Name() == "unique_violation" {
			srv.respondWithError(w, http.StatusConflict, "A user with this email does already exist")
		} else if errors.Is(err, sql.ErrNoRows) {
			srv.respondWithUnauthorizedError(w) // stale token; user does no longer exist.
		} else {
			srv.logger.Printf("error updating user: %s", err)
			srv.respondWithInternalServerError(w)
		}
		return
	}

	srv.respondWithJSON(w, http.StatusOK, newUserFromDB(dbUser))
}

func (srv *server) handleLogin(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	params, err := decodeRequestBody[parameters](r, srv.logger)
	if err != nil {
		srv.respondWithDecodeError(w)
		return
	}

	dbUser, err := srv.database.FindUserByEmail(r.Context(), params.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			srv.respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		} else {
			srv.logger.Printf("error finding user: %s", err)
			srv.respondWithInternalServerError(w)
		}
		return
	}

	ok, err := auth.CheckPasswordHash(params.Password, dbUser.HashedPassword)
	if err != nil {
		srv.logger.Printf("error checking password hash: %s", err)
		srv.respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}

	if !ok {
		srv.respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}

	token, err := auth.MakeJWT(dbUser.ID, srv.config.jwtSecret, time.Hour)
	if err != nil {
		srv.logger.Printf("error creating JWT: %s", err)
		srv.respondWithInternalServerError(w)
		return
	}

	refreshToken, err := srv.database.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:     auth.MakeRefreshToken(),
		UserID:    dbUser.ID,
		ExpiresAt: time.Now().Add(60 * 24 * time.Hour),
	})
	if err != nil {
		srv.logger.Printf("error creating refresh token: %s", err)
		srv.respondWithInternalServerError(w)
		return
	}

	srv.respondWithJSON(w, http.StatusOK, newLoginFromDB(dbUser, token, refreshToken))
}

func (srv *server) handlePolkaWebhook(w http.ResponseWriter, r *http.Request) {
	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil || !auth.CheckAPIKey(apiKey, srv.config.polkaKey) {
		srv.respondWithUnauthorizedError(w)
		return
	}

	type data struct {
		UserID uuid.UUID `json:"user_id"`
	}

	type parameters struct {
		Event string `json:"event"`
		Data  data   `json:"data"`
	}

	params, err := decodeRequestBody[parameters](r, srv.logger)
	if err != nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if params.Event != "user.upgraded" {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if _, err := srv.database.UpdateUserIsChirpyRed(r.Context(), database.UpdateUserIsChirpyRedParams{
		ID:          params.Data.UserID,
		IsChirpyRed: true,
	}); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			srv.respondWithNotFoundError(w, "User")
		} else {
			srv.logger.Printf("error updating user is chirpy red status: %s", err)
			srv.respondWithInternalServerError(w)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (srv *server) handleRefresh(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		srv.respondWithUnauthorizedError(w)
		return
	}

	dbRow, err := srv.database.FindUserByRefreshToken(r.Context(), refreshToken)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			srv.respondWithUnauthorizedError(w)
		} else {
			srv.logger.Printf("error finding refresh token: %s", err)
			srv.respondWithInternalServerError(w)
		}
		return
	}

	if dbRow.ExpiresAt.Before(time.Now()) {
		srv.respondWithUnauthorizedError(w)
		return
	}

	if dbRow.RevokedAt.Valid && dbRow.RevokedAt.Time.Before(time.Now()) {
		srv.respondWithUnauthorizedError(w)
		return
	}

	token, err := auth.MakeJWT(dbRow.ID, srv.config.jwtSecret, time.Hour)
	if err != nil {
		srv.logger.Printf("error creating JWT: %s", err)
		srv.respondWithInternalServerError(w)
		return
	}

	srv.respondWithJSON(w, http.StatusOK, accessToken{
		Token: token,
	})
}

func (srv *server) handleRevoke(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		srv.respondWithUnauthorizedError(w)
		return
	}

	if _, err := srv.database.RevokeRefreshToken(r.Context(), database.RevokeRefreshTokenParams{
		Token: refreshToken,
		RevokedAt: sql.NullTime{
			Time:  time.Now(),
			Valid: true,
		},
	}); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			srv.respondWithUnauthorizedError(w)
		} else {
			srv.logger.Printf("error revoking refresh token: %s", err)
			srv.respondWithInternalServerError(w)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (srv *server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	type data struct {
		Hits int32
	}

	srv.renderTemplate(w, http.StatusOK, "metrics.html", data{
		Hits: srv.state.fileserverHits.Load(),
	})
}

func (srv *server) handleReset(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	if srv.config.platform != "dev" {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte("Forbidden"))
		return
	}

	err := srv.database.DeleteUsers(r.Context())
	if err != nil {
		srv.logger.Printf("error deleting users: %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Internal server error"))
		return
	}

	srv.state.fileserverHits.Store(0)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (srv *server) handlerPublicFS() http.Handler {
	return http.StripPrefix("/app", http.FileServerFS(srv.public))
}

func (srv *server) handlerDocsFS() http.Handler {
	return http.StripPrefix("/docs", http.FileServerFS(srv.docs))
}
