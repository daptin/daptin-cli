package client

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	daptinClient "github.com/daptin/daptin-go-client"
)

func TestRelationshipJoinTableName(t *testing.T) {
	got := RelationshipJoinTableName("world", "usergroup_id")
	want := "world_world_id_has_usergroup_usergroup_id"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}

	got = RelationshipJoinTableName("oauth_connect", "usergroup_id")
	want = "oauth_connect_oauth_connect_id_has_usergroup_usergroup_id"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestFindRelatedForwardsPagination(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page[size]") != "100" || r.URL.Query().Get("page[number]") != "11" {
			t.Fatalf("unexpected pagination query: %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	defer server.Close()

	rows, err := New(server.URL, "", false).FindRelated("world", "world-ref", "usergroup_id", daptinClient.DaptinQueryParameters{
		"page[size]": 100, "page[number]": 11,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rows) != 0 {
		t.Fatalf("expected empty page, got %d rows", len(rows))
	}
}

func TestFindRelatedPagePreservesMetadata(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"id":"p1","attributes":{"name":"Project"},"meta":{"role":"owner"}},"meta":{"source":"ticket"}}`))
	}))
	defer server.Close()

	page, err := New(server.URL, "", false).FindRelatedPage("ticket", "t1", "project_id", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Rows) != 1 || page.Rows[0]["id"] != "p1" || page.Meta["source"] != "ticket" {
		t.Fatalf("unexpected page: %#v", page)
	}
	if meta, _ := page.Rows[0]["meta"].(map[string]interface{}); meta["role"] != "owner" {
		t.Fatalf("missing resource metadata: %#v", page.Rows[0])
	}
}

func TestFindRelatedRejectsMalformedData(t *testing.T) {
	for _, body := range []string{`{}`, `{"data":false}`, `{"data":"unexpected"}`} {
		t.Run(body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(body))
			}))
			defer server.Close()

			_, err := New(server.URL, "", false).FindRelated("world", "world-ref", "usergroup_id", nil)
			if err == nil || !strings.Contains(err.Error(), "malformed related response") {
				t.Fatalf("expected malformed response error, got %v", err)
			}
		})
	}
}

func TestScopedRelationWritePreservesServerErrors(t *testing.T) {
	for _, status := range []int{http.StatusForbidden, http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			requests := make(chan struct{}, 4)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests <- struct{}{}
				if r.Method != http.MethodPatch || r.URL.EscapedPath() != "/api/note%2Ftype/note%2Fref/relationships/usergroup_id" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.EscapedPath())
				}
				w.WriteHeader(status)
			}))
			defer server.Close()

			c := New(server.URL, "test-token", false)
			c.ScopedRelationships = true
			_, err := c.UpdateRelationAttributes("note/type", "note/ref", "usergroup_id", "team", map[string]interface{}{"permission": 49152})
			if err == nil || len(requests) != 1 {
				t.Fatalf("expected a single failed request, got %v and %d requests", err, len(requests))
			}
		})
	}
}
