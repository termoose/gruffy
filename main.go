package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/nathany/bobblehat/sense/screen"
	"github.com/nathany/bobblehat/sense/stick"
)

var mu sync.Mutex
var duration = 3*time.Hour + 15*time.Minute

func buttonTask() {
    input, err := stick.Open("/dev/input/event2")

	if err != nil {
		panic(err)
	}

	for {
		select {
		case e := <-input.Events:
			duration = 0 * time.Second
			fmt.Printf("stick pressed!| %d\n", e.Code)
		}
	}
}

func main() {
	fb := screen.NewFrameBuffer()
	go buttonTask()

	for {
		screen.Clear()
		Clear(fb)

		DrawTime(fb, duration)
		screen.Draw(fb)

		duration += 1 * time.Minute

		time.Sleep(1 * time.Second)
	}

}
