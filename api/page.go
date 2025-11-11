package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

func (api *API) GetPageImages(year int, issue int, codeName string, page int) ([]string, error) {
	params := url.Values{}
	params.Add("year", strconv.Itoa(year))
	params.Add("issue", strconv.Itoa(issue))
	params.Add("codename", codeName)
	params.Add("page", strconv.Itoa(page))
	params.Add("types", "getbigimages")

	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("http://%s/FReader/h5/handle/originalapi.ashx?%s", api.host, params.Encode()), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to new request: %s", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64; rv:126.0) Gecko/20100101 Firefox/126.0")
	resp, err := api.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get page images: %s", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get page images: unexpected status code %d", resp.StatusCode)
	}

	images := []string{}
	err = json.NewDecoder(resp.Body).Decode(&images)
	if err != nil {
		return nil, fmt.Errorf("failed to decode page images: %s", err)
	}

	return images, nil
}
