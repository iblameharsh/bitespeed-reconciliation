package main

import (
	"net/http"
)

func handlerresponse(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("working"))
}
