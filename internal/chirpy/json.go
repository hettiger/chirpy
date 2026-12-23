package chirpy

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
)

func decodeRequestBody[T any](r *http.Request, l *log.Logger) (T, error) {
	decoder := json.NewDecoder(r.Body)
	var params T
	err := decoder.Decode(&params)
	if err != nil {
		l.Printf("error decoding request parameters: %s", err)
	}
	return params, err
}

func (srv *server) respondWithDecodeError(w http.ResponseWriter) {
	srv.respondWithError(w, http.StatusBadRequest, "Invalid or missing request parameters")
}

func (srv *server) respondWithNotFoundError(w http.ResponseWriter, subject string) {
	srv.respondWithError(w, http.StatusNotFound, subject+" does not exist")
}

func (srv *server) respondWithInternalServerError(w http.ResponseWriter) {
	srv.respondWithError(w, http.StatusInternalServerError, "Something went wrong")
}

func (srv *server) respondWithUnauthorizedError(w http.ResponseWriter) {
	srv.respondWithError(w, http.StatusUnauthorized, "Unauthorized")
}

func (srv *server) respondWithForbiddenError(w http.ResponseWriter) {
	srv.respondWithError(w, http.StatusForbidden, "Forbidden")
}

func (srv *server) respondWithError(w http.ResponseWriter, status int, message string) {
	type resError struct {
		Error string `json:"error"`
	}

	srv.respondWithJSON(w, status, resError{
		Error: message,
	})
}

func (srv *server) respondWithJSON(w http.ResponseWriter, status int, data any) {
	var ob bytes.Buffer
	encoder := json.NewEncoder(&ob)

	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if err := encoder.Encode(data); err != nil {
		srv.logger.Printf("error encoding response: %s", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"Something went wrong"}`))
		return
	}

	w.WriteHeader(status)
	ob.WriteTo(w)
}
