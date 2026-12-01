package github

import (
	jsonv1 "encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func TestPagesInfoJSONLegacyCompatibility(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("offline CLI fixture uses /bin/sh")
	}
	dir := t.TempDir()
	script := "#!/bin/sh\n[ \"$1\" = api ] && [ \"$2\" = repos/offline/repo/pages ] || exit 99\nexec /bin/cat \"$HOSTON_JSON_FIXTURE\"\n"
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	file := filepath.Join(dir, "response.json")
	t.Setenv("HOSTON_JSON_FIXTURE", file)
	for name, body := range map[string]string{
		"normal":              `{"html_url":"https://offline.invalid/<>&","status":"built","cname":"site.invalid"}`,
		"case duplicate null": `{"STATUS":"building","status":"built","status":null,"CNAME":"site.invalid"}`,
		"null":                `null`, "unknown": `{"unknown":true}`, "UTF8": "{\"cname\":\"\xff\"}",
		"number": `{"status":1}`, "partial": `{"status":"built",`, "trailing": `{} {}`, "malformed": "broken",
	} {
		t.Run(name, func(t *testing.T) {
			if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
			want := new(PagesInfo)
			wantErr := jsonv1.Unmarshal([]byte(body), want)
			if wantErr != nil {
				want = nil
				wantErr = fmt.Errorf("failed to parse Pages info: %w", wantErr)
			}
			got, err := GetPagesInfo("offline/repo")
			if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(err, wantErr) {
				t.Fatalf("CLI parse changed: got %#v/%v, want %#v/%v", got, err, want, wantErr)
			}
		})
	}
}
