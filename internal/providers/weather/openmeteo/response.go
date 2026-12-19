package openmeteo

type response struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timezone  string  `json:"timezone"`
	Current   current `json:"current"`
	Hourly    hourly  `json:"hourly"`
	Daily     daily   `json:"daily"`
}

type current struct {
	Time               string   `json:"time"`
	Interval           int      `json:"interval"`
	Temperature2m      *float64 `json:"temperature_2m"`
	RelativeHumidity2m *int     `json:"relative_humidity_2m"`
	WeatherCode        *int     `json:"weather_code"`
	WindSpeed10m       *float64 `json:"wind_speed_10m"`
	WindDirection10m   *int     `json:"wind_direction_10m"`
	IsDay              *int     `json:"is_day"`
}

type hourly struct {
	Time                     []string   `json:"time"`
	Temperature2m            []*float64 `json:"temperature_2m"`
	PrecipitationProbability []*int     `json:"precipitation_probability"`
	Precipitation            []*float64 `json:"precipitation"`
}

type daily struct {
	Time             []string   `json:"time"`
	Temperature2mMax []*float64 `json:"temperature_2m_max"`
	Temperature2mMin []*float64 `json:"temperature_2m_min"`
	WeatherCode      []*int     `json:"weather_code"`
	Sunrise          []*string  `json:"sunrise"`
	Sunset           []*string  `json:"sunset"`
	PrecipitationSum []*float64 `json:"precipitation_sum"`
}
