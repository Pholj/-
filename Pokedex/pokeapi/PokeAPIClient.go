package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	pokecache "github.com/Pholj/pokedexcli/internal"
)

const (
	baseURL = "https://pokeapi.co/api/v2"
)

type Locations struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}
type Client struct{
	httpClient http.Client
	cache pokecache.Cache
}

func NewClient(timeout time.Duration) Client {
	return Client{
		httpClient: http.Client{
			Timeout:  timeout,
		},
		cache: pokecache.NewCache(timeout),
	}
}

func (c *Client) GetLocations(url *string) (Locations, error) {
	fullURL := baseURL + "/location-area"
	if url != nil {
		fullURL = *url
	}
	//check the cache
	data, ok := c.cache.Get(fullURL)
	if ok {
		var locationcall Locations

		err := json.Unmarshal(data, &locationcall)
		if err != nil {return Locations{}, err}

		return locationcall, nil
	}

	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return Locations{}, err
	}
	
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Locations{}, err
	}

	if resp.StatusCode != http.StatusOK {
		return Locations{}, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	defer resp.Body.Close()

	data, err = io.ReadAll(resp.Body)
	if err != nil {
		return Locations{}, err
	}

	var locationcall Locations

	err = json.Unmarshal(data, &locationcall)
	if err != nil {return Locations{}, err}

	c.cache.Add(fullURL, data)
	return locationcall, nil
}