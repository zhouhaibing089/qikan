package api

import (
	"net/http"
	"os"
	"time"
)

type API struct {
	host   string
	client *http.Client
}

func New() *API {
	return &API{
		host: os.Getenv("QIKAN_HOST"),
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}
