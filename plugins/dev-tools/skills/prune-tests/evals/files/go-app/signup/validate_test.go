package signup

import (
	"errors"
	"testing"
)

func TestValidate(t *testing.T) {
	cases := []struct {
		name string
		req  Request
		want error
	}{
		{"ok", Request{"a@b.co", "correcthorsebattery"}, nil},
		{"no at", Request{"ab.co", "correcthorsebattery"}, ErrEmail},
		{"at first", Request{"@b.co", "correcthorsebattery"}, ErrEmail},
		{"at last", Request{"a@", "correcthorsebattery"}, ErrEmail},
		{"short password", Request{"a@b.co", "short"}, ErrPassword},
		{"exactly min length", Request{"a@b.co", "123456789012"}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Validate(tc.req); !errors.Is(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestMinPasswordLen(t *testing.T) {
	if MinPasswordLen != 12 {
		t.Fatal("MinPasswordLen changed")
	}
}
