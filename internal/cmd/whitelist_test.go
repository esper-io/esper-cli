package cmd

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	esperruntime "github.com/esper-io/esper-cli/internal/runtime"
)

func TestWhitelistInspectionAndWriteAuthorization(t *testing.T) {
	t.Cleanup(esperruntime.SetApprovalOverrideForTesting(nil))
	t.Setenv(esperruntime.CredentialsFileEnvironment, filepath.Join(t.TempDir(), "creds.json"))
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Method != http.MethodDelete || !strings.HasPrefix(r.URL.Path, "/v2/blueprints/") {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	t.Setenv(esperruntime.EnvironmentVariable, server.URL)
	t.Setenv(esperruntime.APIKeyVariable, "")
	run := func(args ...string) (string, error) {
		root := NewRootCommand()
		var out bytes.Buffer
		root.SetIn(strings.NewReader("allow blueprint delete\n"))
		root.SetOut(&out)
		root.SetErr(&out)
		root.SetArgs(args)
		err := root.Execute()
		return out.String(), err
	}
	store, err := esperruntime.NewApprovalStore()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := run("--whitelist"); err != nil {
		t.Fatal(err)
	}
	if commands, err := store.Whitelist(server.URL); err != nil || len(commands) != 0 {
		t.Fatalf("piped editor saved approvals: %v %v", commands, err)
	}
	if err := store.UpdateWhitelist(server.URL, []string{"blueprint delete"}, true); err != nil {
		t.Fatal(err)
	}
	raw, err := run("--whitelist", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var listing struct {
		Environment string
		Commands    []struct {
			Command               string
			Approved, Destructive bool
		}
	}
	if err := json.Unmarshal([]byte(raw), &listing); err != nil || listing.Environment != server.URL {
		t.Fatalf("unexpected JSON environment %q, error %v", listing.Environment, err)
	}
	var names, approved []string
	for _, entry := range listing.Commands {
		names = append(names, entry.Command)
		if entry.Approved {
			approved = append(approved, entry.Command)
			if !entry.Destructive {
				t.Errorf("expected destructive marking for %s", entry.Command)
			}
		}
	}
	if !slices.Equal(approved, []string{"blueprint delete"}) || !slices.IsSorted(names) || slices.Contains(names, "blueprint list") || !slices.Contains(names, "secureadb connect --force-enable") {
		t.Fatalf("unexpected whitelist catalog, approved %v", approved)
	}
	t.Setenv(esperruntime.APIKeyVariable, "fixture-key")
	for _, args := range [][]string{
		{"blueprint", "delete", "one", "--environment", "other"},
		{"blueprint", "update", "one", "--body", `{"name":"other"}`},
	} {
		if _, err := run(args...); err == nil || !strings.Contains(err.Error(), "approval required") {
			t.Fatalf("%v should need approval, got %v", args, err)
		}
	}
	for _, id := range []string{"one", "two"} {
		if _, err := run("blueprint", "delete", id); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.UpdateWhitelist(server.URL, []string{"blueprint delete"}, false); err != nil {
		t.Fatal(err)
	}
	if _, err := run("blueprint", "delete", "two"); err == nil || !strings.Contains(err.Error(), "approval required") {
		t.Fatalf("revoked command error = %v", err)
	}
	if requests != 2 {
		t.Fatalf("sent %d HTTP requests, want 2", requests)
	}
}
