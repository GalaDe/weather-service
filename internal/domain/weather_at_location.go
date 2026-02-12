package domain

import "fmt"

type WeatherAtLocation struct {
	Location Location `json:"location"`
	Forecast Forecast `json:"forecast"`
}

func (w WeatherAtLocation) Message() string {
	return fmt.Sprintf("The weather in %s is: %s", w.Location.Name, w.Forecast.DetailedForecast)
}
