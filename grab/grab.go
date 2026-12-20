package grab

import (
	"net/http"
	"net/url"
	"fmt"
	"io"
	"pokedex/pokecache"
	"time"
)

type HTTPClient struct {
	httpClient http.Client
	cache *pokecache.Cache
}

func NewClient(interval, cacheDuration time.Duration) HTTPClient {
	return HTTPClient{
		httpClient: http.Client{
			Timeout: interval,
		},
		cache: pokecache.NewCache(cacheDuration),
	}
}

func (h *HTTPClient) Grab(url string, searchParameters string) ([]byte, error) {	
	fullUrl := url

	if len(searchParameters) != 0 {
		fullUrl = fullUrl + "?" + searchParameters
	}

	hit, ok := h.cache.Get(fullUrl)
	if ok {
		return hit, nil
	}

	req, err := http.NewRequest("GET", fullUrl, nil)
	if err != nil {
		return []byte{}, fmt.Errorf("Request Error: %v", err)
	}

	res, err := h.httpClient.Do(req)
	if err != nil {
		return []byte{}, fmt.Errorf("Response Error: %v", err)
	}

	defer res.Body.Close()

	if res.StatusCode > 299 {
		return []byte{}, fmt.Errorf("Status Code Errror: Response return error code %v", res.StatusCode)
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return []byte{}, fmt.Errorf("I/o Error: %v", err)
	}

	h.cache.Add(fullUrl, data)

	return data, nil
}

func GrabSearchParameters(urlString string) (string, error) {
	parsedURL, err := url.Parse(urlString)
	if err != nil {
		return "", fmt.Errorf("Parsing Error: %v", err)
	}

	return parsedURL.RawQuery, nil
}
