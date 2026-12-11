package http

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"unicode/utf8"
)

func readJSON(w http.ResponseWriter, r *http.Request, input any, allowEmpty bool) bool {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
	var sizeErr *http.MaxBytesError
	if errors.As(err, &sizeErr) {
		writeAPIError(w, http.StatusRequestEntityTooLarge, "payload_too_large")
		return false
	}
	body = bytes.TrimSpace(body)
	if err == nil && allowEmpty && len(body) == 0 {
		return true
	}
	if err != nil || len(body) == 0 || body[0] != '{' || !utf8.Valid(body) {
		writeAPIError(w, http.StatusBadRequest, "invalid_request")
		return false
	}

	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(input); err != nil || decoder.Decode(new(json.RawMessage)) != io.EOF {
		writeAPIError(w, http.StatusBadRequest, "invalid_request")
		return false
	}
	return true
}
