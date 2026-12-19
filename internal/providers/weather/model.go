package weather

import "time"

type Forecast struct {
	Timezone  string             `json:"timezone"`
	Location  Location           `json:"location"`
	Warnings  []string           `json:"warnings"`
	Stale     bool               `json:"stale"`
	FetchedAt time.Time          `json:"fetched_at"`
	Current   *CurrentConditions `json:"current"`
	Hourly    []HourlyForecast   `json:"hourly"`
	Daily     []DailyForecast    `json:"daily"`
}

type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type CurrentConditions struct {
	Time             time.Time  `json:"time"`
	Temperature      *float64   `json:"temperature"`
	RelativeHumidity *int       `json:"relative_humidity"`
	WeatherCondition *Condition `json:"weather_condition"`
	WindSpeed        *float64   `json:"wind_speed"`
	WindDirection    *int       `json:"wind_direction"`
	TimeOfDay        *TimeOfDay `json:"time_of_day"`
}

type DailyForecast struct {
	Date                      time.Time  `json:"date"`
	HighTemperature           *float64   `json:"high_temperature"`
	LowTemperature            *float64   `json:"low_temperature"`
	WeatherCondition          *Condition `json:"weather_condition"`
	Sunrise                   *time.Time `json:"sunrise"`
	Sunset                    *time.Time `json:"sunset"`
	PrecipitationAccumulation *float64   `json:"precipitation_accumulation"`
}

type HourlyForecast struct {
	Time                      time.Time `json:"time"`
	Temperature               *float64  `json:"temperature"`
	PrecipitationProbability  *int      `json:"precipitation_probability"`
	PrecipitationAccumulation *float64  `json:"precipitation_accumulation"`
}

type TimeOfDay string

const (
	Day   TimeOfDay = "Day"
	Night TimeOfDay = "Night"
)

type Condition string

const (
	ConditionClearSky                   Condition = "clear_sky"
	ConditionMainlyClear                Condition = "mainly_clear"
	ConditionPartlyCloudy               Condition = "partly_cloudy"
	ConditionOvercast                   Condition = "overcast"
	ConditionFog                        Condition = "fog"
	ConditionDepositingRimeFog          Condition = "depositing_rime_fog"
	ConditionLightDrizzle               Condition = "light_drizzle"
	ConditionModerateDrizzle            Condition = "moderate_drizzle"
	ConditionDenseDrizzle               Condition = "dense_drizzle"
	ConditionLightFreezingDrizzle       Condition = "light_freezing_drizzle"
	ConditionDenseFreezingDrizzle       Condition = "dense_freezing_drizzle"
	ConditionSlightRain                 Condition = "slight_rain"
	ConditionModerateRain               Condition = "moderate_rain"
	ConditionHeavyRain                  Condition = "heavy_rain"
	ConditionLightFreezingRain          Condition = "light_freezing_rain"
	ConditionHeavyFreezingRain          Condition = "heavy_freezing_rain"
	ConditionSlightSnowfall             Condition = "slight_snowfall"
	ConditionModerateSnowfall           Condition = "moderate_snowfall"
	ConditionHeavySnowfall              Condition = "heavy_snowfall"
	ConditionSnowGrains                 Condition = "snow_grains"
	ConditionSlightRainShowers          Condition = "slight_rain_showers"
	ConditionModerateRainShowers        Condition = "moderate_rain_showers"
	ConditionViolentRainShowers         Condition = "violent_rain_showers"
	ConditionSlightSnowShowers          Condition = "slight_snow_showers"
	ConditionHeavySnowShowers           Condition = "heavy_snow_showers"
	ConditionThunderstorm               Condition = "thunderstorm"
	ConditionThunderstormWithSlightHail Condition = "thunderstorm_with_slight_hail"
	ConditionHeavyThunderstorm          Condition = "heavy_thunderstorm"
	ConditionThunderstormWithHeavyHail  Condition = "thunderstorm_with_heavy_hail"
)
