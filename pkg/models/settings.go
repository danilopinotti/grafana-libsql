package models

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

// PluginSettings holds the non-secret configuration of a libsql data source
// instance. It is stored in jsonData and is readable from the frontend.
type PluginSettings struct {
	// URL is the libsql connection target. Examples:
	//   libsql://my-db-my-org.turso.io      (Turso, remote)
	//   https://my-db-my-org.turso.io       (Turso over HTTP)
	//   file:/var/lib/grafana/libsql.db     (local file, embedded engine)
	URL string `json:"url"`

	Secrets *SecretPluginSettings `json:"-"`
}

// SecretPluginSettings holds values that are stored in secureJsonData and are
// only ever sent to the backend.
type SecretPluginSettings struct {
	AuthToken string `json:"authToken"`
}

// ConnectionString validates the configured URL and returns the DSN that is
// handed to the libsql driver.
func (s *PluginSettings) ConnectionString() (string, error) {
	url := strings.TrimSpace(s.URL)
	if url == "" {
		return "", fmt.Errorf("libsql URL is required")
	}

	// Be forgiving with bare hosts such as "my-db.turso.io" or
	// "localhost:8080" and assume libsql:// for remote targets.
	if !strings.Contains(url, "://") && !strings.HasPrefix(url, "file:") {
		url = "libsql://" + url
	}

	return url, nil
}

// AuthToken returns the configured Turso auth token, if any.
func (s *PluginSettings) AuthToken() string {
	if s.Secrets == nil {
		return ""
	}
	return strings.TrimSpace(s.Secrets.AuthToken)
}

// LoadPluginSettings parses the data source instance settings into
// PluginSettings.
func LoadPluginSettings(source backend.DataSourceInstanceSettings) (*PluginSettings, error) {
	settings := PluginSettings{}
	if len(source.JSONData) > 0 {
		if err := json.Unmarshal(source.JSONData, &settings); err != nil {
			return nil, fmt.Errorf("could not unmarshal PluginSettings json: %w", err)
		}
	}

	settings.Secrets = loadSecretPluginSettings(source.DecryptedSecureJSONData)

	return &settings, nil
}

func loadSecretPluginSettings(source map[string]string) *SecretPluginSettings {
	return &SecretPluginSettings{
		AuthToken: source["authToken"],
	}
}
