package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/puppe1990/cais/pkg/cais/httpx"
)

func parseForm(r *http.Request) error {
	return httpx.ParseFormOrJSON(r)
}

func formInt64(r *http.Request, key string) int64 {
	n, _ := strconv.ParseInt(strings.TrimSpace(r.FormValue(key)), 10, 64)
	return n
}

func formInt(r *http.Request, key string) int {
	return int(formInt64(r, key))
}
