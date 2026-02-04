package main

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func updateClock(clock *widget.Label) {
	formatted := time.Now().Format("Time: 03:04:05")
	clock.SetText(formatted)
}

func main() {
	a := app.New()
	w := a.NewWindow("Clock")

	clock := widget.NewLabel("HH:MM:SS")
	updateClock(clock)

	w.SetContent(container.NewVBox(clock))

	go func() {
		for range time.Tick(time.Second) {
			fyne.Do(
				func() {
					updateClock(clock)
				})
		}
	}()

	w.ShowAndRun()
}
