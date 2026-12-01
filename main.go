//go:build windows

package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const notifyRetryDelay = 30 * time.Second

type alertTracker struct {
	active      bool
	pending     bool
	lastAttempt time.Time
}

func (tracker *alertTracker) shouldNotify(maximum, threshold, hysteresis float64, now time.Time) bool {
	if tracker.active && maximum <= threshold-hysteresis {
		*tracker = alertTracker{}
	} else if !tracker.active && maximum >= threshold {
		tracker.active = true
		tracker.pending = true
	}

	if !tracker.pending || (!tracker.lastAttempt.IsZero() && now.Sub(tracker.lastAttempt) < notifyRetryDelay) {
		return false
	}
	tracker.lastAttempt = now
	return true
}

func (tracker *alertTracker) markSent() {
	tracker.pending = false
}

func main() {
	threshold := flag.Float64("threshold", 70, "alert threshold in degrees Celsius")
	hysteresis := flag.Float64("hysteresis", 5, "degrees below threshold required to re-arm alerts")
	interval := flag.Duration("interval", time.Second, "temperature polling interval")
	outputFormat := flag.String("format", "text", "temperature output format: text or json")
	notifyMode := flag.String("notify-mode", "relay", "notification delivery: relay, telegram, or log")
	notifyAddress := flag.String("notify-address", defaultNotifyAddress, "rdpwatcher notification relay address; empty disables relaying")
	flag.Parse()

	if math.IsNaN(*threshold) || math.IsInf(*threshold, 0) {
		log.Fatal("threshold must be a finite number")
	}
	if math.IsNaN(*hysteresis) || math.IsInf(*hysteresis, 0) || *hysteresis < 0 {
		log.Fatal("hysteresis must be a finite, non-negative number")
	}
	if *interval <= 0 {
		log.Fatal("interval must be greater than zero")
	}
	if *outputFormat != "text" && *outputFormat != "json" {
		log.Fatal("format must be either text or json")
	}

	var sendNotification func(string) error
	switch *notifyMode {
	case "relay":
		address, err := normalizeNotifyAddress(*notifyAddress)
		if err != nil {
			log.Fatal(err)
		}
		relay, err := newNotifyRelay(address)
		if err != nil {
			log.Fatalf("connect to rdpwatcher notify server: %v", err)
		}
		if relay != nil {
			defer func() {
				if err := relay.Close(); err != nil {
					log.Printf("close notification relay: %v", err)
				}
			}()
			sendNotification = relay.Send
			log.Printf("Using rdpwatcher notification relay at %s", address)
		}
	case "telegram":
		sender, err := newTelegramSender(os.Getenv("TELEGRAM_BOT_TOKEN"), os.Getenv("TELEGRAM_CHAT_ID"))
		if err != nil {
			log.Fatal(err)
		}
		sendNotification = sender.Send
		log.Print("Using direct Telegram delivery")
	case "log":
	default:
		log.Fatal("notify-mode must be relay, telegram, or log")
	}
	if sendNotification == nil {
		log.Print("Notification delivery is disabled; threshold events will be logged locally")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	tracker := alertTracker{}
	reportedUnavailable := false
	for {
		data, err := readSharedData()
		if err == nil {
			readings, readErr := temperaturesFromData(data)
			if readErr != nil {
				err = readErr
			} else {
				if reportedUnavailable {
					log.Print("Core Temp shared memory is available again")
					reportedUnavailable = false
				}
				maximum := maximumTemperature(readings)
				now := time.Now()
				if *outputFormat == "json" {
					if err := writeJSONSnapshot(os.Stdout, now, maximum, readings); err != nil {
						log.Fatalf("write JSON temperature output: %v", err)
					}
				} else {
					log.Printf("%s (maximum %.1fC)", formatReadings(readings), maximum)
				}

				if tracker.shouldNotify(maximum, *threshold, *hysteresis, now) {
					message := fmt.Sprintf(
						"Core Temp alert: maximum CPU core temperature is %.1fC (threshold %.1fC).\n%s",
						maximum, *threshold, formatReadings(readings),
					)
					if sendNotification == nil {
						log.Print(message)
						tracker.markSent()
					} else if err := sendNotification(message); err != nil {
						log.Printf("%v; will retry in %s while temperature remains high", err, notifyRetryDelay)
					} else {
						log.Print("Notification sent")
						tracker.markSent()
					}
				}
			}
		}
		if err != nil && !reportedUnavailable {
			log.Printf("Core Temp data unavailable: %v", err)
			reportedUnavailable = true
		}

		timer := time.NewTimer(*interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			log.Print("stopped")
			return
		case <-timer.C:
		}
	}
}

func formatReadings(readings []coreTemperature) string {
	var output bytes.Buffer
	for i, reading := range readings {
		if i > 0 {
			output.WriteString("  ")
		}
		fmt.Fprintf(&output, "CPU%d Core%d=%.1fC", reading.CPU, reading.Core, reading.Celsius)
	}
	return output.String()
}
