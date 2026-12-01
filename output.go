package main

import (
	"encoding/json"
	"fmt"
	"io"
	"time"
)

type jsonTemperatureReading struct {
	Core        int     `json:"core"`
	Temperature float64 `json:"temp_c"`
}

type jsonCPUTemperatures struct {
	CPU   int                      `json:"cpu"`
	Cores []jsonTemperatureReading `json:"cores"`
}

type jsonTemperatureSnapshot struct {
	Timestamp          time.Time             `json:"ts"`
	MaximumTemperature float64               `json:"max_c"`
	CPUs               []jsonCPUTemperatures `json:"cpus"`
}

func writeJSONSnapshot(writer io.Writer, timestamp time.Time, maximum float64, readings []coreTemperature) error {
	snapshot := jsonTemperatureSnapshot{
		Timestamp:          timestamp.UTC(),
		MaximumTemperature: maximum,
		CPUs:               make([]jsonCPUTemperatures, 0),
	}
	cpuIndexes := make(map[int]int)
	for _, reading := range readings {
		index, exists := cpuIndexes[reading.CPU]
		if !exists {
			index = len(snapshot.CPUs)
			cpuIndexes[reading.CPU] = index
			snapshot.CPUs = append(snapshot.CPUs, jsonCPUTemperatures{CPU: reading.CPU})
		}
		snapshot.CPUs[index].Cores = append(snapshot.CPUs[index].Cores, jsonTemperatureReading{
			Core:        reading.Core,
			Temperature: reading.Celsius,
		})
	}

	encoder := json.NewEncoder(writer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(snapshot); err != nil {
		return fmt.Errorf("encode temperature snapshot: %w", err)
	}
	return nil
}
