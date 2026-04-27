package main

import (
	"encoding/json"
	"net/http"

	"github.com/ericychoi/scribe"
)

var logger = scribe.NewDefaultPrinter("example")

type Request struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	IP     string `json:"ip"`
}

type HTTPError struct {
	Code   int    `json:"code"`
	Reason string `json:"reason"`
}

func (e HTTPError) Error() string {
	return e.Reason
}

func handler(w http.ResponseWriter, r *http.Request) {
	logger.Print(Request{
		Method: r.Method,
		Path:   r.URL.Path,
		IP:     r.RemoteAddr,
	})

	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		logger.Print(HTTPError{Code: 400, Reason: "invalid json"})
		http.Error(w, "invalid json", 400)
		return
	}

	w.WriteHeader(200)
	w.Write([]byte("ok\n"))
}

func main() {
	http.HandleFunc("/", handler)
	logger.Debugf("server listening on :8080")
	http.ListenAndServe(":8080", nil)
}
