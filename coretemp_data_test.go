package main

import (
	"math"
	"testing"
	"time"
	"unsafe"
)

func TestSharedDataExLayout(t *testing.T) {
	var data sharedDataEx
	if got := unsafe.Sizeof(data); got != 4740 {
		t.Fatalf("sharedDataEx size = %d, want 4740", got)
	}
	if got := unsafe.Offsetof(data.StructVersion); got != 2688 {
		t.Fatalf("StructVersion offset = %d, want 2688", got)
	}
}

func TestTemperaturesFromDataConvertsDistanceAndFahrenheit(t *testing.T) {
	data := sharedDataEx{
		CPUCount:      1,
		CoreCount:     2,
		StructVersion: 2,
		TjMax:         [128]uint32{100},
		Temp:          [256]float32{20, 10},
		DeltaToTjMax:  1,
		Fahrenheit:    1,
	}

	readings, err := temperaturesFromData(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(readings) != 2 {
		t.Fatalf("got %d readings, want 2", len(readings))
	}
	if got := readings[0].Celsius; math.Abs(got-26.666667) > 0.001 {
		t.Errorf("first temperature = %.6fC, want 26.666667C", got)
	}
	if got := readings[1].Celsius; math.Abs(got-32.222222) > 0.001 {
		t.Errorf("second temperature = %.6fC, want 32.222222C", got)
	}
}

func TestAlertTrackerHysteresisAndRetry(t *testing.T) {
	var tracker alertTracker
	now := time.Unix(100, 0)

	if !tracker.shouldNotify(81, 80, 5, now) {
		t.Fatal("expected alert at threshold crossing")
	}
	tracker.markSent()
	if tracker.shouldNotify(82, 80, 5, now.Add(time.Minute)) {
		t.Fatal("did not expect repeat alert while still hot")
	}
	if tracker.shouldNotify(74, 80, 5, now.Add(2*time.Minute)) {
		t.Fatal("did not expect alert while cooling")
	}
	if !tracker.shouldNotify(81, 80, 5, now.Add(3*time.Minute)) {
		t.Fatal("expected new alert after cooling below threshold minus hysteresis and crossing again")
	}

	var retryTracker alertTracker
	if !retryTracker.shouldNotify(85, 80, 5, now) {
		t.Fatal("expected initial alert attempt")
	}
	if retryTracker.shouldNotify(85, 80, 5, now.Add(notifyRetryDelay-time.Second)) {
		t.Fatal("retry happened too early")
	}
	if !retryTracker.shouldNotify(85, 80, 5, now.Add(notifyRetryDelay)) {
		t.Fatal("expected retry after retry delay")
	}
}
