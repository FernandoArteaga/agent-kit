package signup

import (
	"encoding/json"
	"errors"
	"net/http"
)

type Store interface {
	Create(email, password string) error
}

var ErrExists = errors.New("already exists")

func Handler(s Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		if err := Validate(req); err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		switch err := s.Create(req.Email, req.Password); {
		case errors.Is(err, ErrExists):
			http.Error(w, "email taken", http.StatusConflict)
		case err != nil:
			http.Error(w, "internal error", http.StatusInternalServerError)
		default:
			w.WriteHeader(http.StatusCreated)
		}
	}
}
