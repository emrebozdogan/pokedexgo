package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c Client) CatchPokemon(name *string) (RootPokemon, error) {
	fullURL := baseURL + "/pokemon/" + *name

	if val, ok := c.cache.Get(fullURL); ok {
		var pokemon RootPokemon
		err := json.Unmarshal(val, &pokemon)
		if err != nil {
			return RootPokemon{}, err
		}
		return pokemon, nil
	}

	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return RootPokemon{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return RootPokemon{}, err
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return RootPokemon{}, err
	}

	c.cache.Add(fullURL, body)

	var pokemon RootPokemon

	err = json.Unmarshal(body, &pokemon)
	if err != nil {
		return RootPokemon{}, err
	}

	return pokemon, nil
}
