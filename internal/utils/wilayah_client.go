// Package utils provides utility helpers including an Indonesian region API client.
package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// wilayahAPIBaseURL is the base URL for the Indonesian region API.
const (
	wilayahAPIBaseURL = "https://emsifa.github.io/api-wilayah-indonesia/api/"
)

// WilayahClient handles HTTP requests to the Indonesian region API.
type WilayahClient struct {
	client *http.Client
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
			Timeout: 15 * time.Second,
		},
	}
}

// fetchData performs an HTTP GET request and decodes the JSON response.
func (c *WilayahClient) fetchData(url string, target interface{}) error {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute request to %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("received non-200 status code %d from %s", resp.StatusCode, url)
	}

	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return fmt.Errorf("failed to decode JSON from %s: %w", url, err)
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