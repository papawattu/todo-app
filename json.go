package main

import (
	"encoding/json"
	"io"
)

// jsonEncode marshals v as JSON and writes it to w.
func jsonEncode(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	return enc.Encode(v)
}
