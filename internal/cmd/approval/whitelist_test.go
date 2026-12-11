package approval

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	esperruntime "github.com/esper-io/esper-cli/internal/runtime"
)

func TestWhitelistEditorUpdatesOnlySelectedCommands(t *testing.T) {
	store := &esperruntime.ApprovalStore{Path: filepath.Join(t.TempDir(), "approvals.json")}
	const env = "https://example.test"
	entries := whitelistCatalog(nil)
	var out bytes.Buffer
	input := "allow blueprint delete, unknown\nallow blueprint update, blueprint create\nremove blueprint create\nfind blueprint\ndone\n"
	if err := editWhitelist(strings.NewReader(input), &out, entries, store, env); err != nil {
		t.Fatal(err)
	}
	approved, err := store.Whitelist(env)
	if err != nil || len(approved) != 1 || !approved["blueprint update"] {
		t.Fatalf("saved whitelist = %v, %v", approved, err)
	}
	for _, want := range []string{"Unknown command", "[x] blueprint update", "[ ] blueprint delete (destructive)"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in editor output", want)
		}
	}
}
