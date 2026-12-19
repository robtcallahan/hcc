package weather

import "time"

type Forecast struct {
	Timezone string
	Location Location
	Current  *CurrentConditions
	Hourly   []HourlyForecast
	Daily    []DailyForecast
	Warnings []string
}

type Location struct {
	Latitude  float64
	Longitude float64
}

type CurrentConditions struct {
	Time             time.Time
	Temperature      *float64
	RelativeHumidity *int
	WeatherCondition *Condition
	WindSpeed        *float64
	WindDirection    *int
	TimeOfDay        *TimeOfDay
}

type DailyForecast struct {
	Date                      time.Time
	HighTemperature           *float64
	LowTemperature            *float64
	WeatherCondition          *Condition
	Sunrise                   *time.Time
	Sunset                    *time.Time
	PrecipitationAccumulation *float64
}

type HourlyForecast struct {
	Time                      time.Time
	Temperature               *float64
	PrecipitationProbability  *int
	PrecipitationAccumulation *float64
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
