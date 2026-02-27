package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/nathany/bobblehat/sense/screen"
	"github.com/nathany/bobblehat/sense/screen/color"
	"github.com/nathany/bobblehat/sense/stick"
)

// duration tracks elapsed time since the last coffee-ready notification.
var (
	duration   = 0*time.Hour + 0*time.Minute
	durationMu sync.Mutex
)

// pressState is the button interaction state machine.
type pressState int

const (
	stateNormal     pressState = iota // idle; button starts confirm flow
	stateConfirming                   // waiting for second press within 5 s
	stateCooldown                     // post-trigger; ignore presses for 5 min
)

var (
	stateMu        sync.Mutex
	currentState   = stateNormal
	confirmExpiry  time.Time
	cooldownExpiry time.Time
)

// findJoystick opens each /dev/input/event* device and returns the first one
// whose name contains "Raspberry".
func findJoystick() (*stick.Device, error) {
	paths, err := filepath.Glob("/dev/input/event*")
	if err != nil {
		return nil, err
	}
	for _, path := range paths {
		d, err := stick.Open(path)
		if err != nil {
			continue
		}
		if strings.Contains(d.Name(), "Raspberry") {
			return d, nil
		}
	}
	return nil, fmt.Errorf("no Raspberry joystick found in /dev/input/event*")
}

func buttonTask() {
	input, err := findJoystick()
	if err != nil {
		panic(err)
	}

	for range input.Events {
		stateMu.Lock()
		switch currentState {
		case stateNormal:
			currentState = stateConfirming
			confirmExpiry = time.Now().Add(5 * time.Second)

		case stateConfirming:
			if time.Now().Before(confirmExpiry) {
				// Confirmed — fire and enter cooldown.
				currentState = stateCooldown
				cooldownExpiry = time.Now().Add(5 * time.Minute)
				stateMu.Unlock()

				durationMu.Lock()
				duration = 0
				durationMu.Unlock()

				notifyWebhooks()
				continue
			}
			// Confirmation window expired; treat this as a fresh first press.
			confirmExpiry = time.Now().Add(5 * time.Second)

		case stateCooldown:
			// Ignore presses during cooldown.
		}
		stateMu.Unlock()
	}
}

func main() {
	fb := screen.NewFrameBuffer()
	go startWebServer()
	go buttonTask()

	lastTick := time.Now().Add(-time.Second)
	scanPixel := 0

	for {
		start := time.Now()

		// Full redraw once per real second.
		secondTicked := start.Sub(lastTick) >= time.Second
		if secondTicked {
			durationMu.Lock()
			duration += time.Second
			durationMu.Unlock()
			lastTick = lastTick.Add(time.Second)
		}

		// Advance state machine timeouts.
		stateMu.Lock()
		switch currentState {
		case stateConfirming:
			if start.After(confirmExpiry) {
				currentState = stateNormal
			}
		case stateCooldown:
			if start.After(cooldownExpiry) {
				currentState = stateNormal
			}
		}
		state := currentState
		stateMu.Unlock()

		if secondTicked {
			screen.Clear()
			Clear(fb)

			durationMu.Lock()
			d := duration
			durationMu.Unlock()

			switch state {
			case stateConfirming:
				DrawConfirm(fb)
			default:
				DrawTime(fb, d)
			}
		}

		// Row 7: advance one pixel per frame, cycling rainbow colours.
		fb.SetPixel((scanPixel+7)%8, 7, color.New(0, 0, 0)) // erase previous
		fb.SetPixel(scanPixel, 7, rainbowColor(scanPixel))
		scanPixel = (scanPixel + 1) % 8

		screen.Draw(fb)

		timeItTook := time.Since(start)
		time.Sleep(125*time.Millisecond - timeItTook)
	}
}
