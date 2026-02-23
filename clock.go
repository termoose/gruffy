package main

import (
	"time"

	"github.com/nathany/bobblehat/sense/screen"
	"github.com/nathany/bobblehat/sense/screen/color"
)

// Each glyph is 3 columns wide × 5 rows tall.
// Stored as [5]rows of [3]bool columns (row-major).
var font3x5 = [10][5][3]bool{
	// 0
	{
		{true, true, true},
		{true, false, true},
		{true, false, true},
		{true, false, true},
		{true, true, true},
	},
	// 1
	{
		{false, true, false},
		{true, true, false},
		{false, true, false},
		{false, true, false},
		{true, true, true},
	},
	// 2
	{
		{true, true, true},
		{false, false, true},
		{true, true, true},
		{true, false, false},
		{true, true, true},
	},
	// 3
	{
		{true, true, true},
		{false, false, true},
		{true, true, true},
		{false, false, true},
		{true, true, true},
	},
	// 4
	{
		{true, false, true},
		{true, false, true},
		{true, true, true},
		{false, false, true},
		{false, false, true},
	},
	// 5
	{
		{true, true, true},
		{true, false, false},
		{true, true, true},
		{false, false, true},
		{true, true, true},
	},
	// 6
	{
		{true, true, true},
		{true, false, false},
		{true, true, true},
		{true, false, true},
		{true, true, true},
	},
	// 7
	{
		{true, true, true},
		{false, false, true},
		{false, false, true},
		{false, true, false},
		{false, true, false},
	},
	// 8
	{
		{true, true, true},
		{true, false, true},
		{true, true, true},
		{true, false, true},
		{true, true, true},
	},
	// 9
	{
		{true, true, true},
		{true, false, true},
		{true, true, true},
		{false, false, true},
		{true, true, true},
	},
}

// drawDigit renders a single 3×5 digit glyph onto the framebuffer at the
// given (originX, originY) position in the specified color. Pixels that
// fall outside the 0–7 range are silently clipped.
func drawDigit(fb *screen.FrameBuffer, digit int, originX, originY int, c color.Color) {
	if digit < 0 || digit > 9 {
		return
	}
	glyph := font3x5[digit]
	for row := range 5 {
		for col := range 3 {
			if glyph[row][col] {
				x := originX + col
				y := originY + row
				if x >= 0 && x < 8 && y >= 0 && y < 8 {
					fb.SetPixel(x, y, c)
				}
			}
		}
	}
}

// DrawTime renders an elapsed duration onto the 8×8 LED framebuffer.
//
// Layout:
//
//	Row 0        — hour pips: one lit pixel per elapsed hour, filled
//	               from the right (x=7 first, then x=6, …). Up to 8
//	               hours can be shown.
//	Row 1        — empty gap between the hour bar and the digits.
//	Rows 2-6     — two minute digits (3×5 font), nicely spaced:
//	               M_tens @ x=1  (cols 1-3)
//	               M_ones @ x=5  (cols 5-7)
//	Row 7        — empty bottom margin.
//
// Each element has its own colour so the display is easy to read at a
// glance.
func DrawTime(fb *screen.FrameBuffer, d time.Duration) {
	totalMinutes := int(d.Minutes())
	hours := totalMinutes / 60
	minutes := totalMinutes % 60

	mTens := minutes / 10
	mOnes := minutes % 10

	// Colours
	colMinTens := color.New(0, 180, 255) // cyan
	colMinOnes := color.New(0, 255, 100) // green

	// Row 0: one pip per hour, right-to-left, up to 8.
	// Colour grades from green (fresh) → yellow → orange → red (stale).
	pips := min(hours, 8)
	for i := range pips {
		r := uint8(i * 255 / 7)
		g := uint8(255 - i*255/7)
		fb.SetPixel(7-i, 0, color.New(r, g, 0))
	}

	// Rows 2-6: two minute digits with a 1-column gap in between.
	yOff := 2
	drawDigit(fb, mTens, 1, yOff, colMinTens)
	drawDigit(fb, mOnes, 5, yOff, colMinOnes)
}

func Clear(fb *screen.FrameBuffer) {
	for x := range 8 {
		for y := range 8 {
			fb.SetPixel(x, y, color.New(0, 0, 0))
		}
	}
}
