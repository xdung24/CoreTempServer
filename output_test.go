package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestWriteJSONSnapshot(t *testing.T) {
	timestamp := time.Date(2026, time.December, 1, 1, 2, 3, 0, time.FixedZone("test", 7*60*60))
	readings := []coreTemperature{
		{CPU: 0, Core: 0, Celsius: 42.5},
		{CPU: 1, Core: 0, Celsius: 48},
		{CPU: 0, Core: 1, Celsius: 52.5},
	}

	var output bytes.Buffer
	if err := writeJSONSnapshot(&output, timestamp, 52.5, readings); err != nil {
		t.Fatal(err)
	}

	var snapshot jsonTemperatureSnapshot
	if err := json.Unmarshal(output.Bytes(), &snapshot); err != nil {
		t.Fatalf("output is not a JSON object: %v", err)
	}
	if !snapshot.Timestamp.Equal(timestamp) {
		t.Errorf("timestamp = %s, want %s", snapshot.Timestamp, timestamp)
	}
	if snapshot.MaximumTemperature != 52.5 {
		t.Errorf("maximum temperature = %v, want 52.5", snapshot.MaximumTemperature)
	}
	wantCPUs := []jsonCPUTemperatures{
		{CPU: 0, Cores: []jsonTemperatureReading{
			{Core: 0, Temperature: 42.5},
			{Core: 1, Temperature: 52.5},
		}},
		{CPU: 1, Cores: []jsonTemperatureReading{
			{Core: 0, Temperature: 48},
		}},
	}
	if !reflect.DeepEqual(snapshot.CPUs, wantCPUs) {
		t.Errorf("CPU groups = %+v, want %+v", snapshot.CPUs, wantCPUs)
	}

	var object map[string]json.RawMessage
	if err := json.Unmarshal(output.Bytes(), &object); err != nil {
		t.Fatal(err)
	}
	if _, ok := object["cpus"]; !ok {
		t.Fatal("JSON output is missing the cpus array")
	}
	if got := bytes.Count(output.Bytes(), []byte(`"cpu":`)); got != 2 {
		t.Errorf("CPU ID appears %d times, want once per CPU (2)", got)
	}
}
