package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"shortener/internal/auth"
	"shortener/internal/storage"
)

const base = "http://localhost:8080"

func newHandler(t *testing.T) http.Handler {
	t.Helper()
	signer, err := auth.New()
	if err != nil {
		t.Fatal(err)
	}
	return New(storage.New(), signer, base)
}

func request(t *testing.T, h http.Handler, method, path, body string, c *http.Cookie, status int) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if c != nil {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != status {
		t.Fatalf("%s %s: got %d, want %d: %s", method, path, w.Code, status, w.Body)
	}
	return w
}

func cookie(t *testing.T, w *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range w.Result().Cookies() {
		if c.Name == "user_id" && c.Value != "" {
			return c
		}
	}
	t.Fatal("missing user_id")
	return nil
}

func TestShortenAndHistory(t *testing.T) {
	h := newHandler(t)
	var alice *http.Cookie
	var want []map[string]string
	for _, original := range []string{"https://example.org/path?key=1#test", "http://example.com/"} {
		w := request(t, h, "POST", "/api/shorten", `{"url":"`+original+`"}`, alice, 201)
		if alice == nil {
			alice = cookie(t, w)
		}
		var response map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		short := response["result"]
		if !strings.HasPrefix(short, base+"/") || short == base+"/" {
			t.Fatalf("short URL: %q", short)
		}
		redirect := request(t, h, "GET", short, "", nil, 307)
		if got := redirect.Header().Get("Location"); got != original {
			t.Fatalf("Location: %q", got)
		}
		want = append(want, map[string]string{"short_url": short, "original_url": original})
	}
	request(t, h, "POST", "/api/shorten", `{"url":"https://other.example"}`, nil, 201)
	history := request(t, h, "GET", "/api/user/urls", "", alice, 200)
	var got []map[string]string
	if err := json.Unmarshal(history.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	id, _, _ := strings.Cut(alice.Value, ":")
	alice.Value = id + ":bad"
	fresh := request(t, h, "GET", "/api/user/urls", "", alice, 204)
	if strings.HasPrefix(cookie(t, fresh).Value, id+":") {
		t.Fatal("reused forged identity")
	}
}

func TestEmptyHistoryAndInvalidCookies(t *testing.T) {
	h := newHandler(t)
	w := request(t, h, "GET", "/api/user/urls", "", nil, 204)
	if w.Body.Len() != 0 {
		t.Fatal("unexpected body")
	}
	request(t, h, "GET", "/api/user/urls", "", cookie(t, w), 204)
	for _, value := range []string{"", "no-separator", ":signature", "id:", "a:b:c"} {
		c := &http.Cookie{Name: "user_id", Value: value}
		request(t, h, "GET", "/api/user/urls", "", c, 401)
		cookie(t, request(t, h, "POST", "/api/shorten", `{"url":"https://example.com"}`, c, 201))
	}
}

func TestInvalidRequests(t *testing.T) {
	h := newHandler(t)
	for _, body := range []string{"", "{", "{}", `{"url":""}`, `{"url":"/path"}`, `{"url":"https://"}`, `{"url":"javascript:alert(1)"}`, `{"url":"https://example.com"} {}`} {
		request(t, h, "POST", "/api/shorten", body, nil, 400)
	}
	request(t, h, "GET", "/unknown", "", nil, 404)
	request(t, h, "GET", "/api/shorten", "", nil, 405)
}
