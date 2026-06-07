package main

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"time"
)

/*
type TemperatureResponse struct {
	Value       float64   `json:"value"`
	Unit        string    `json:"unit"`
	Timestamp   time.Time `json:"timestamp"`
	Location    string    `json:"location"`
	Status      string    `json:"status"`
	SensorID    string    `json:"sensor_id"`
	SensorType  string    `json:"sensor_type"`
	Description string    `json:"description"`
}
*/

type TemperatureResponse struct {
	Value    float64 `json:"value"`
	Location string  `json:"location"`
	Status   string  `json:"status"`
}

func handler(res http.ResponseWriter, req *http.Request) {
	tempResp := TemperatureResponse{
		Value:    randValue(),
		Location: req.URL.Query().Get("location"),
		Status:   `active`,
	}
	resp, err := json.Marshal(tempResp)
	if err != nil {
		panic(err)
	}
	if _, err = res.Write(resp); err != nil {
		panic(err)
	}
}

func main() {
	http.HandleFunc(`/temperature`, handler)
	http.HandleFunc(`/temperature/`, handler)

	err := http.ListenAndServe(`:8081`, nil)
	if err != nil {
		panic(err)
	}
}

func randValue() float64 {
	randomizer := rand.New(rand.NewSource(time.Now().UnixNano()))
	minValue, maxValue := 0.0, 50.0
	return minValue + randomizer.Float64()*(maxValue-minValue)
}
