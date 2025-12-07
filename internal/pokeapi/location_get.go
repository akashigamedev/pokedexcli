package pokeapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) GetLocation(location string) (Location, error) {
	url := baseURL + "/location-area"

	if location == "" {
		return Location{}, errors.New("Please provide a location name")
	}

	url = fmt.Sprintf("%s/%s", url, location)

	if val, ok := c.cache.Get(url); ok {
		pokemonsInLocationResp := Location{}
		if err := json.Unmarshal(val, &pokemonsInLocationResp); err != nil {
			return Location{}, err
		}
		return pokemonsInLocationResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Location{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Location{}, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return Location{}, err
	}

	pokemonsInLocationResp := Location{}
	if err := json.Unmarshal(data, &pokemonsInLocationResp); err != nil {
		return Location{}, err
	}

	c.cache.Add(url, data)
	return pokemonsInLocationResp, nil
}
