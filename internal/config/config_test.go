package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		json    string
		wantErr bool
	}{
		{"valid", `{"urls":["https://go.dev"],"interval":"10s","timeout":"5s"}`, false},
		{"unknown field", `{"urls":["https://go.dev"],"intervals":"10s","timeout":"5s"}`, true},
		{"no urls", `{"urls":[],"interval":"10s","timeout":"5s"}`, true},
		{"bad duration", `{"urls":["https://go.dev"],"interval":"ten","timeout":"5s"}`, true},
		{"zero interval", `{"urls":["https://go.dev"],"interval":"0s","timeout":"5s"}`, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(path, []byte(tt.json), 0o600); err != nil {
				t.Fatal(err)
			}

			_, err := Load(path)
			if (err != nil) != tt.wantErr {
				t.Errorf("Load() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
