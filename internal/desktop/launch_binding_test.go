package desktop

import (
	"os"
	"regexp"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestFrontendLaunchBindingResolves(t *testing.T) {
	source, err := os.ReadFile("../../frontend/src/App.vue")
	if err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile(`(?:Call\.ByName\('([^']*LaunchDirectory)'|\b(LaunchDirectory)\()`).FindSubmatch(source)
	if match == nil {
		t.Fatal("launch binding not used")
	}
	if len(match[2]) > 0 {
		return
	}
	_ = application.New(application.Options{Name: "binding test"})
	bindings := application.NewBindings(nil, nil)
	if err := bindings.Add(application.NewService(&SessionService{})); err != nil {
		t.Fatal(err)
	}
	if bindings.Get(&application.CallOptions{MethodName: string(match[1])}) == nil {
		t.Fatalf("unknown bound method name %q", match[1])
	}
}

func TestFrontendSessionCallsResolve(t *testing.T) {
	_ = application.New(application.Options{Name: "binding test"})
	bindings := application.NewBindings(nil, nil)
	if err := bindings.Add(application.NewService(&SessionService{})); err != nil {
		t.Fatal(err)
	}

	const servicePrefix = "github.com/xswt442-cmd/DiggerTerm/internal/desktop.SessionService."
	assertMethodBound := func(method string) {
		t.Helper()
		if bindings.Get(&application.CallOptions{MethodName: servicePrefix + method}) == nil {
			t.Errorf("unknown bound method %q", servicePrefix+method)
		}
	}

	for _, path := range []string{"../../frontend/src/App.vue", "../../frontend/src/sshDirectoryBrowser.ts"} {
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, match := range regexp.MustCompile(`Call\.ByName\('([^']*SessionService\.[^']+)'`).FindAllSubmatch(source, -1) {
			if bindings.Get(&application.CallOptions{MethodName: string(match[1])}) == nil {
				t.Errorf("unknown bound method %q", match[1])
			}
		}
	}

	appSource, err := os.ReadFile("../../frontend/src/App.vue")
	if err != nil {
		t.Fatal(err)
	}
	for _, method := range []string{"LaunchDirectory", "TakeLaunchDirectories"} {
		callPattern := regexp.MustCompile(`(?:Call\.ByName\('[^']*SessionService\.` + method + `'|\b` + method + `\()`)
		if !callPattern.Match(appSource) {
			t.Errorf("App.vue does not call %s", method)
		}
		assertMethodBound(method)
	}

	sshBrowserSource, err := os.ReadFile("../../frontend/src/sshDirectoryBrowser.ts")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`(?:Call\.ByName\('[^']*SessionService\.BrowseSSHDirectories'|\bBrowseSSHDirectories\()`).Match(sshBrowserSource) {
		t.Error("sshDirectoryBrowser.ts does not call BrowseSSHDirectories")
	}
	assertMethodBound("BrowseSSHDirectories")

	bindingsSource, err := os.ReadFile("../../frontend/bindings/github.com/xswt442-cmd/DiggerTerm/internal/desktop/sessionservice.ts")
	if err != nil {
		t.Fatal(err)
	}
	exportedFns := regexp.MustCompile(`export function (\w+)\(`).FindAllSubmatch(bindingsSource, -1)
	if len(exportedFns) == 0 {
		t.Fatal("no exported functions found in generated sessionservice.ts")
	}
	for _, match := range exportedFns {
		assertMethodBound(string(match[1]))
	}
}
