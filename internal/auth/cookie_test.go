package auth

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSignedCookie(t *testing.T) {
	s, err := New()
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	id, err := s.Issue(w)
	if err != nil {
		t.Fatal(err)
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "user_id" || !cookies[0].HttpOnly || cookies[0].Path != "/" {
		t.Fatalf("cookies: %v", cookies)
	}
	c := cookies[0]
	_, sig, _ := strings.Cut(c.Value, ":")
	for _, tc := range []struct{ value, want string }{
		{c.Value, id}, {"other:" + sig, ""}, {id + ":" + strings.Repeat("0", 64), ""},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		c.Value = tc.value
		r.AddCookie(c)
		got, err := s.User(r)
		if err != nil || got != tc.want {
			t.Errorf("got %q, %v; want %q", got, err, tc.want)
		}
	}
}
