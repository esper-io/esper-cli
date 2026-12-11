package runtime

import "fmt"

func (store *ApprovalStore) Whitelist(baseURL string) (map[string]bool, error) {
	var commands map[string]bool
	_, _, err := store.withLock(func(document *approvalDocument) (ApprovalRequest, bool, error) {
		commands = document.Whitelist[baseURL]
		return ApprovalRequest{}, false, nil
	})
	return commands, err
}

// UpdateWhitelist applies only the named edits so concurrent sessions keep each other's changes.
func (store *ApprovalStore) UpdateWhitelist(baseURL string, commands []string, allow bool) error {
	if baseURL == "" {
		return fmt.Errorf("an environment is required to edit the whitelist")
	}
	_, _, err := store.withLock(func(document *approvalDocument) (ApprovalRequest, bool, error) {
		if document.Whitelist == nil {
			document.Whitelist = make(map[string]map[string]bool)
		}
		entries := document.Whitelist[baseURL]
		if entries == nil {
			entries = make(map[string]bool)
		}
		for _, command := range commands {
			if allow {
				entries[command] = true
			} else {
				delete(entries, command)
			}
		}
		if len(entries) == 0 {
			delete(document.Whitelist, baseURL)
		} else {
			document.Whitelist[baseURL] = entries
		}
		return ApprovalRequest{}, true, nil
	})
	return err
}
