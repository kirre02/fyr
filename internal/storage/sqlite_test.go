package storage

import (
	"context"
	"testing"
	"time"

	"github.com/kirre02/fyr/internal/checker"
)

func TestUptime(t *testing.T) {
	const url = "https://example.com"
	now := time.Now()

	up := checker.Result{URL: url, Status: checker.StatusUp, CheckedAt: now}
	down := checker.Result{URL: url, Status: checker.StatusDown, CheckedAt: now}
	old := checker.Result{URL: url, Status: checker.StatusDown, CheckedAt: now.Add(-48 * time.Hour)}
	other := checker.Result{URL: "https://other.com", Status: checker.StatusDown, CheckedAt: now}

	tests := []struct {
		name    string
		results []checker.Result
		wantPct float64
		wantOK  bool
	}{
		{"no history", nil, 0, false},
		{"half up", []checker.Result{up, down}, 50, true},
		{"ignores old rows", []checker.Result{up, old}, 100, true},
		{"ignores other urls", []checker.Result{up, other}, 100, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 1. Öppna en databas med Open i t.TempDir(). t.Fatal vid fel
			// 2. Stäng den med t.Cleanup.
			db := newTestStorage(t)
			ctx := context.Background()
			// 3. Spara varje resultat i tt.results med Save.
			for _, result := range tt.results {
				if err := db.Save(ctx, result); err != nil {
					t.Fatal(err)
				}
			}
			// 4. Anropa Uptime med since = now.Add(-24 * time.Hour).
			pct, ok, err := db.Uptime(ctx, url, now.Add(-24*time.Hour))
			// 5. Jämför med tt.wantPct och tt.wantOK.
			if err != nil {
				t.Fatal(err)
			}
			if pct != tt.wantPct {
				t.Errorf("Uptime() = %v, want %v", pct, tt.wantPct)
			}
			if ok != tt.wantOK {
				t.Errorf("ok = %v, want %v", ok, tt.wantOK)
			}
		})
	}
}

func newTestStorage(t *testing.T) *SQLite {
	t.Helper()

	dbPath := t.TempDir() + "/test.db"
	s, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	})

	return s
}
