package checker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheck(t *testing.T) {
	tests := []struct {
		name       string
		code       int
		delay      time.Duration
		closed     bool // shut the server down before the request
		wantStatus Status
		wantCode   int
		wantErr    bool
	}{
		{name: "ok", code: 200, wantStatus: StatusUp, wantCode: 200},
		{name: "server error", code: 500, wantStatus: StatusDown, wantCode: 500},
		{name: "timeout", code: 200, delay: time.Second, wantStatus: StatusDown, wantErr: true},
		{name: "unreachable", code: 200, closed: true, wantStatus: StatusDown, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				select {
				case <-time.After(tt.delay):
					w.WriteHeader(tt.code)
				case <-r.Context().Done():
				}
			}))
			defer srv.Close()

			if tt.closed {
				srv.Close()
			}

			ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancel()

			got := Check(ctx, srv.Client(), srv.URL)

			if got.Status != tt.wantStatus {
				t.Errorf("Status = %q, want %q", got.Status, tt.wantStatus)
			}
			if got.StatusCode != tt.wantCode {
				t.Errorf("StatusCode = %d, want %d", got.StatusCode, tt.wantCode)
			}
			if (got.Err != nil) != tt.wantErr {
				t.Errorf("Err = %v, wantErr %v", got.Err, tt.wantErr)
			}
		})
	}
}
