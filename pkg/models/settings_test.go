package models

import "testing"

func TestConnectionString(t *testing.T) {
	cases := []struct {
		name string
		url  string
		want string
		err  bool
	}{
		{"libsql url", "libsql://db-org.turso.io", "libsql://db-org.turso.io", false},
		{"https url", "https://db-org.turso.io", "https://db-org.turso.io", false},
		{"websocket url", "ws://localhost:8080", "ws://localhost:8080", false},
		{"local file", "file:/var/lib/libsql.db", "file:/var/lib/libsql.db", false},
		{"bare host gets libsql scheme", "db-org.turso.io", "libsql://db-org.turso.io", false},
		{"whitespace is trimmed", "  libsql://db-org.turso.io  ", "libsql://db-org.turso.io", false},
		{"empty url", "   ", "", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			settings := &PluginSettings{URL: tc.url}
			got, err := settings.ConnectionString()

			if tc.err {
				if err == nil {
					t.Fatalf("expected an error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("ConnectionString() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestAuthToken(t *testing.T) {
	if got := (&PluginSettings{}).AuthToken(); got != "" {
		t.Errorf("expected empty token, got %q", got)
	}

	settings := &PluginSettings{Secrets: &SecretPluginSettings{AuthToken: "  token  "}}
	if got := settings.AuthToken(); got != "token" {
		t.Errorf("expected trimmed token, got %q", got)
	}
}
