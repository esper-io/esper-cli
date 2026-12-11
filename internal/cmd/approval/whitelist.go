package approval

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/esper-io/esper-cli/internal/cmd/generated"
	"github.com/esper-io/esper-cli/internal/cmd/secureadb"
	esperruntime "github.com/esper-io/esper-cli/internal/runtime"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

type whitelistEntry struct {
	Command     string `json:"command"`
	Destructive bool   `json:"destructive"`
	Approved    bool   `json:"approved"`
}

func whitelistCatalog(approved map[string]bool) []whitelistEntry {
	commands := map[string]bool{secureadb.ConnectCommand: false, secureadb.ForceEnableCommand: false}
	for _, op := range generated.Operations() {
		if op.AliasOf == "" && op.IsWrite() {
			name := strings.Join(op.Command, " ")
			commands[name] = commands[name] || op.Destructive
		}
	}
	entries := make([]whitelistEntry, 0, len(commands))
	for name, destructive := range commands {
		entries = append(entries, whitelistEntry{Command: name, Destructive: destructive, Approved: approved[name]})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Command < entries[j].Command })
	return entries
}

func ManageWhitelist(command *cobra.Command, options *esperruntime.GlobalOptions) error {
	stateStore, err := esperruntime.NewStateStore()
	if err != nil {
		return esperruntime.NewError(esperruntime.CategoryAuth, err)
	}
	state, err := stateStore.Load()
	if err != nil {
		return esperruntime.NewError(esperruntime.CategoryAuth, err)
	}
	baseURL := ""
	if env := esperruntime.ResolveEnvironment(state.Config, options.Environment); env != "" {
		baseURL = (esperruntime.Credentials{Environment: env}).BaseURL()
	}
	store, err := esperruntime.NewApprovalStore()
	if err != nil {
		return esperruntime.NewError(esperruntime.CategoryAuth, err)
	}
	approved, err := store.Whitelist(baseURL)
	if err != nil {
		return esperruntime.NewError(esperruntime.CategoryAuth, err)
	}
	entries := whitelistCatalog(approved)
	out := command.OutOrStdout()
	if options.JSON {
		return json.NewEncoder(out).Encode(struct {
			Environment string           `json:"environment"`
			Commands    []whitelistEntry `json:"commands"`
		}{baseURL, entries})
	}
	if baseURL == "" {
		fmt.Fprintln(out, "Choose an environment with --environment to edit approvals.")
	} else {
		fmt.Fprintln(out, "Environment:", baseURL)
	}
	if err := printWhitelist(out, entries, ""); err != nil {
		return err
	}
	input, ok := command.InOrStdin().(*os.File)
	if baseURL == "" || !ok || !term.IsTerminal(int(input.Fd())) {
		return nil
	}
	return editWhitelist(input, out, entries, store, baseURL)
}

func printWhitelist(out io.Writer, entries []whitelistEntry, filter string) error {
	for _, entry := range entries {
		if !strings.Contains(entry.Command, filter) {
			continue
		}
		mark, detail := " ", ""
		if entry.Approved {
			mark = "x"
		}
		if entry.Destructive {
			detail = " (destructive)"
		}
		if _, err := fmt.Fprintf(out, "[%s] %s%s\n", mark, entry.Command, detail); err != nil {
			return err
		}
	}
	return nil
}

func editWhitelist(in io.Reader, out io.Writer, entries []whitelistEntry, store *esperruntime.ApprovalStore, baseURL string) error {
	fmt.Fprintf(out, "\nApprovals for %s cover every permitted target and payload for the selected command. They skip write and destructive prompts until removed.\n", baseURL)
	fmt.Fprintln(out, "Type 'allow <command>', 'remove <command>', 'find <text>', or 'done'. Separate multiple command names with commas.")
	scanner := bufio.NewScanner(in)
	byName := make(map[string]*whitelistEntry, len(entries))
	for i := range entries {
		byName[entries[i].Command] = &entries[i]
	}
	for {
		if _, err := fmt.Fprint(out, "whitelist> "); err != nil {
			return err
		}
		if !scanner.Scan() {
			return scanner.Err()
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "done" || line == "" {
			return nil
		}
		action, value, _ := strings.Cut(line, " ")
		value = strings.TrimSpace(value)
		if action == "find" {
			if err := printWhitelist(out, entries, value); err != nil {
				return err
			}
			continue
		}
		if action != "allow" && action != "remove" {
			fmt.Fprintln(out, "Choose allow, remove, find, or done.")
			continue
		}
		names := strings.Split(value, ",")
		valid := true
		for i, name := range names {
			names[i] = strings.TrimSpace(name)
			if byName[names[i]] == nil {
				fmt.Fprintf(out, "Unknown command %q. No changes saved.\n", names[i])
				valid = false
				break
			}
		}
		if !valid {
			continue
		}
		allow := action == "allow"
		if err := store.UpdateWhitelist(baseURL, names, allow); err != nil {
			return esperruntime.NewError(esperruntime.CategoryAuth, err)
		}
		for _, name := range names {
			byName[name].Approved = allow
		}
		fmt.Fprintln(out, "Saved:", line)
	}
}
