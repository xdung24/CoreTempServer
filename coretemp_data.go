package main

import (
	"fmt"
	"math"
)

type sharedDataEx struct {
	Load           [256]uint32
	TjMax          [128]uint32
	CoreCount      uint32
	CPUCount       uint32
	Temp           [256]float32
	VID            float32
	CPUSpeed       float32
	FSBSpeed       float32
	Multiplier     float32
	CPUName        [100]byte
	Fahrenheit     uint8
	DeltaToTjMax   uint8
	TDPSupported   uint8
	PowerSupported uint8
	StructVersion  uint32
	TDP            [128]uint32
	Power          [128]float32
	Multipliers    [256]float32
}

type coreTemperature struct {
	CPU     int
	Core    int
	Celsius float64
}

func temperaturesFromData(data sharedDataEx) ([]coreTemperature, error) {
	if data.StructVersion == 0 {
		return nil, fmt.Errorf("shared memory has no valid structure version")
	}
	if data.CPUCount == 0 || data.CPUCount > uint32(len(data.TjMax)) {
		return nil, fmt.Errorf("invalid CPU count %d", data.CPUCount)
	}
	if data.CoreCount == 0 {
		return nil, fmt.Errorf("invalid core count %d", data.CoreCount)
	}

	total := uint64(data.CPUCount) * uint64(data.CoreCount)
	if total > uint64(len(data.Temp)) {
		return nil, fmt.Errorf("reported core count %d exceeds SDK capacity", total)
	}

	readings := make([]coreTemperature, 0, int(total))
	for cpu := 0; cpu < int(data.CPUCount); cpu++ {
		for core := 0; core < int(data.CoreCount); core++ {
			index := cpu*int(data.CoreCount) + core
			value := float64(data.Temp[index])
			if data.DeltaToTjMax != 0 {
				if data.TjMax[cpu] == 0 {
					return nil, fmt.Errorf("missing TjMax for CPU %d", cpu)
				}
				value = float64(data.TjMax[cpu]) - value
			}
			if data.Fahrenheit != 0 {
				value = (value - 32) * 5 / 9
			}
			if math.IsNaN(value) || math.IsInf(value, 0) {
				return nil, fmt.Errorf("invalid temperature for CPU %d core %d", cpu, core)
			}
			readings = append(readings, coreTemperature{
				CPU:     cpu,
				Core:    core,
				Celsius: value,
			})
		}
	}
	return readings, nil
}

func maximumTemperature(readings []coreTemperature) float64 {
	maximum := math.Inf(-1)
	for _, reading := range readings {
		if reading.Celsius > maximum {
			maximum = reading.Celsius
		}
	}
	return maximum
}
