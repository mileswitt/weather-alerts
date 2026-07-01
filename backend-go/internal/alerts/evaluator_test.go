package alerts

import "testing"

func TestEvaluateNormalConditions(t *testing.T) {
	pref := Preferences{UserID: "u1", Location: "Denver", MaxTemperature: 95, MinTemperature: 20, MaxWindMph: 40, MaxStaleMin: 30}
	obs := Observation{Location: "Denver", TemperatureF: 72, WindMph: 8, AgeMinutes: 5}
	alert := Evaluate(pref, obs)
	if alert.Level != "normal" {
		t.Fatalf("expected normal, got %s", alert.Level)
	}
}

func TestEvaluateAlertConditions(t *testing.T) {
	pref := Preferences{UserID: "u1", Location: "Denver", MaxTemperature: 95, MinTemperature: 20, MaxWindMph: 40, MaxStaleMin: 30}
	obs := Observation{Location: "Denver", TemperatureF: 101, WindMph: 8, AgeMinutes: 5}
	alert := Evaluate(pref, obs)
	if alert.Level != "alert" {
		t.Fatalf("expected alert, got %s", alert.Level)
	}
}
