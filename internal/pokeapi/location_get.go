package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
)

func (c *Client) GetAreaPokemon(areaName string) (AreaPokemon, error) {
	fullURL := baseURL + "/location-area/" + areaName

	if body, exists := c.cache.Get(fullURL); exists {
		apok := AreaPokemon{}
		err := json.Unmarshal(body, &apok)
		if err != nil {
			return AreaPokemon{}, err
		}
		return apok, nil
	}

	res, err := c.httpClient.Get(fullURL)
	if err != nil {
		return AreaPokemon{}, err
	}
	defer res.Body.Close()

	if res.StatusCode > 399 {
		return AreaPokemon{}, fmt.Errorf("bad status code: %v", res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return AreaPokemon{}, err
	}

	c.cache.Add(fullURL, body)

	apok := AreaPokemon{}
	err = json.Unmarshal(body, &apok)
	if err != nil {
		return AreaPokemon{}, err
	}

	return apok, nil
}

func (c *Client) GetPokemonInfo(pokemonName string) (Pokemon, error) {
	fullURL := baseURL + "/pokemon/" + pokemonName

	if body, exists := c.cache.Get(fullURL); exists {
		pok := Pokemon{}
		err := json.Unmarshal(body, &pok)
		if err != nil {
			return Pokemon{}, err
		}
		return pok, nil
	}

	res, err := c.httpClient.Get(fullURL)
	if err != nil {
		return Pokemon{}, err
	}
	defer res.Body.Close()

	if res.StatusCode > 399 {
		return Pokemon{}, fmt.Errorf("bad status code: %v", res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return Pokemon{}, err
	}

	c.cache.Add(fullURL, body)

	pok := Pokemon{}
	err = json.Unmarshal(body, &pok)
	if err != nil {
		return Pokemon{}, err
	}

	return pok, nil
}
