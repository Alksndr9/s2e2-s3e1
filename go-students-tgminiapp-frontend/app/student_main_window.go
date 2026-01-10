package app

import (
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func (a *App) ShowStudentMainWindow() {
	window := a.FyneApp.NewWindow("Расписание")
	button := widget.NewButton("Студент", func() {})

	window.SetContent(
		container.New(
			layout.NewVBoxLayout(),
			button,
		),
	)
	window.Show()
}
