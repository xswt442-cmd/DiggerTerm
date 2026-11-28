package desktop

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func TestKeybindingServiceReadAbsentAndSaveValidatedConfig(t *testing.T) {
	home := t.TempDir()
	service := &KeybindingService{homeDirectory: func() (string, error) { return home, nil }}
	content, err := service.ReadKeybindings()
	if err != nil || content != "" {
		t.Fatalf("ReadKeybindings() = %q, %v; want empty config without error", content, err)
	}
	path, err := service.KeybindingsPath()
	if err != nil || path != filepath.Join(home, "DiggerTerm", "keybindings.json") {
		t.Fatalf("KeybindingsPath() = %q, %v", path, err)
	}
	config := `{"version":1,"bindings":[{"action":"splitRight","scope":"workspace","keys":["Ctrl+Shift+F8"]},{"action":"toggleCopyMode","scope":"terminal","keys":[]}]}`
	if err := service.SaveKeybindings(config); err != nil {
		t.Fatalf("SaveKeybindings(): %v", err)
	}
	content, err = service.ReadKeybindings()
	if err != nil || content != config {
		t.Fatalf("ReadKeybindings() = %q, %v", content, err)
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		t.Fatalf("saved file is not regular: info=%v err=%v", info, err)
	}
	if err := service.SaveKeybindings(`{"version":1,"bindings":[]}`); err != nil {
		t.Fatalf("replace keybindings file atomically: %v", err)
	}
	content, err = service.ReadKeybindings()
	if err != nil || content != `{"version":1,"bindings":[]}` {
		t.Fatalf("read replacement = %q, %v", content, err)
	}
}

func TestNewKeybindingServiceUsesOSHomeDirectory(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	path, err := NewKeybindingService().KeybindingsPath()
	if err != nil {
		t.Fatal(err)
	}
	if expected := filepath.Join(home, "DiggerTerm", "keybindings.json"); path != expected {
		t.Fatalf("KeybindingsPath() = %q, want %q", path, expected)
	}
}

func TestKeybindingServiceRejectsInvalidAndUnsafeConfig(t *testing.T) {
	invalid := []struct {
		name    string
		content string
		want    string
	}{
		{"unsupported version", `{"version":2,"bindings":[]}`, "version must be 1"},
		{"missing bindings", `{"version":1}`, "bindings must be an array"},
		{"null bindings", `{"version":1,"bindings":null}`, "bindings must be an array"},
		{"unknown action", `{"version":1,"bindings":[{"action":"run","scope":"workspace","keys":["Ctrl+Shift+R"]}]}`, "unknown action"},
		{"wrong scope", `{"version":1,"bindings":[{"action":"splitRight","scope":"terminal","keys":["Ctrl+Shift+F8"]}]}`, "must use scope workspace"},
		{"shell control", `{"version":1,"bindings":[{"action":"splitRight","scope":"workspace","keys":["Ctrl+C"]}]}`, "reserved"},
		{"reserved operating system key", `{"version":1,"bindings":[{"action":"closePane","scope":"workspace","keys":["Alt+F4"]}]}`, "reserved by the operating system"},
		{"ambiguous AltGr key", `{"version":1,"bindings":[{"action":"splitRight","scope":"workspace","keys":["Ctrl+Alt+Right"]}]}`, "AltGr"},
		{"duplicate action", `{"version":1,"bindings":[{"action":"splitRight","scope":"workspace","keys":[]},{"action":"splitRight","scope":"workspace","keys":[]}]}`, "duplicate action"},
		{"duplicate shortcut", `{"version":1,"bindings":[{"action":"splitRight","scope":"workspace","keys":["Ctrl+Shift+F8"]},{"action":"splitDown","scope":"workspace","keys":["Shift+Control+F8"]}]}`, "bound more than once"},
		{"default conflict", `{"version":1,"bindings":[{"action":"splitRight","scope":"workspace","keys":["Ctrl+Shift+C"]}]}`, "conflicts"},
		{"unknown field", `{"version":1,"bindings":[],"command":"echo unsafe"}`, "unknown field"},
		{"unknown binding field", `{"version":1,"bindings":[{"action":"splitRight","scope":"workspace","keys":[],"command":"echo unsafe"}]}`, "unknown field"},
	}
	for _, testCase := range invalid {
		t.Run(testCase.name, func(t *testing.T) {
			if err := validateKeybindings([]byte(testCase.content)); err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("validateKeybindings() error = %v, want substring %q", err, testCase.want)
			}
		})
	}
	service := &KeybindingService{homeDirectory: func() (string, error) { return t.TempDir(), nil }}
	if err := service.SaveKeybindings(`{"version":1,"bindings":[{"action":"closePane","scope":"workspace","keys":["Alt+F4"]}]}`); err == nil {
		t.Fatal("SaveKeybindings accepted unsafe config")
	}
}

func TestValidateKeybindingsAllowsSimultaneousSwap(t *testing.T) {
	config := `{"version":1,"bindings":[{"action":"splitRight","scope":"workspace","keys":["Ctrl+Shift+ArrowDown"]},{"action":"splitDown","scope":"workspace","keys":["Ctrl+Shift+ArrowRight"]},{"action":"openSettings","scope":"workspace","keys":["Ctrl+Shift+,"]}]}`
	if err := validateKeybindings([]byte(config)); err != nil {
		t.Fatal(err)
	}
}

func TestValidateKeybindingsKeepsLegacyShortcutWhenNewDefaultConflicts(t *testing.T) {
	for _, key := range []string{"F", "X", "G", "P"} {
		config := `{"version":1,"bindings":[{"action":"splitRight","scope":"workspace","keys":["Ctrl+Shift+` + key + `"]}]}`
		if err := validateKeybindings([]byte(config)); err != nil {
			t.Fatalf("legacy shortcut Ctrl+Shift+%s was rejected after adding a new default: %v", key, err)
		}
	}
}

func TestKeybindingsMatchFrontendDefinitions(t *testing.T) {
	raw, err := os.ReadFile("../../frontend/src/keybindings.ts")
	if err != nil {
		t.Fatal(err)
	}
	source := strings.ReplaceAll(string(raw), "\r\n", "\n")
	blockMatch := regexp.MustCompile(`(?s)const actionList: ActionDefinition\[\] = \[(.*?)\n\]`).FindStringSubmatch(source)
	if blockMatch == nil {
		t.Fatal("failed to locate actionList in frontend/src/keybindings.ts")
	}

	entryRe := regexp.MustCompile(`id:\s*'([^']+)'[^}]*?scope:\s*'([^']+)'[^}]*?defaultKeys:\s*\{\s*other:\s*\[([^\]]*)\],\s*mac:\s*\[([^\]]*)\]\s*\}`)
	stringRe := regexp.MustCompile(`'([^']*)'`)
	parseStringList := func(rawList string) []string {
		matches := stringRe.FindAllStringSubmatch(rawList, -1)
		out := make([]string, 0, len(matches))
		for _, m := range matches {
			out = append(out, m[1])
		}
		return out
	}

	entries := entryRe.FindAllStringSubmatch(blockMatch[1], -1)
	if len(entries) == 0 {
		t.Fatal("no entries parsed from frontend actionList")
	}
	goActions := actionListForGo()
	if len(entries) != len(goActions) || len(entries) != len(keybindingScopes) {
		t.Fatalf("action count mismatch: frontend=%d goActions=%d keybindingScopes=%d", len(entries), len(goActions), len(keybindingScopes))
	}

	records := make([]keybindingRecord, 0, len(entries))
	for i, entry := range entries {
		id := entry[1]
		scope := entry[2]
		other := parseStringList(entry[3])
		mac := parseStringList(entry[4])

		if goActions[i].id != id {
			t.Fatalf("action order/id mismatch at index %d: frontend=%q go=%q", i, id, goActions[i].id)
		}
		if gotScope, ok := keybindingScopes[id]; !ok || gotScope != scope {
			t.Fatalf("scope mismatch for %q: frontend=%q go=%q (present=%v)", id, scope, gotScope, ok)
		}
		if !reflect.DeepEqual(other, goActions[i].other) {
			t.Fatalf("other default keys mismatch for %q: frontend=%v go=%v", id, other, goActions[i].other)
		}
		if !reflect.DeepEqual(mac, goActions[i].mac) {
			t.Fatalf("mac default keys mismatch for %q: frontend=%v go=%v", id, mac, goActions[i].mac)
		}
		records = append(records, keybindingRecord{
			Action: id,
			Scope:  scope,
			Keys:   other,
		})
	}

	payload, err := json.Marshal(map[string]any{
		"version":  1,
		"bindings": records,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := validateKeybindings(payload); err != nil {
		t.Fatalf("validateKeybindings(default other keys) = %v, want nil", err)
	}
}

func TestKeybindingServiceRejectsRelativeHome(t *testing.T) {
	service := &KeybindingService{homeDirectory: func() (string, error) { return "relative-home", nil }}
	if _, err := service.KeybindingsPath(); err == nil {
		t.Fatal("accepted relative config path")
	}
	if _, err := service.ReadKeybindings(); err == nil {
		t.Fatal("read configuration relative to program directory")
	}
	if err := service.SaveKeybindings(`{"version":1,"bindings":[]}`); err == nil {
		t.Fatal("wrote configuration relative to program directory")
	}
}

func TestKeybindingServiceRejectsSymlinkedConfigDirectory(t *testing.T) {
	if os.Getenv("GOOS") == "windows" {
		t.Skip("directory symlink creation may require elevated Windows privileges")
	}
	home := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(home, "DiggerTerm")); err != nil {
		t.Skipf("create symlink: %v", err)
	}
	service := &KeybindingService{homeDirectory: func() (string, error) { return home, nil }}
	if err := service.SaveKeybindings(`{"version":1,"bindings":[]}`); err == nil {
		t.Fatal("SaveKeybindings followed a symlinked user directory")
	}
	if _, err := os.Stat(filepath.Join(outside, "keybindings.json")); !os.IsNotExist(err) {
		t.Fatalf("wrote outside the expected directory: %v", err)
	}
}

func TestValidateKeybindingsRejectsOversizedDocument(t *testing.T) {
	if err := validateKeybindings([]byte(`{"version":1,"bindings":[]}` + strings.Repeat(" ", maxKeybindingsFileSize))); err == nil {
		t.Fatal("SaveKeybindings accepted oversized config")
	}
}
