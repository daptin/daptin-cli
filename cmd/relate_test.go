package cmd

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/daptin/daptin-cli/client"
	"github.com/daptin/daptin-cli/config"
)

func TestScopedRelationCommands(t *testing.T) {
	for command, method := range map[string]string{"relate": http.MethodPost, "update-relation": http.MethodPatch} {
		t.Run(command, func(t *testing.T) {
			requests := make(chan struct{}, 4)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests <- struct{}{}
				if r.Method != method || r.URL.Path != "/api/world/doc-ref/relationships/usergroup_id" {
					t.Errorf("unexpected relation request: %s %s", r.Method, r.URL.Path)
				}
				if r.Header.Get("Content-Type") != "application/vnd.api+json" {
					t.Error("expected JSON:API content type")
				}
				var body struct {
					Data []struct {
						Type       string
						ID         string
						Attributes map[string]int64
					}
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if len(body.Data) != 1 || body.Data[0].Type != "usergroup" || body.Data[0].ID != "users-ref" {
					t.Errorf("unexpected target: %#v", body.Data)
				} else if attrs := body.Data[0].Attributes; len(attrs) != 2 || attrs["permission"] != 49152 || attrs["expected_permission"] != 0 {
					t.Errorf("unexpected grant attributes: %#v", attrs)
				}
				w.WriteHeader(http.StatusNoContent)
			}))
			defer server.Close()

			args := []string{command, "world", "doc-ref", "usergroup_id", "users-ref", "permission=49152", "expected_permission=0"}
			app := NewApp(&config.Config{}, "test")
			err := app.Run(append([]string{"daptin", "--quiet", "--endpoint", server.URL}, args...))
			if !errors.Is(err, client.ErrScopedRelationshipsUnsupported) || len(requests) != 0 {
				t.Fatalf("expected unsupported operation before any request, got %v and %d requests", err, len(requests))
			}

			app = NewApp(&config.Config{}, "test")
			err = app.Run(append([]string{"daptin", "--quiet", "--endpoint", server.URL, "--scoped-relationships"}, args...))
			if err != nil || len(requests) != 1 {
				t.Fatalf("expected one successful request, got %v and %d requests", err, len(requests))
			}
		})
	}
}

func TestParseRelationAttributesInfersScalarTypes(t *testing.T) {
	attrs, err := parseRelationAttributes([]string{"permission=1032192", "enabled=true", "ratio=1.5", "one=1", "zero=0", "name=users"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if attrs["permission"] != int64(1032192) {
		t.Fatalf("expected int permission, got %#v", attrs["permission"])
	}
	if attrs["enabled"] != true {
		t.Fatalf("expected bool enabled, got %#v", attrs["enabled"])
	}
	if attrs["ratio"] != float64(1.5) {
		t.Fatalf("expected float ratio, got %#v", attrs["ratio"])
	}
	if attrs["one"] != int64(1) {
		t.Fatalf("expected int one, got %#v", attrs["one"])
	}
	if attrs["zero"] != int64(0) {
		t.Fatalf("expected int zero, got %#v", attrs["zero"])
	}
	if attrs["name"] != "users" {
		t.Fatalf("expected string name, got %#v", attrs["name"])
	}
}
