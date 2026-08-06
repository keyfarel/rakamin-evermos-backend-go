// Package utils provides utility helpers including an Indonesian region API client.
package utils

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

// wilayahAPIBaseURL is the base URL for the Indonesian region API.
const (
	wilayahAPIBaseURL = "https://emsifa.github.io/api-wilayah-indonesia/api/"
)

type cacheItem struct {
	data      []byte
	expiresAt time.Time
}

// WilayahClient handles HTTP requests to the Indonesian region API.
type WilayahClient struct {
	client *http.Client
	cache  sync.Map
}

// Province represents a province returned by the API.
type Province struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// City represents a city or regency returned by the API.
type City struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// District represents a district returned by the API.
type District struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Village represents a village returned by the API.
type Village struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// NewWilayahClient creates a new WilayahClient with a predefined timeout.
func NewWilayahClient() *WilayahClient {
	return &WilayahClient{
		client: &http.Client{
			// [WIL-02] Maximum 2s timeout for EMSifa API
			Timeout: 2 * time.Second,
		},
	}
}

func (c *WilayahClient) getFromCache(key string) ([]byte, bool) {
	if item, ok := c.cache.Load(key); ok {
		ci := item.(cacheItem)
		if time.Now().Before(ci.expiresAt) {
			return ci.data, true
		}
		c.cache.Delete(key)
	}
	return nil, false
}

func (c *WilayahClient) setCache(key string, data []byte) {
	// [WIL-02] Cache Stampede Mitigation:
	// Base TTL is 1 hour. Add jitter between 0 and 2 hours additional.
	// Total TTL will be between 1 and 3 hours.
	baseTTL := 1 * time.Hour
	jitter := time.Duration(rand.Intn(120)) * time.Minute
	expiresAt := time.Now().Add(baseTTL + jitter)

	c.cache.Store(key, cacheItem{
		data:      data,
		expiresAt: expiresAt,
	})
}

// fetchData performs an HTTP GET request and decodes the JSON response.
func (c *WilayahClient) fetchData(url string, target interface{}) error {
	if cachedData, ok := c.getFromCache(url); ok {
		return json.Unmarshal(cachedData, target)
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		// [WIL-02] Fallback if API is unreachable or timeout
		return fmt.Errorf("service unavailable (fallback): %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("received non-200 status code %d from %s", resp.StatusCode, url)
	}

	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return fmt.Errorf("failed to decode JSON from %s: %w", url, err)
	}

	if dataBytes, err := json.Marshal(target); err == nil {
		c.setCache(url, dataBytes)
	}

	return nil
}

// GetProvinces retrieves all provinces from the API.
func (c *WilayahClient) GetProvinces() ([]Province, error) {
	var provinces []Province
	url := fmt.Sprintf("%sprovinces.json", wilayahAPIBaseURL)
	err := c.fetchData(url, &provinces)
	return provinces, err
}

// GetCities retrieves all cities or regencies for a given province ID.
func (c *WilayahClient) GetCities(provinceID string) ([]City, error) {
	var cities []City
	url := fmt.Sprintf("%sregencies/%s.json", wilayahAPIBaseURL, provinceID)
	err := c.fetchData(url, &cities)
	return cities, err
}

// GetDistricts retrieves all districts for a given city or regency ID.
func (c *WilayahClient) GetDistricts(cityID string) ([]District, error) {
	var districts []District
	url := fmt.Sprintf("%sdistricts/%s.json", wilayahAPIBaseURL, cityID)
	err := c.fetchData(url, &districts)
	return districts, err
}

// GetVillages retrieves all villages for a given district ID.
func (c *WilayahClient) GetVillages(districtID string) ([]Village, error) {
	var villages []Village
	url := fmt.Sprintf("%svillages/%s.json", wilayahAPIBaseURL, districtID)
	err := c.fetchData(url, &villages)
	return villages, err
}
