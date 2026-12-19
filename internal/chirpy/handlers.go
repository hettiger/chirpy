package chirpy

import (
	"net/http"
	"unicode/utf8"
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
		srv.respondWithError(w, http.StatusBadRequest, "Invalid or missing request parameters")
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

func (srv *server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	type data struct {
		Hits int32
	}

	srv.renderTemplate(w, http.StatusOK, "metrics.html", data{
		Hits: srv.state.fileserverHits.Load(),
	})
}

func (srv *server) handleReset(w http.ResponseWriter, r *http.Request) {
	srv.state.fileserverHits.Store(0)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (srv *server) handlerPublicFS() http.Handler {
	return http.StripPrefix("/app", http.FileServerFS(srv.public))
}
