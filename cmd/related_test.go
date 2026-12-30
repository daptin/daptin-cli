package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/daptin/daptin-cli/client"
	"github.com/daptin/daptin-cli/config"
)

func TestRelatedOutput(t *testing.T) {
	for _, tt := range []struct {
		name  string
		data  string
		rows  []map[string]string
		quiet string
	}{
		{"to one", `{"id":"p1","attributes":{"name":"Project","reference_id":"ref1"}}`,
			[]map[string]string{{"name": "Project", "reference_id": "ref1"}}, "ref1\n"},
		{"identifier only", `{"type":"project","id":"p1"}`,
			[]map[string]string{{"reference_id": "p1"}}, "p1\n"},
		{"null", `null`, []map[string]string{}, ""},
		{"to many", `[{"attributes":{"reference_id":"a","relation_reference_id":"link"}},{"attributes":{"reference_id":"b"}}]`,
			[]map[string]string{{"reference_id": "a", "relation_reference_id": "link"}, {"reference_id": "b"}}, "a\nb\n"},
		{"empty array", `[]`, []map[string]string{}, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/vnd.api+json")
				_, _ = fmt.Fprintf(w, `{"data":%s}`, tt.data)
			}))
			defer server.Close()

			run := func(flags ...string) string {
				t.Helper()
				args := append([]string{"daptin", "--endpoint", server.URL}, flags...)
				args = append(args, "related", "ticket", "t1", "project_id")
				var err error
				out := captureCRUDStdout(t, func() {
					err = NewApp(&config.Config{}, "test").Run(args)
				})
				if err != nil {
					t.Fatal(err)
				}
				return out
			}
			var rows []map[string]string
			if err := json.Unmarshal([]byte(run("--output", "json")), &rows); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(rows, tt.rows) {
				t.Errorf("got JSON rows %#v, want %#v", rows, tt.rows)
			}
			if got := run("--quiet"); got != tt.quiet {
				t.Errorf("got quiet output %q, want %q", got, tt.quiet)
			}
		})
	}
}

func TestFindAllRelatedStopsAfterOneObject(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page[number]") != "1" {
			t.Error("requested a second page for a to-one relationship")
		}
		_, _ = w.Write([]byte(`{"data":{"id":"p1","attributes":{"name":"Project"}}}`))
	}))
	defer server.Close()

	appCtx := &AppContext{Client: client.New(server.URL, "", false)}
	rows, err := findAllRelated(appCtx, "ticket", "t1", "project_id", 1, 1)
	if err != nil || len(rows) != 1 || rows[0]["id"] != "p1" {
		t.Fatalf("unexpected result: rows=%v err=%v", rows, err)
	}
}

func TestFindAllRelatedCollectsBoundedPages(t *testing.T) {
	server := relatedPaginationServer(t, 5)
	defer server.Close()
	appCtx := &AppContext{Client: client.New(server.URL, "", false)}

	rows, err := findAllRelated(appCtx, "world", "world-ref", "usergroup_id", 2, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rows) != 5 {
		t.Fatalf("expected 5 rows, got %d", len(rows))
	}
}

func TestFindAllRelatedFailsBeforeRenderingWhenLimitExceeded(t *testing.T) {
	server := relatedPaginationServer(t, 5)
	defer server.Close()
	appCtx := &AppContext{Client: client.New(server.URL, "", false)}

	rows, err := findAllRelated(appCtx, "world", "world-ref", "usergroup_id", 2, 2)
	if err == nil || !strings.Contains(err.Error(), "exceed --max-pages=2") {
		t.Fatalf("expected truncation error, got rows=%d err=%v", len(rows), err)
	}
	if rows != nil {
		t.Fatalf("expected no printable rows on truncation, got %d", len(rows))
	}
}

func relatedPaginationServer(t *testing.T, total int) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pageSize, err := strconv.Atoi(r.URL.Query().Get("page[size]"))
		if err != nil || pageSize <= 0 {
			t.Fatalf("invalid page size: %q", r.URL.Query().Get("page[size]"))
		}
		pageNumber, err := strconv.Atoi(r.URL.Query().Get("page[number]"))
		if err != nil || pageNumber <= 0 {
			t.Fatalf("invalid page number: %q", r.URL.Query().Get("page[number]"))
		}
		start := (pageNumber - 1) * pageSize
		end := start + pageSize
		if end > total {
			end = total
		}
		if start > total {
			start = total
		}
		parts := make([]string, 0, end-start)
		for i := start; i < end; i++ {
			parts = append(parts, fmt.Sprintf(`{"id":"relation-%d","attributes":{"reference_id":"relation-%d","permission":7}}`, i, i))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"data":[%s]}`, strings.Join(parts, ","))
	}))
}
