package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) GetLocation(name string) (RespLocationArea, error) {
	url := baseURL + "/location-area/" + name

	if val, ok := c.cache.Get(url); ok {
		location := RespLocationArea{}
		err := json.Unmarshal(val, &location)
		if err != nil {
			return RespLocationArea{}, err
		}
		return location, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespLocationArea{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespLocationArea{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode > 399 {
		return RespLocationArea{}, fmt.Errorf("location area request failed with status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespLocationArea{}, err
	}

	location := RespLocationArea{}
	err = json.Unmarshal(body, &location)
	if err != nil {
		return RespLocationArea{}, err
	}

	c.cache.Add(url, body)

	return location, nil
}
