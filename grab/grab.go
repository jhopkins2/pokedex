package grab

import (
	"net/http"
	"net/url"
	"fmt"
	"io"
)

func Grab(url string, searchParameters string) ([]byte, error) {	
	fullUrl := url

	if len(searchParameters) != 0 {
		fullUrl = fullUrl + "?" + searchParameters
	}

	res, err := http.Get(fullUrl)
	if err != nil {
		return []byte{}, fmt.Errorf("Request Error: %v", err)
	}

	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return []byte{}, fmt.Errorf("I/o Error: %v", err)
	}
	

	return data, nil
}

func GrabSearchParameters(urlString string) (string, error) {
	parsedURL, err := url.Parse(urlString)
	if err != nil {
		return "", fmt.Errorf("Parsing Error: %v", err)
	}

	return parsedURL.RawQuery, nil
}
