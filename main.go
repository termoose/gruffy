package main

import (
	"fmt"
	"time"

	"github.com/nathany/bobblehat/sense/screen"
	"github.com/nathany/bobblehat/sense/stick"
)

var duration = 3*time.Hour + 15*time.Minute

func buttonTask() {
	input, err := stick.Open("/dev/input/event2")

	if err != nil {
		panic(err)
	}

	for e := range input.Events {
		duration = 0 * time.Second
		fmt.Printf("stick pressed!| %d\n", e.Code)
		notifyWebhooks()
	}
}

func main() {
	fb := screen.NewFrameBuffer()
	go startWebServer()
	go buttonTask()

	for {
		start := time.Now()
		screen.Clear()
		Clear(fb)

		DrawTime(fb, duration)
		screen.Draw(fb)

		duration += 1 * time.Minute

		timeItTook := time.Since(start)
		time.Sleep(1*time.Second - timeItTook)
	}

}
