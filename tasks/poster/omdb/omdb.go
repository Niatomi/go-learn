package omdb

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const OMDAPI_URL = "http://www.omdbapi.com/?t=%v&y=%d&apiKey=140550a0"

func GetPoster(title string, year int) ([]byte, error) {
	url := fmt.Sprintf(OMDAPI_URL, title, year)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("Film with title %v doesn't exists", title)
	}
	rawResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var jsonItem OMDBResponse
	json.Unmarshal(rawResp, &jsonItem)

	if jsonItem.Poster == "N/A" {
		return nil, fmt.Errorf("Film %v doesn't have poster", title)
	}
	resp, err = http.Get(jsonItem.Poster)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("Film %v doesn't have poster", title)
	}
	posterBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return posterBytes, nil
}
