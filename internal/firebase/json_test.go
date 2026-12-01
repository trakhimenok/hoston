package firebase

import (
	jsonv1 "encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSiteExistsJSONLegacyCompatibility(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("offline CLI fixture uses /bin/sh")
	}
	dir := t.TempDir()
	command := filepath.Join(dir, "firebase")
	script := "#!/bin/sh\ncase \"$1\" in\n hosting:sites:get) exit 1 ;;\n hosting:sites:list) exec /bin/cat \"$HOSTON_JSON_FIXTURE\" ;;\n *) exit 99 ;;\nesac\n"
	if err := os.WriteFile(command, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	file := filepath.Join(dir, "response.json")
	t.Setenv("HOSTON_JSON_FIXTURE", file)
	for name, body := range map[string]string{
		"envelope": `{"result":{"sites":[{"name":"projects/offline/sites/site"}]}}`,
		"flat":     `{"sites":[{"name":"site"}]}`, "nonmatch": `{"result":{"sites":[{"name":"other"}]},"sites":[{"name":"site"}]}`,
		"empty envelope falls back": `{"result":{"sites":[]},"sites":[{"name":"site"}]}`,
		"case and duplicate":        `{"SITES":[{"NAME":"other","name":"site"}]}`, "null": `null`,
		"duplicate null": `{"sites":[{"name":"site"}],"sites":null}`,
		"UTF8":           "{\"sites\":[{\"name\":\"\xff\"}]}", "wrong type": `{"sites":1}`,
		"truncated": `{"sites":`, "trailing": `{"sites":[]} {}`, "malformed": "broken",
	} {
		t.Run(name, func(t *testing.T) {
			if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
			want, wantErr := legacySiteJSON([]byte(body))
			got, err := SiteExists("offline", "site")
			if got != want || !sameJSONError(err, wantErr) {
				t.Fatalf("CLI parse changed: got %v/%v, want %v/%v", got, err, want, wantErr)
			}
		})
	}
}

func sameJSONError(got, want error) bool {
	if got == nil || want == nil {
		return got == nil && want == nil
	}
	if got.Error() != want.Error() {
		return false
	}
	var gotType, wantType *jsonv1.UnmarshalTypeError
	if errors.As(got, &gotType) || errors.As(want, &wantType) {
		// The frozen oracle declares its own local siteEntry type. Compare its
		// observable shape rather than that separate Go type's pointer identity.
		if !errors.As(got, &gotType) || !errors.As(want, &wantType) {
			return false
		}
		return gotType.Offset == wantType.Offset && gotType.Type.String() == wantType.Type.String() && gotType.Value == wantType.Value && gotType.Field == wantType.Field && gotType.Struct == wantType.Struct
	}
	var gotSyntax, wantSyntax *jsonv1.SyntaxError
	if errors.As(got, &gotSyntax) || errors.As(want, &wantSyntax) {
		return errors.As(got, &gotSyntax) && errors.As(want, &wantSyntax) && gotSyntax.Offset == wantSyntax.Offset
	}
	return true
}

// Freeze the legacy envelope/flat fallback, including its non-empty-envelope
// precedence. The real SiteExists path runs only the fixture executable above.
func legacySiteJSON(data []byte) (bool, error) {
	type siteEntry struct {
		Name string `json:"name"`
	}
	match := func(name string) bool { return name == "site" || name == "projects/offline/sites/site" }
	var envelope struct {
		Result struct {
			Sites []siteEntry `json:"sites"`
		} `json:"result"`
	}
	if err := jsonv1.Unmarshal(data, &envelope); err == nil && len(envelope.Result.Sites) > 0 {
		for _, site := range envelope.Result.Sites {
			if match(site.Name) {
				return true, nil
			}
		}
		return false, nil
	}
	var flat struct {
		Sites []siteEntry `json:"sites"`
	}
	if err := jsonv1.Unmarshal(data, &flat); err != nil {
		return false, fmt.Errorf("failed to parse sites response: %w", err)
	}
	for _, site := range flat.Sites {
		if match(site.Name) {
			return true, nil
		}
	}
	return false, nil
}
