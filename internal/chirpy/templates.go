package chirpy

import (
	"bytes"
	"html/template"
	"net/http"
)

func (srv *server) renderTemplate(w http.ResponseWriter, status int, name string, data any) {
	tpl, err := template.ParseFS(srv.templates, name)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	var ob bytes.Buffer
	if err := tpl.Execute(&ob, data); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	ob.WriteTo(w)
}
