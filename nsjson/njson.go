package nsjson

import (
	"encoding/json"

	"github.com/jdotrjs/nonstdlib/must"
)

func MustRender(v any) string {
	return string(must.Must(json.Marshal(v)))
}

func MustPrettyRender(v any) string {
	return string(must.Must(json.MarshalIndent(v, "", "  ")))
}

func UnmarshalMap[K comparable, V any](m map[K]V, dest any) error {
	bs, err := json.Marshal(m)
	if err != nil {
		return err
	}

	return json.Unmarshal(bs, dest)
}
