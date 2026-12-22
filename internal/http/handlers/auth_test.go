package handlers

import (
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRegisterValidation(t *testing.T) {
	h := &AuthHandler{}
	for _, body := range []string{`{`, `{"email":"bad","password":"Secret123!"}`, `{"email":"a@example.com","password":"short"}`, `{"email":"a@example.com","password":"` + strings.Repeat("a", 73) + `"}`} {
		w := httptest.NewRecorder()
		h.Register(w, httptest.NewRequest("POST", "/auth/register", strings.NewReader(body)))
		if w.Code != 400 {
			t.Fatalf("status %d", w.Code)
		}
	}
}
func TestBcryptSalt(t *testing.T) {
	a, e := bcrypt.GenerateFromPassword([]byte("Secret123!"), 4)
	if e != nil {
		t.Fatal(e)
	}
	b, e := bcrypt.GenerateFromPassword([]byte("Secret123!"), 4)
	if e != nil {
		t.Fatal(e)
	}
	if string(a) == string(b) {
		t.Fatal("salt repeated")
	}
	if bcrypt.CompareHashAndPassword(a, []byte("Secret123!")) != nil || bcrypt.CompareHashAndPassword(a, []byte("wrong")) == nil {
		t.Fatal("password verification")
	}
}
func TestLoginLimit(t *testing.T) {
	h := LoginLimit(2, 20*time.Millisecond)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	for _, want := range []int{200, 200, 429} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/auth/login", nil))
		if w.Code != want {
			t.Fatalf("got %d want %d", w.Code, want)
		}
	}
	time.Sleep(25 * time.Millisecond)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/auth/login", nil))
	if w.Code != 200 {
		t.Fatal("window did not expire")
	}
}
