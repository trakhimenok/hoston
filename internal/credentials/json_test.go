package credentials

import (
	"bytes"
	"crypto/sha256"
	jsonv1 "encoding/json"
	"reflect"
	"testing"
)

func TestCacheJSONLegacyCompatibility(t *testing.T) {
	for name, cache := range map[string]map[string]string{
		"nil": nil, "empty": {}, "ordered special": {"z": "<>&\u2028\u2029雪\xff", "a": "", "middle": "line\nquote\""},
	} {
		t.Run(name, func(t *testing.T) {
			want, wantErr := jsonv1.Marshal(cache)
			got, err := encodeCache(cache)
			if !reflect.DeepEqual(err, wantErr) || !bytes.Equal(got, want) || sha256.Sum256(got) != sha256.Sum256(want) {
				t.Fatalf("cache bytes/hash changed: got %q/%v, want %q/%v", got, err, want, wantErr)
			}
		})
	}
	for name, raw := range map[string]string{
		"null": `null`, "empty": "", "object": `{}`, "duplicates and case": `{"a":"first","a":null,"A":"case","a":"last"}`,
		"UTF8": "{\"x\":\"\xff\"}", "numeric": `{"x":1}`, "partial": `{"a":"one",`, "trailing": `{} {}`,
	} {
		t.Run(name, func(t *testing.T) {
			want := make(map[string]string)
			wantErr := jsonv1.Unmarshal([]byte(raw), &want)
			if wantErr != nil {
				want = nil
			}
			got, err := decodeCache(raw)
			if !reflect.DeepEqual(err, wantErr) || !reflect.DeepEqual(got, want) {
				t.Fatalf("cache decode changed: got %#v/%v, want %#v/%v", got, err, want, wantErr)
			}
		})
	}
}
