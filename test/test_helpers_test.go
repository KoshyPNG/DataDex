package dino_test

import (
	api "dino/api"
	"os"
	"testing"
	"time"
)

func useAPIClient(t *testing.T, baseURL string, ttl time.Duration) {
	t.Helper()
	previous := api.ClientInstance
	api.ClientInstance = &api.Client{
		BaseURL:    baseURL,
		TTL:        ttl,
		NbDinosAff: 20,
		NbSitesAff: 20,
	}
	t.Cleanup(func() {
		api.ClientInstance = previous
	})
}

func useTempWorkingDirectory(t *testing.T) {
	t.Helper()
	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(previous); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})
}
