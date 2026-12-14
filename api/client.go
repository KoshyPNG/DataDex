package dino

import (
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const dinosaurAPIPageSize = 20
const siteAPIPageSize = 20

type Client struct {
	BaseURL string
	TTL     time.Duration

	NbDinosAff int // valeur par défaut, fixée au démarrage
	NbSitesAff int

	mu sync.Mutex

	dinoLe        time.Time
	page_dino_sav PaginatedResponse[Dinosaur]
	filtre_dinos  string

	siteLe        time.Time
	page_site_sav PaginatedResponse[Site]
	filtre_sites  string
}

// ClientInstance partage la configuration et le cache de l'API.
var ClientInstance = &Client{
	BaseURL:    Getenv("API_URL", "https://dinofyi.com/api/v1"),
	TTL:        time.Minute,
	NbDinosAff: 20,
	NbSitesAff: 20,
}

// PageCount calcule le nombre de pages nécessaires pour un total donné.
func PageCount(count, limit int) int {
	if count <= 0 || limit <= 0 {
		return 0
	}
	return 1 + (count-1)/limit
}

func (c *Client) endpoint(resource string, params url.Values) string {
	endpoint := strings.TrimRight(c.BaseURL, "/") + "/" + resource + "/"
	if query := params.Encode(); query != "" {
		endpoint += "?" + query
	}
	return endpoint
}

// GetDinosaurPage récupère une page et ne met en cache que les réponses réussies.
func (c *Client) GetDinosaurPage(params url.Values) (PaginatedResponse[Dinosaur], error) {
	endpoint := c.endpoint("dinosaurs", params)

	c.mu.Lock()
	if c.TTL > 0 && c.filtre_dinos == endpoint && time.Since(c.dinoLe) < c.TTL {
		response := c.page_dino_sav
		response.Results = slices.Clone(response.Results)
		c.mu.Unlock()
		return response, nil
	}
	c.mu.Unlock()

	response, err := c.fetchDinosaurPage(params, endpoint)
	if err != nil {
		return response, err
	}
	if c.TTL > 0 {
		cached := response
		cached.Results = slices.Clone(response.Results)
		c.mu.Lock()
		c.page_dino_sav = cached
		c.filtre_dinos = endpoint
		c.dinoLe = time.Now()
		c.mu.Unlock()
	}
	return response, nil
}

func (c *Client) fetchDinosaurPage(params url.Values, endpoint string) (PaginatedResponse[Dinosaur], error) {
	limit, err := strconv.Atoi(params.Get("limit"))
	if err != nil || (limit != 10 && limit != 20 && limit != 40) {
		var response PaginatedResponse[Dinosaur]
		err := GetJSON(endpoint, &response)
		return response, err
	}

	page := 1
	if value := params.Get("page"); value != "" {
		page, err = strconv.Atoi(value)
		if err != nil || page < 1 {
			var response PaginatedResponse[Dinosaur]
			err := GetJSON(endpoint, &response)
			return response, err
		}
	}
	maxInt := int(^uint(0) >> 1)
	if page-1 > maxInt/limit {
		var response PaginatedResponse[Dinosaur]
		err := GetJSON(endpoint, &response)
		return response, err
	}

	start := (page - 1) * limit
	sourcePage := start/dinosaurAPIPageSize + 1
	offset := start % dinosaurAPIPageSize
	remaining := limit
	response := PaginatedResponse[Dinosaur]{}

	for remaining > 0 {
		sourceParams := params.Clone()
		sourceParams.Set("page", strconv.Itoa(sourcePage))
		sourceParams.Set("limit", strconv.Itoa(dinosaurAPIPageSize))
		var source PaginatedResponse[Dinosaur]
		if err := GetJSON(c.endpoint("dinosaurs", sourceParams), &source); err != nil {
			return PaginatedResponse[Dinosaur]{}, err
		}
		if sourcePage == start/dinosaurAPIPageSize+1 {
			response.Count = source.Count
		}
		if offset >= len(source.Results) {
			break
		}

		take := min(remaining, len(source.Results)-offset)
		response.Results = append(response.Results, source.Results[offset:offset+take]...)
		remaining -= take
		if len(source.Results) < dinosaurAPIPageSize {
			break
		}
		sourcePage++
		offset = 0
	}
	return response, nil
}

// GetSitePage récupère une page et ne met en cache que les réponses réussies.
func (c *Client) GetSitePage(params url.Values) (PaginatedResponse[Site], error) {
	endpoint := c.endpoint("sites", params)

	c.mu.Lock()
	if c.TTL > 0 && c.filtre_sites == endpoint && time.Since(c.siteLe) < c.TTL {
		response := c.page_site_sav
		response.Results = slices.Clone(response.Results)
		c.mu.Unlock()
		return response, nil
	}
	c.mu.Unlock()

	response, err := c.fetchSitePage(params, endpoint)
	if err != nil {
		return response, err
	}
	if c.TTL > 0 {
		cached := response
		cached.Results = slices.Clone(response.Results)
		c.mu.Lock()
		c.page_site_sav = cached
		c.filtre_sites = endpoint
		c.siteLe = time.Now()
		c.mu.Unlock()
	}
	return response, nil
}

func (c *Client) fetchSitePage(params url.Values, endpoint string) (PaginatedResponse[Site], error) {
	limit, err := strconv.Atoi(params.Get("limit"))
	if err != nil || (limit != 10 && limit != 20 && limit != 40) {
		var response PaginatedResponse[Site]
		err := GetJSON(endpoint, &response)
		return response, err
	}

	page := 1
	if value := params.Get("page"); value != "" {
		page, err = strconv.Atoi(value)
		if err != nil || page < 1 {
			var response PaginatedResponse[Site]
			err := GetJSON(endpoint, &response)
			return response, err
		}
	}
	maxInt := int(^uint(0) >> 1)
	if page-1 > maxInt/limit {
		var response PaginatedResponse[Site]
		err := GetJSON(endpoint, &response)
		return response, err
	}

	start := (page - 1) * limit
	sourcePage := start/siteAPIPageSize + 1
	offset := start % siteAPIPageSize
	remaining := limit
	response := PaginatedResponse[Site]{}

	for remaining > 0 {
		sourceParams := params.Clone()
		sourceParams.Set("page", strconv.Itoa(sourcePage))
		sourceParams.Set("limit", strconv.Itoa(siteAPIPageSize))
		var source PaginatedResponse[Site]
		if err := GetJSON(c.endpoint("sites", sourceParams), &source); err != nil {
			return PaginatedResponse[Site]{}, err
		}
		if sourcePage == start/siteAPIPageSize+1 {
			response.Count = source.Count
		}
		if offset >= len(source.Results) {
			break
		}

		take := min(remaining, len(source.Results)-offset)
		response.Results = append(response.Results, source.Results[offset:offset+take]...)
		remaining -= take
		if len(source.Results) < siteAPIPageSize {
			break
		}
		sourcePage++
		offset = 0
	}
	return response, nil
}
