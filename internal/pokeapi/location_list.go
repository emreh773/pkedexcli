package pokeapi

import (
	"encoding/json"
	"io"
)

func (c *Client) GetLocationAreas(url string) (Locations, error) {
	if url == "" {
		url = baseURL + "/location-area/"
	}

	if body, exists := c.cache.Get(url); exists {
		loc := Locations{}
		err := json.Unmarshal(body, &loc)
		if err != nil {
			return Locations{}, err
		}
		return loc, nil
	}

	res, err := c.httpClient.Get(url)
	if err != nil {
		return Locations{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return Locations{}, err
	}

	c.cache.Add(url, body)

	loc := Locations{}
	err = json.Unmarshal(body, &loc)
	if err != nil {
		return Locations{}, err
	}

	return loc, err
}
