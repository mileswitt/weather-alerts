package alerts

import "fmt"

type Preferences struct {
	UserID          string  `json:"userId"`
	Location       string  `json:"location"`
	MaxTemperature float64 `json:"maxTemperature"`
	MinTemperature float64 `json:"minTemperature"`
	MaxWindMph     float64 `json:"maxWindMph"`
	MaxStaleMin    int     `json:"maxStaleMinutes"`
}

type Observation struct {
	Location      string  `json:"location"`
	TemperatureF  float64 `json:"temperatureF"`
	WindMph       float64 `json:"windMph"`
	AgeMinutes    int     `json:"ageMinutes"`
	ConditionText string  `json:"conditionText"`
}

type Alert struct {
	UserID   string   `json:"userId"`
	Level    string   `json:"level"`
	Messages []string `json:"messages"`
}

func Evaluate(pref Preferences, obs Observation) Alert {
	messages := []string{}
	level := "normal"

	if pref.Location != obs.Location {
		messages = append(messages, fmt.Sprintf("observation location %q does not match preference %q", obs.Location, pref.Location))
		level = "warning"
	}
	if pref.MaxStaleMin > 0 && obs.AgeMinutes > pref.MaxStaleMin {
		messages = append(messages, "weather data is stale")
		level = "warning"
	}
	if obs.TemperatureF >= pref.MaxTemperature {
		messages = append(messages, "temperature is above configured maximum")
		level = "alert"
	}
	if obs.TemperatureF <= pref.MinTemperature {
		messages = append(messages, "temperature is below configured minimum")
		level = "alert"
	}
	if obs.WindMph >= pref.MaxWindMph {
		messages = append(messages, "wind speed is above configured maximum")
		level = "alert"
	}
	if len(messages) == 0 {
		messages = append(messages, "conditions are within configured thresholds")
	}

	return Alert{UserID: pref.UserID, Level: level, Messages: messages}
}
