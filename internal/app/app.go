package app

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"

	"shortener/internal/auth"
	"shortener/internal/storage"
)

type service struct {
	store   *storage.Memory
	signer  *auth.Signer
	baseURL string
}

type userURL struct {
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

func New(store *storage.Memory, signer *auth.Signer, baseURL string) http.Handler {
	s := &service{store: store, signer: signer, baseURL: baseURL}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/shorten", s.shorten)
	mux.HandleFunc("GET /{id}", s.redirect)
	mux.HandleFunc("GET /api/user/urls", s.history)
	return mux
}

func (s *service) currentUser(w http.ResponseWriter, r *http.Request, strict bool) (string, bool) {
	id, err := s.signer.User(r)
	if errors.Is(err, auth.ErrMalformed) && strict {
		http.Error(w, "invalid user cookie", http.StatusUnauthorized)
		return "", false
	}
	if id == "" && (err == nil || errors.Is(err, auth.ErrMalformed)) {
		id, err = s.signer.Issue(w)
	}
	if err != nil {
		log.Printf("user cookie: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return "", false
	}
	return id, true
}

func (s *service) shorten(w http.ResponseWriter, r *http.Request) {
	var input struct {
		URL string `json:"url"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	u, err := url.Parse(input.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		http.Error(w, "expected an absolute HTTP or HTTPS URL", http.StatusBadRequest)
		return
	}
	user, ok := s.currentUser(w, r, false)
	if !ok {
		return
	}
	id := s.store.Save(user, input.URL)
	writeJSON(w, http.StatusCreated, map[string]string{"result": s.baseURL + "/" + id})
}

func (s *service) redirect(w http.ResponseWriter, r *http.Request) {
	original, ok := s.store.Lookup(r.PathValue("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, original, http.StatusTemporaryRedirect)
}

func (s *service) history(w http.ResponseWriter, r *http.Request) {
	user, ok := s.currentUser(w, r, true)
	if !ok {
		return
	}
	links := s.store.History(user)
	if len(links) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	result := make([]userURL, 0, len(links))
	for _, link := range links {
		result = append(result, userURL{ShortURL: s.baseURL + "/" + link.ID, OriginalURL: link.OriginalURL})
	}
	writeJSON(w, http.StatusOK, result)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("write JSON: %v", err)
	}
}
