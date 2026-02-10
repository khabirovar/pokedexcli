package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Location struct {
	Name string `json:name`
	Url  string `json:url`
}

type LocationResponse struct {
	Count    int        `json:count`
	Next     string     `json:next`
	Previous string     `json:previous`
	Results  []Location `json:results`
}

func GetLocationResponse(url string) (LocationResponse, error) {

	res, err := http.Get(url)
	if err != nil {
		return LocationResponse{}, fmt.Errorf("Error getting response: %w", err)
	}
	defer res.Body.Close()

	var locationResponse LocationResponse
	err = json.NewDecoder(res.Body).Decode(&locationResponse)
	if err != nil {
		return LocationResponse{}, fmt.Errorf("Json decoding error: %w", err)
	}

	return locationResponse, nil
}
