package httpapi

import (
	"encoding/json"
	"net/http"
)

func decode(w http.ResponseWriter, r *http.Request, target any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(target) != nil {
		fail(w, http.StatusBadRequest, "Os dados enviados estão incompletos ou inválidos.")
		return false
	}
	return true
}
func write(w http.ResponseWriter, status int, value any) {
	w.WriteHeader(status)
	if isEnglishContract(w) {
		value = canonicalValue(value)
	}
	_ = json.NewEncoder(w).Encode(value)
}
func fail(w http.ResponseWriter, status int, message string) {
	write(w, status, map[string]any{"erro": message, "codigo": status})
}
