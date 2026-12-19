package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/rushice/pokedexcli/internal/pokecache"
)

func GetAndUnmarshal[T any](url string, cache *pokecache.Cache, responseStruct *T) error {
	// Try getting url data from cache
	cacheData, hit := cache.Get(url)
	if hit {
		return json.Unmarshal(cacheData, responseStruct)
	}

	// Do api request
	res, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("Error getting URL %s: %w", url, err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("Error reading URL %s response body: %w", url, err)
	}
	if res.StatusCode > 299 {
		return fmt.Errorf("URL %s response failed with status code: %d and \nbody: %s", url, res.StatusCode, body)
	}

	err = json.Unmarshal(body, responseStruct)
	if err != nil {
		return fmt.Errorf("Error unmarshalling JSON of URL %s response body: %w", url, err)
	}
	cache.Add(url, body)

	return nil
}
