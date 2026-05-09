package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c Client) ListPokemons(name *string) (RootLocation, error) {
	fullURL := baseURL + "/location-area/" + *name

	if val, ok := c.cache.Get(fullURL); ok {
		var RootLocation RootLocation
		err := json.Unmarshal(val, &RootLocation)
		if err != nil {
			return RootLocation, err
		}
		return RootLocation, nil
	}

	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return RootLocation{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return RootLocation{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return RootLocation{}, err
	}

	c.cache.Add(fullURL, body)

	var RootLocation RootLocation
	err = json.Unmarshal(body, &RootLocation)

	if err != nil {
		return RootLocation, err
	}

	return RootLocation, nil

}
