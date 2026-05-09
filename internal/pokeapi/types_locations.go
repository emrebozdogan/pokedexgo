package pokeapi

type locationArea struct {
	Count    int                  `json:"name"`
	Next     *string              `json:"next"`
	Previous *string              `json:"previous"`
	Results  []locationAreaResult `json:"results"`
}

type locationAreaResult struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
