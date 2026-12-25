package openmeteo

import (
	"fmt"
	"time"

	"github.com/robtcallahan/hcc/internal/providers/weather"
	openmeteoclient "github.com/robtcallahan/hcc/pkg/openmeteo"
)

func normalizeResponse(raw openmeteoclient.Response) (*weather.Forecast, error) {
	var warnings []string

	tz, err := time.LoadLocation(raw.Timezone)
	if err != nil {
		return nil, fmt.Errorf("load timezone: %w", err)
	}
	forecast := &weather.Forecast{
		Timezone: raw.Timezone,
		Location: weather.Location{
			Latitude:  raw.Latitude,
			Longitude: raw.Longitude,
		},
	}

	normCurrent, warn, err := normalizeCurrent(raw.Current, tz)
	warnings = append(warnings, warn...)
	if err != nil {
		return nil, fmt.Errorf("normalizeCurrent: %w", err)
	}
	forecast.Current = normCurrent

	normHourly, warn, err := normalizeHourly(raw.Hourly, tz)
	warnings = append(warnings, warn...)
	if err != nil {
		return nil, fmt.Errorf("normalizeHourly: %w", err)
	}
	forecast.Hourly = normHourly

	normDaily, warn, err := normalizeDaily(raw.Daily, tz)
	warnings = append(warnings, warn...)
	if err != nil {
		return nil, fmt.Errorf("normalizeDaily: %w", err)
	}
	forecast.Daily = normDaily

	forecast.Warnings = warnings
	return forecast, nil
}

func normalizeCurrent(raw openmeteoclient.Current, tz *time.Location) (*weather.CurrentConditions, []string, error) {
	var warnings []string

	t, err := time.ParseInLocation("2006-01-02T15:04", raw.Time, tz)
	if err != nil {
		return nil, warnings, fmt.Errorf("parse time: %w", err)
	}
	current := &weather.CurrentConditions{
		Time:             t,
		Temperature:      raw.Temperature2m,
		RelativeHumidity: raw.RelativeHumidity2m,
		WindSpeed:        raw.WindSpeed10m,
		WindDirection:    raw.WindDirection10m,
	}

	condition, err := normalizeCondition(raw.WeatherCode)
	if err != nil {
		warnings = append(warnings, err.Error())
	}
	current.WeatherCondition = condition

	tod, err := normalizeTimeOfDay(raw.IsDay)
	if err != nil {
		warnings = append(warnings, err.Error())
	}
	current.TimeOfDay = tod

	return current, warnings, nil
}

func normalizeHourly(raw openmeteoclient.Hourly, tz *time.Location) ([]weather.HourlyForecast, []string, error) {
	var warnings []string
	result := make([]weather.HourlyForecast, 0, len(raw.Time))

	n := len(raw.Time)
	if len(raw.Temperature2m) != n ||
		len(raw.PrecipitationProbability) != n ||
		len(raw.Precipitation) != n {
		return nil, nil, fmt.Errorf("hourly slice lengths do not match")
	}

	for i, hour := range raw.Time {
		t, err := time.ParseInLocation("2006-01-02T15:04", hour, tz)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("parse time %q at index %d: %v", hour, i, err))
			continue
		}

		result = append(result,
			weather.HourlyForecast{
				Time:                      t,
				Temperature:               raw.Temperature2m[i],
				PrecipitationProbability:  raw.PrecipitationProbability[i],
				PrecipitationAccumulation: raw.Precipitation[i],
			})
	}

	if len(result) == 0 {
		return nil, warnings, fmt.Errorf("no valid hourly forecasts")
	}
	return result, warnings, nil
}

func normalizeDaily(raw openmeteoclient.Daily, tz *time.Location) ([]weather.DailyForecast, []string, error) {
	var warnings []string
	result := make([]weather.DailyForecast, 0, len(raw.Time))

	n := len(raw.Time)
	if len(raw.Temperature2mMax) != n ||
		len(raw.Temperature2mMin) != n ||
		len(raw.WeatherCode) != n ||
		len(raw.Sunrise) != n ||
		len(raw.Sunset) != n ||
		len(raw.PrecipitationSum) != n {
		return nil, nil, fmt.Errorf("daily slice lengths do not match")
	}

	for i, date := range raw.Time {
		t, err := time.ParseInLocation("2006-01-02", date, tz)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("parse time %q at index %d: %v", date, i, err))
			continue
		}

		condition, err := normalizeCondition(raw.WeatherCode[i])
		if err != nil {
			warnings = append(warnings, err.Error())
		}

		sunrise, err := normalizeOptionalTime(raw.Sunrise[i], tz)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("sunrise at index %d: %v", i, err))
		}

		sunset, err := normalizeOptionalTime(raw.Sunset[i], tz)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("sunset at index %d: %v", i, err))
		}

		result = append(result,
			weather.DailyForecast{
				Date:                      t,
				HighTemperature:           raw.Temperature2mMax[i],
				LowTemperature:            raw.Temperature2mMin[i],
				WeatherCondition:          condition,
				Sunrise:                   sunrise,
				Sunset:                    sunset,
				PrecipitationAccumulation: raw.PrecipitationSum[i],
			})
	}

	if len(result) == 0 {
		return nil, warnings, fmt.Errorf("no valid daily forecasts")
	}
	return result, warnings, nil
}

func normalizeOptionalTime(value *string, tz *time.Location) (*time.Time, error) {
	if value == nil {
		return nil, nil
	}

	t, err := time.ParseInLocation("2006-01-02T15:04", *value, tz)
	if err != nil {
		return nil, err
	}

	return &t, nil
}

func normalizeCondition(code *int) (*weather.Condition, error) {
	if code == nil {
		return nil, nil
	}
	if condition, ok := conditions[*code]; ok {
		return &condition, nil
	}
	return nil, fmt.Errorf("unknown condition code: %d", *code)
}

func normalizeTimeOfDay(isDay *int) (*weather.TimeOfDay, error) {
	if isDay == nil {
		return nil, nil
	}

	switch *isDay {
	case 0:
		night := weather.Night
		return &night, nil
	case 1:
		day := weather.Day
		return &day, nil
	default:
		return nil, fmt.Errorf("unknown value of isDay: %d", *isDay)
	}
}
