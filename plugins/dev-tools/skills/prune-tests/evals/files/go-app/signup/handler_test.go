package signup

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakeStore struct {
	err   error
	calls int
}

func (f *fakeStore) Create(_, _ string) error { f.calls++; return f.err }

func do(t *testing.T, s Store, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	Handler(s)(rec, httptest.NewRequest(http.MethodPost, "/signup", strings.NewReader(body)))
	return rec
}

const good = `{"email":"a@b.co","password":"correcthorsebattery"}`

func TestHandlerCreated(t *testing.T) {
	if rec := do(t, &fakeStore{}, good); rec.Code != http.StatusCreated {
		t.Fatalf("code %d", rec.Code)
	}
}

func TestHandlerBadJSON(t *testing.T) {
	if rec := do(t, &fakeStore{}, `{`); rec.Code != http.StatusBadRequest {
		t.Fatalf("code %d", rec.Code)
	}
}

func TestHandlerInvalidEmailNoAt(t *testing.T) {
	if rec := do(t, &fakeStore{}, `{"email":"ab.co","password":"correcthorsebattery"}`); rec.Code != 422 {
		t.Fatalf("code %d", rec.Code)
	}
}

func TestHandlerInvalidEmailAtFirst(t *testing.T) {
	if rec := do(t, &fakeStore{}, `{"email":"@b.co","password":"correcthorsebattery"}`); rec.Code != 422 {
		t.Fatalf("code %d", rec.Code)
	}
}

func TestHandlerInvalidEmailAtLast(t *testing.T) {
	if rec := do(t, &fakeStore{}, `{"email":"a@","password":"correcthorsebattery"}`); rec.Code != 422 {
		t.Fatalf("code %d", rec.Code)
	}
}

func TestHandlerShortPassword(t *testing.T) {
	if rec := do(t, &fakeStore{}, `{"email":"a@b.co","password":"short"}`); rec.Code != 422 {
		t.Fatalf("code %d", rec.Code)
	}
}

func TestHandlerConflict(t *testing.T) {
	if rec := do(t, &fakeStore{err: ErrExists}, good); rec.Code != http.StatusConflict {
		t.Fatalf("code %d", rec.Code)
	}
}

func TestHandlerStoreError(t *testing.T) {
	if rec := do(t, &fakeStore{err: errors.New("db down")}, good); rec.Code != http.StatusInternalServerError {
		t.Fatalf("code %d", rec.Code)
	}
}

func TestHandlerCallsStoreOnce(t *testing.T) {
	s := &fakeStore{}
	do(t, s, good)
	time.Sleep(200 * time.Millisecond)
	if s.calls != 1 {
		t.Fatalf("calls %d", s.calls)
	}
}

func TestHandlerIsHandlerFunc(t *testing.T) {
	var _ http.HandlerFunc = Handler(&fakeStore{})
}
