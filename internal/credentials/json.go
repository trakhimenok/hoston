package credentials

import (
	jsonv1 "encoding/json"
	"encoding/json/v2"
)

// Keep serialization independent of the keychain so its existing wire contract
// can be verified without reading or writing operating system credentials.
func decodeCache(raw string) (map[string]string, error) {
	m := make(map[string]string)
	if err := json.Unmarshal([]byte(raw), &m, jsonv1.DefaultOptionsV1()); err != nil {
		return nil, err
	}
	return m, nil
}

func encodeCache(cache map[string]string) ([]byte, error) {
	return json.Marshal(cache, jsonv1.DefaultOptionsV1())
}
