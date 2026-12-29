package cmd

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	esperruntime "github.com/esper-io/esper-cli/internal/runtime"
)

func TestDeviceTagUpdate(t *testing.T) {
	const payload = `{"add":["550e8400-e29b-41d4-a716-446655440001"],"remove":["550e8400-e29b-41d4-a716-446655440002"]}`
	const path = "/v2/devices/550e8400-e29b-41d4-a716-446655440000/tags/"
	const response = `{"content":{"tag_ids":["550e8400-e29b-41d4-a716-446655440001"]}}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil || r.Method != http.MethodPut || r.URL.RequestURI() != path || string(body) != payload {
			t.Errorf("unexpected request %s %s %s, error %v", r.Method, r.URL, body, err)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, response)
	}))
	defer server.Close()
	command := configuredCommandOperationCommand(t, server.URL)
	var out bytes.Buffer
	command.SetOut(&out)
	command.SetIn(strings.NewReader(payload))
	command.SetArgs([]string{"device-tag", "update", "550e8400-e29b-41d4-a716-446655440000", "--body", "-", "--json"})
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
	var got bytes.Buffer
	if err := json.Compact(&got, out.Bytes()); err != nil || got.String() != response {
		t.Fatalf("expected full response, got %s, error %v", out.String(), err)
	}
}

func TestTagAndCancellationWritesRequireApproval(t *testing.T) {
	t.Cleanup(esperruntime.SetApprovalOverrideForTesting(nil))
	t.Setenv(esperruntime.CredentialsFileEnvironment, filepath.Join(t.TempDir(), "creds.json"))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unapproved request %s %s", r.Method, r.URL)
	}))
	defer server.Close()
	for _, args := range [][]string{
		{"device-tag", "update", "device-1", "--body", `{"add":["550e8400-e29b-41d4-a716-446655440001"]}`, "--yes"},
		{"command-status", "bulk-cancel", "--body", `{"command_status_ids":["550e8400-e29b-41d4-a716-446655440001"]}`, "--yes"},
	} {
		command := configuredCommandOperationCommand(t, server.URL)
		command.SetArgs(args)
		if err := command.Execute(); err == nil || !strings.Contains(err.Error(), "approval required") {
			t.Fatalf("%v should require approval, got %v", args[:2], err)
		}
	}
}

func TestBulkCancelConfirmationCountsDistinctStatuses(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("declined cancellation sent %s", r.URL)
	}))
	defer server.Close()
	const body = `{"command_status_ids":["550e8400-e29b-41d4-a716-446655440001","550e8400-e29b-41d4-a716-446655440002","550E8400-E29B-41D4-A716-446655440001"]}`
	command := configuredCommandOperationCommand(t, server.URL)
	var prompt bytes.Buffer
	command.SetErr(&prompt)
	command.SetIn(strings.NewReader("no\n"))
	command.SetArgs([]string{"command-status", "bulk-cancel", "--body", body})
	if err := command.Execute(); err == nil || !strings.Contains(prompt.String(), "2 target(s)") {
		t.Fatalf("prompt = %q, error = %v", prompt.String(), err)
	}
}

func TestPublicListFilters(t *testing.T) {
	for _, test := range []struct {
		args []string
		uri  string
	}{
		{[]string{"device", "list", "--fields", "id,name", "--ungrouped-only", "true"}, "/v2/devices/?fields=id%2Cname&ungrouped_only=true"},
		{[]string{"command-request", "list", "--status", "Command Queued", "--created-by", "42"}, "/commands/v0/commands/?created_by=42&status=Command+Queued"},
		{[]string{"operation-list", "list", "--updated-at-lt", "2026-12-01T00:00:00Z"}, "/v0/operations/?updated_at_lt=2026-12-01T00%3A00%3A00Z"},
		{[]string{"geofence", "list", "--is-deleted", "true"}, "/geofence/v1/geofences?is_deleted=true"},
		{[]string{"device-app", "list", "--app-id", "app-1", "--app-version-id-not", "v1"}, "/v2/device-apps?app_id=app-1&app_version_id_not=v1"},
		{[]string{"device-app", "list", "--app-version-id", "v2"}, "/v2/device-apps?app_version_id=v2"},
		{[]string{"version", "list", "--tenant-app", "app-1", "--app-type", "TENANT_WINDOWS_EXE", "--is-active", "false"}, "/v2/tenant-apps/app-1/versions?app_type=TENANT_WINDOWS_EXE&is_active=false"},
	} {
		t.Run(test.args[0], func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.RequestURI() != test.uri {
					t.Errorf("got %s %s, want GET %s", r.Method, r.URL, test.uri)
				}
				w.Header().Set("Content-Type", "application/json")
				io.WriteString(w, "{}")
			}))
			defer server.Close()
			command := configuredCommandOperationCommand(t, server.URL)
			command.SetOut(io.Discard)
			command.SetArgs(test.args)
			if err := command.Execute(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestAppFilterRequirements(t *testing.T) {
	for _, args := range [][]string{
		{"device-app", "list"},
		{"device-app", "list", "--app-version-id-not", "v1"},
		{"device-app", "list", "--app-id", "app-1", "--app-version-id", "v2", "--app-version-id-not", "v1"},
		{"version", "list", "--tenant-app", "app-1", "--is-active", "true"},
	} {
		assertCommandOperationUsage(t, args)
	}
}
