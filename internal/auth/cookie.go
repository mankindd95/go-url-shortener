package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
)

const cookieName = "user_id"

var ErrMalformed = errors.New("malformed user cookie")

type Signer struct {
	key [32]byte
}

func New() (*Signer, error) {
	s := new(Signer)
	_, err := rand.Read(s.key[:])
	return s, err
}

func (s *Signer) signature(id string) []byte {
	mac := hmac.New(sha256.New, s.key[:])
	mac.Write([]byte(id))
	return mac.Sum(nil)
}

// User возвращает пустой ID для отсутствующей cookie или неверной подписи.
func (s *Signer) User(r *http.Request) (string, error) {
	c, err := r.Cookie(cookieName)
	if errors.Is(err, http.ErrNoCookie) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	id, sig, ok := strings.Cut(c.Value, ":")
	if !ok || id == "" || sig == "" || strings.Contains(sig, ":") {
		return "", ErrMalformed
	}
	actual, err := hex.DecodeString(sig)
	if err != nil || !hmac.Equal(s.signature(id), actual) {
		return "", nil
	}
	return id, nil
}

func (s *Signer) Issue(w http.ResponseWriter) (string, error) {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	id := hex.EncodeToString(buf[:])
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: id + ":" + hex.EncodeToString(s.signature(id)),
		Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
	return id, nil
}
