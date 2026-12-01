package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestSockudoAppValidate(t *testing.T) {
	valid := SockudoApp{
		ID:                       "shop-rt",
		Name:                     "Shop Realtime",
		Key:                      "shop-key-01",
		Secret:                   "shop-secret-01",
		Enabled:                  true,
		MaxConnections:           10000,
		MaxClientEventsPerSecond: 500,
		EnableClientMessages:     true,
		EnableUserAuthentication: true,
		AllowedOrigins:           []string{"*", "http://localhost:5173"},
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("expected valid SockudoApp to pass, got error: %v", err)
	}

	cases := []struct {
		name string
		edit func(a *SockudoApp)
	}{
		{
			name: "invalid id with spaces",
			edit: func(a *SockudoApp) { a.ID = "bad id" },
		},
		{
			name: "empty id",
			edit: func(a *SockudoApp) { a.ID = "" },
		},
		{
			name: "key too short",
			edit: func(a *SockudoApp) { a.Key = "abc" },
		},
		{
			name: "secret too short",
			edit: func(a *SockudoApp) { a.Secret = "123" },
		},
		{
			name: "secret with spaces",
			edit: func(a *SockudoApp) { a.Secret = "bad secret" },
		},
		{
			name: "zero max connections",
			edit: func(a *SockudoApp) { a.MaxConnections = 0 },
		},
		{
			name: "too many max client events per second",
			edit: func(a *SockudoApp) { a.MaxClientEventsPerSecond = 200000 },
		},
		{
			name: "origin with newline",
			edit: func(a *SockudoApp) { a.AllowedOrigins = []string{"http://localhost\nevil"} },
		},
		{
			name: "origin too long",
			edit: func(a *SockudoApp) { a.AllowedOrigins = []string{strings.Repeat("a", 257)} },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := valid
			tc.edit(&candidate)
			err := candidate.Validate()
			if err == nil {
				t.Fatalf("expected validation error for %s", tc.name)
			}
			if !errors.Is(err, ErrInvalidState) {
				t.Fatalf("expected ErrInvalidState, got %v", err)
			}
		})
	}
}
