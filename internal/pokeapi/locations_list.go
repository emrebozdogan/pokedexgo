package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c Client) ListLocations(pageURL *string) (locationArea, error) {
	url := baseURL + "/location-area"
	if pageURL == nil {
		pageURL = &url
	}

	if val, ok := c.cache.Get(*pageURL); ok {
		var location locationArea
		err := json.Unmarshal(val, &location)
		if err != nil {
			return locationArea{}, err
		}
		return location, nil
	}

	req, err := http.NewRequest("GET", *pageURL, nil)

	if err != nil {
		return locationArea{}, err
	}

	res, err := c.httpClient.Do(req)

	if err != nil {
		return locationArea{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)

	if err != nil {
		return locationArea{}, err
	}

	c.cache.Add(url, body)
	var locations locationArea

	err = json.Unmarshal(body, &locations)

	if err != nil {
		return locationArea{}, err
	}

	return locations, nil
}
