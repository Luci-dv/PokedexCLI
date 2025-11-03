package pokeapi

import (
	"encoding/json"
	"io"
	"fmt"
	"net/http"
)

// GetPokemon
func (c *Client) GetPokemon(pokemonName string) (Pokemon, error) {
	var out Pokemon
	url := fmt.Sprintf("%s/pokemon/%s", baseURL, pokemonName)

	// cache check
	if b, ok := c.cache.Get(url); ok{
		if err := json.Unmarshal(b, &out); err != nil {
			return out, err
		}
		return out, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return out, err
	}
	res, err := c.httpClient.Do(req)
	if err != nil {
		return out, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return out, fmt.Errorf("bad status: %s", res.StatusCode)
	}
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return out, err
	}

	c.cache.Add(url, b)
	if err := json.Unmarshal(b, &out); err != nil {
		return out, err
	}
	return out, nil
}