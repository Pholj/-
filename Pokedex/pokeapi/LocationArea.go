package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

)

type locationArea struct {
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	GameIndex int `json:"game_index"`
	ID        int `json:"id"`
	Location  struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Name  string `json:"name"`
	Names []struct {
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
		Name string `json:"name"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			EncounterDetails []struct {
				Chance          int   `json:"chance"`
				ConditionValues []any `json:"condition_values"`
				MaxLevel        int   `json:"max_level"`
				Method          struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"method"`
				MinLevel int `json:"min_level"`
			} `json:"encounter_details"`
			MaxChance int `json:"max_chance"`
			Version   struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}

func (c *Client) GetLocationArea(areaName string) (locationArea, error) {

	fullURL := baseURL + "/location-area/" + areaName
 
	//check the cache
	data, ok := c.cache.Get(fullURL)
	if ok {
		var locationcall locationArea

		err := json.Unmarshal(data, &locationcall)
		if err != nil {return locationArea{}, err}

		return locationcall, nil
	}

	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return locationArea{}, err
	}
	
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return locationArea{}, err
	}

	if resp.StatusCode != http.StatusOK {
		return locationArea{}, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	defer resp.Body.Close()

	data, err = io.ReadAll(resp.Body)
	if err != nil {
		return locationArea{}, err
	}

	var locationcall locationArea

	err = json.Unmarshal(data, &locationcall)
	if err != nil {return locationArea{}, err}

	c.cache.Add(fullURL, data)
	return locationcall, nil
}
