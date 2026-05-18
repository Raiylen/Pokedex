package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Config) GetArea(areaName string) (Area, error) {
	url := "https://pokeapi.co/api/v2/location-area/" + areaName

	if val, ok := c.cache.Get(url); ok {
		locationsResp := Area{}
		err := json.Unmarshal(val, &locationsResp)
		if err != nil {
			return Area{}, err
		}
		return locationsResp, nil
	}
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Area{}, err
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return Area{}, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return Area{}, err
	}

	locationsResp := Area{}
	err = json.Unmarshal(data, &locationsResp)
	if err != nil {
		return Area{}, err
	}

	c.cache.Add(url, data)
	return locationsResp, nil
}
