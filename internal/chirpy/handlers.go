package chirpy

import (
	"errors"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

func (srv *server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (srv *server) handleValidateChirp(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}

	type response struct {
		CleanedBody string `json:"cleaned_body"`
	}

	params, err := decodeRequestBody[parameters](r, srv.logger)
	if err != nil {
		srv.respondWithDecodeError(w)
		return
	}

	if utf8.RuneCountInString(params.Body) > srv.config.chirpMaxLen {
		srv.respondWithError(w, http.StatusBadRequest, "Chirp is too long")
		return
	}

	srv.respondWithJSON(w, http.StatusOK, response{
		CleanedBody: cleanProfanity(params.Body),
	})
}

func (srv *server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email string `json:"email"`
	}

	type response struct {
		Id        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Email     string    `json:"email"`
	}

	params, err := decodeRequestBody[parameters](r, srv.logger)
	if err != nil {
		srv.respondWithDecodeError(w)
		return
	}

	user, err := srv.database.CreateUser(r.Context(), params.Email)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code.Name() == "unique_violation" {
			srv.respondWithError(w, http.StatusConflict, "A user with this email does already exist")
		} else {
			srv.logger.Printf("error creating user: %s", err)
			srv.respondWithError(w, http.StatusInternalServerError, "Something went wrong")
		}
		return
	}

	srv.respondWithJSON(w, http.StatusCreated, response{
		Id:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
	})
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
