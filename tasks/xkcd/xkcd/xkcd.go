package xkcd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const XKCD_URL = "https://xkcd.com/%v/info.0.json"

func DownloadAll() (*[]Item, error) {
	comicsIdx := 1
	var result []Item
	for {
		url := fmt.Sprintf(XKCD_URL, comicsIdx)
		resp, err := http.Get(url)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode == 404 {
			break
		}
		defer resp.Body.Close()
		rawData, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}
		var item Item
		json.Unmarshal(rawData, &item)
		result = append(result, item)
		comicsIdx++
		time.Sleep(100 * time.Microsecond)
	}
	return &result, nil
}
