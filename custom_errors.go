package main

import (
	"encoding/json"
	"net/http"
)

type outJSON struct {
	Err    string `json:"error"`
	Status int    `json:"status"`
}

func writeJSONError(rw http.ResponseWriter, msg string, status int) {
	_ = json.NewEncoder(rw).Encode(outJSON{Err: msg, Status: status})
}

func forgivenJSONPage(rw http.ResponseWriter, _ *http.Request) {
	writeJSONError(rw, "The page you have requested is forbidden", http.StatusForbidden)
}

func notFoundJSONPage(rw http.ResponseWriter, _ *http.Request) {
	writeJSONError(rw, "This entrypoint not exist", http.StatusNotFound)
}

func badRequestJSONPage(rw http.ResponseWriter, _ *http.Request) {
	writeJSONError(rw, "bad syntax or bad request", http.StatusBadRequest)
}

func notValidJSONPage(rw http.ResponseWriter, _ *http.Request) {
	writeJSONError(rw, "This element is not validable", 233)
}
