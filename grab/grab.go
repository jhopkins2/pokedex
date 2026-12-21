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

func (h *HTTPClient) GrabSearch(url string, searchParameters string) ([]byte, error) {	
	fullUrl := url

	if len(searchParameters) != 0 {
		fullUrl = fullUrl + "?" + searchParameters
	}

	return h.grab(fullUrl)
}

func (h *HTTPClient) PlainGrab(url string) ([]byte, error) {
	return h.grab(url)
}

func (h *HTTPClient) grab(url string) ([]byte, error) {
	hit, ok := h.cache.Get(url)
	if ok {
		return hit, nil
	}

	req, err := http.NewRequest("GET", url, nil)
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

	h.cache.Add(url, data)

	return data, nil	
}

func ParseSearchParameters(urlString string) (string, error) {
	parsedURL, err := url.Parse(urlString)
	if err != nil {
		return "", fmt.Errorf("Parsing Error: %v", err)
	}

	return parsedURL.RawQuery, nil
}
