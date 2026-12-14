package dino_test

import (
	api "dino/api"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
	"time"
)

func TestClientCachesDinosaurAndSitePages(t *testing.T) {
	requests := 0
	pageThreeRequests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		switch r.URL.Path {
		case "/api/v1/dinosaurs/":
			if r.URL.Query().Get("page") == "3" {
				pageThreeRequests++
				if pageThreeRequests == 1 {
					http.Error(w, "temporary API failure", http.StatusBadGateway)
					return
				}
			}
			_, _ = w.Write([]byte(`{"count":21,"results":[{"name":"rex"}]}`))
		case "/api/v1/sites/":
			_, _ = w.Write([]byte(`{"count":1,"results":[{"formation_name":"hell creek"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	useAPIClient(t, server.URL+"/api/v1", time.Minute)
	pageOne := url.Values{"page": []string{"1"}}
	dinosaurs, err := api.ClientInstance.GetDinosaurPage(pageOne)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := api.ClientInstance.GetDinosaurPage(pageOne); err != nil {
		t.Fatal(err)
	}
	sites, err := api.ClientInstance.GetSitePage(pageOne)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := api.ClientInstance.GetSitePage(pageOne); err != nil {
		t.Fatal(err)
	}
	if _, err := api.ClientInstance.GetDinosaurPage(url.Values{"page": []string{"2"}}); err != nil {
		t.Fatal(err)
	}

	if requests != 3 {
		t.Fatalf("got %d API requests, want 3", requests)
	}
	if len(dinosaurs.Results) != 1 || dinosaurs.Results[0].Nom != "rex" {
		t.Fatalf("unexpected dinosaur response: %#v", dinosaurs)
	}
	if len(sites.Results) != 1 || sites.Results[0].Nom != "hell creek" {
		t.Fatalf("unexpected site response: %#v", sites)
	}
	if _, err := api.ClientInstance.GetDinosaurPage(url.Values{"page": []string{"3"}}); err == nil {
		t.Fatal("expected the first page 3 request to fail")
	}
	if _, err := api.ClientInstance.GetDinosaurPage(url.Values{"page": []string{"3"}}); err != nil {
		t.Fatalf("page 3 retry failed: %v", err)
	}
	if requests != 5 {
		t.Fatalf("got %d API requests after uncached failure, want 5", requests)
	}

	api.ClientInstance.TTL = time.Millisecond
	time.Sleep(2 * time.Millisecond)
	if _, err := api.ClientInstance.GetSitePage(pageOne); err != nil {
		t.Fatal(err)
	}
	if requests != 6 {
		t.Fatalf("got %d API requests after cache expiry, want 6", requests)
	}
}

func TestGetDinosaurPageAppliesLimitAcrossFixedAPIPages(t *testing.T) {
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		requests = append(requests, fmt.Sprintf("%d:%s", page, r.URL.Query().Get("limit")))
		results := make([]api.Dinosaur, 20)
		for i := range results {
			index := (page-1)*20 + i
			results[i] = api.Dinosaur{
				Nom:  fmt.Sprintf("Dino %02d", index),
				Slug: fmt.Sprintf("dino-%02d", index),
			}
		}
		_ = json.NewEncoder(w).Encode(api.PaginatedResponse[api.Dinosaur]{
			Count:   100,
			Results: results,
		})
	}))
	defer server.Close()

	useAPIClient(t, server.URL, 0)

	page, err := api.ClientInstance.GetDinosaurPage(url.Values{
		"page":  {"1"},
		"limit": {"40"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Results) != 40 {
		t.Fatalf("40-result page has %d results, want 40", len(page.Results))
	}
	if page.Results[0].Slug != "dino-00" || page.Results[39].Slug != "dino-39" {
		t.Fatalf("unexpected 40-result page boundaries: first=%q last=%q", page.Results[0].Slug, page.Results[39].Slug)
	}

	page, err = api.ClientInstance.GetDinosaurPage(url.Values{
		"page":  {"2"},
		"limit": {"10"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Results) != 10 {
		t.Fatalf("page 2 at limit 10 has %d results, want 10", len(page.Results))
	}
	if page.Results[0].Slug != "dino-10" || page.Results[9].Slug != "dino-19" {
		t.Fatalf("unexpected page 2 at limit 10 boundaries: first=%q last=%q", page.Results[0].Slug, page.Results[9].Slug)
	}

	wantRequests := []string{"1:20", "2:20", "1:20"}
	if fmt.Sprint(requests) != fmt.Sprint(wantRequests) {
		t.Errorf("API page requests = %v, want %v", requests, wantRequests)
	}
}

func TestGetSitePageAppliesLimitAcrossFixedAPIPages(t *testing.T) {
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		requests = append(requests, fmt.Sprintf("%d:%s", page, r.URL.Query().Get("limit")))
		results := make([]api.Site, 20)
		for i := range results {
			index := (page-1)*20 + i
			results[i] = api.Site{
				Nom:  fmt.Sprintf("Site %02d", index),
				Slug: fmt.Sprintf("site-%02d", index),
			}
		}
		_ = json.NewEncoder(w).Encode(api.PaginatedResponse[api.Site]{
			Count:   100,
			Results: results,
		})
	}))
	defer server.Close()

	useAPIClient(t, server.URL, 0)

	page, err := api.ClientInstance.GetSitePage(url.Values{
		"page":  {"1"},
		"limit": {"40"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Results) != 40 {
		t.Fatalf("40-result page has %d results, want 40", len(page.Results))
	}
	if page.Results[0].Slug != "site-00" || page.Results[39].Slug != "site-39" {
		t.Fatalf("unexpected 40-result page boundaries: first=%q last=%q", page.Results[0].Slug, page.Results[39].Slug)
	}

	page, err = api.ClientInstance.GetSitePage(url.Values{
		"page":  {"2"},
		"limit": {"10"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Results) != 10 {
		t.Fatalf("page 2 at limit 10 has %d results, want 10", len(page.Results))
	}
	if page.Results[0].Slug != "site-10" || page.Results[9].Slug != "site-19" {
		t.Fatalf("unexpected page 2 at limit 10 boundaries: first=%q last=%q", page.Results[0].Slug, page.Results[9].Slug)
	}

	wantRequests := []string{"1:20", "2:20", "1:20"}
	if fmt.Sprint(requests) != fmt.Sprint(wantRequests) {
		t.Errorf("API page requests = %v, want %v", requests, wantRequests)
	}
}

func TestPageCount(t *testing.T) {
	tests := []struct {
		count int
		limit int
		want  int
	}{
		{count: 0, limit: 20, want: 0},
		{count: 20, limit: 20, want: 1},
		{count: 21, limit: 20, want: 2},
		{count: 41, limit: 40, want: 2},
		{count: 10, limit: 0, want: 0},
	}

	for _, test := range tests {
		if got := api.PageCount(test.count, test.limit); got != test.want {
			t.Errorf("PageCount(%d, %d) = %d, want %d", test.count, test.limit, got, test.want)
		}
	}
}
