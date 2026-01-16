package app

import (
	"fmt"
	"image/color"
	"s2e2-s3e1/go-students-tgminiapp-frontend/internal/domain"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// Главное окно студента
func (a *App) ShowStudentMainWindow() {
	window := a.FyneApp.NewWindow("Расписание студента")
	window.Resize(fyne.NewSize(1700, 1000))

	scheduleButton := widget.NewButton("Моё расписание", func() {
		window.Close()
		a.ShowStudentScheduleWindow("", "")
	})

	content := container.NewBorder(
		nil,
		nil,
		nil,
		nil,
		container.NewVBox(
			scheduleButton,
		),
	)

	window.SetContent(content)
	window.Show()
}

// Окно расписания студента
func (a *App) ShowStudentScheduleWindow(week, semester string) {
	window := a.FyneApp.NewWindow("Моё расписание")
	window.Resize(fyne.NewSize(1700, 1000))

	backButton := widget.NewButton("←", func() {
		window.Close()
		a.ShowStudentMainWindow()
	})

	weekEntry := widget.NewSelectEntry([]string{"Нечётная", "Чётная"})
	semesterEntry := widget.NewSelectEntry([]string{"Осенний", "Весенний"})

	searchButton := widget.NewButton("🔍", func() {
		window.Close()
		a.ShowStudentScheduleWindow(weekEntry.Text, semesterEntry.Text)
	})
	searchButton.Importance = widget.SuccessImportance

	// Получаем расписание группы текущего студента
	var scheduleItems []domain.ScheduleItem
	var err error
	if week != "" && semester != "" && a.currentUser != nil && a.currentUser.GroupID != nil {
		scheduleItems, err = a.scheduleItemService.GetScheduleByGroup(*a.currentUser.GroupID, week, semester)
		if err != nil {
			fmt.Println(err)
		}
	}

	// Создаём матрицу для хранения элементов расписания (8 временных слотов x 6 дней)
	itemsMatrix := make([][]*domain.ScheduleItem, 8)
	for i := range itemsMatrix {
		itemsMatrix[i] = make([]*domain.ScheduleItem, 6)
	}

	// Заполняем матрицу
	for i := range scheduleItems {
		item := &scheduleItems[i]
		// Маппинг start_time на индекс временного слота
		var timeSlotIndex int
		switch item.StartTime {
		case "8:00":
			timeSlotIndex = 0
		case "9:40":
			timeSlotIndex = 1
		case "11:20":
			timeSlotIndex = 2
		case "13:30":
			timeSlotIndex = 3
		case "15:10":
			timeSlotIndex = 4
		case "16:50":
			timeSlotIndex = 5
		case "18:25":
			timeSlotIndex = 6
		case "20:00":
			timeSlotIndex = 7
		}
		dayIndex := item.DayOfWeek - 1
		if dayIndex >= 0 && dayIndex < 6 && timeSlotIndex >= 0 && timeSlotIndex < 8 {
			itemsMatrix[timeSlotIndex][dayIndex] = item
		}
	}

	list := widget.NewTable(
		func() (int, int) {
			return 9, 7 // 9 строк (заголовок + 8 временных слотов), 7 столбцов (время + 6 дней)
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("---")
		},
		func(i widget.TableCellID, o fyne.CanvasObject) {
			label := o.(*widget.Label)

			// Заголовки
			if i.Row == 0 {
				switch i.Col {
				case 0:
					label.SetText("Время")
					label.TextStyle = fyne.TextStyle{Bold: true}
				case 1:
					label.SetText("Пн")
					label.TextStyle = fyne.TextStyle{Bold: true}
				case 2:
					label.SetText("Вт")
					label.TextStyle = fyne.TextStyle{Bold: true}
				case 3:
					label.SetText("Ср")
					label.TextStyle = fyne.TextStyle{Bold: true}
				case 4:
					label.SetText("Чт")
					label.TextStyle = fyne.TextStyle{Bold: true}
				case 5:
					label.SetText("Пт")
					label.TextStyle = fyne.TextStyle{Bold: true}
				case 6:
					label.SetText("Сб")
					label.TextStyle = fyne.TextStyle{Bold: true}
				}
				return
			}

			// Данные расписания
			timeSlot := i.Row - 1
			var timeText string
			switch timeSlot {
			case 0:
				timeText = "8:00 - 9:30"
			case 1:
				timeText = "9:40 - 11:10"
			case 2:
				timeText = "11:20 - 12:50"
			case 3:
				timeText = "13:30 - 15:00"
			case 4:
				timeText = "15:10 - 16:40"
			case 5:
				timeText = "16:50 - 18:20"
			case 6:
				timeText = "18:25 - 19:55"
			case 7:
				timeText = "20:00 - 21:30"
			}

			if i.Col == 0 {
				label.SetText(timeText)
				label.TextStyle = fyne.TextStyle{Bold: true}
			} else {
				dayIndex := i.Col - 1
				if timeSlot >= 0 && timeSlot < 8 && dayIndex >= 0 && dayIndex < 6 {
					item := itemsMatrix[timeSlot][dayIndex]
					if item != nil {
						// Показываем только предмет
						subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
						if err != nil {
							label.SetText("—")
						} else {
							label.SetText(subject.Name)
						}
					} else {
						label.SetText("")
					}
				} else {
					label.SetText("")
				}
			}
		})

	// Обработчик клика по ячейке (для просмотра деталей)
	list.OnSelected = func(id widget.TableCellID) {
		if id.Row == 0 || id.Col == 0 {
			return
		}
		timeSlot := id.Row - 1
		dayIndex := id.Col - 1
		if timeSlot >= 0 && timeSlot < 8 && dayIndex >= 0 && dayIndex < 6 {
			item := itemsMatrix[timeSlot][dayIndex]
			if item != nil {
				a.ShowStudentScheduleItemDetails(window, item, week, semester)
			}
		}
	}

	list.SetColumnWidth(0, 150)
	list.SetColumnWidth(1, 250)
	list.SetColumnWidth(2, 250)
	list.SetColumnWidth(3, 250)
	list.SetColumnWidth(4, 250)
	list.SetColumnWidth(5, 250)
	list.SetColumnWidth(6, 250)

	content := container.NewBorder(
		container.NewBorder(
			nil,
			nil,
			container.New(
				layout.NewAdaptiveGridLayout(2),
				backButton,
			),
			container.New(
				layout.NewAdaptiveGridLayout(2),
				searchButton,
			),
			container.New(
				layout.NewAdaptiveGridLayout(6),
				canvas.NewText("Неделя", color.Black),
				weekEntry,
				canvas.NewText("Семестр", color.Black),
				semesterEntry,
				canvas.NewText(fmt.Sprintf("Неделя: %s | Семестр: %s", week, semester), color.Black),
			)),
		nil,
		nil,
		nil,
		list,
	)

	window.SetContent(content)
	window.Show()
}

// Окно с деталями элемента расписания
func (a *App) ShowStudentScheduleItemDetails(parentWindow fyne.Window, item *domain.ScheduleItem, week, semester string) {
	subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
	if err != nil {
		fmt.Println(err)
		return
	}

	teacher, err := a.userService.GetUserByID(item.TeacherID)
	if err != nil {
		fmt.Println(err)
		return
	}

	dayName := ""
	switch item.DayOfWeek {
	case 1:
		dayName = "Понедельник"
	case 2:
		dayName = "Вторник"
	case 3:
		dayName = "Среда"
	case 4:
		dayName = "Четверг"
	case 5:
		dayName = "Пятница"
	case 6:
		dayName = "Суббота"
	}

	info := fmt.Sprintf("Предмет: %s\nПреподаватель: %s\nДень: %s\nВремя: %s - %s\nАудитория: %s",
		subject.Name,
		teacher.Username,
		dayName,
		item.StartTime,
		item.EndTime,
		item.Room,
	)

	dialog := widget.NewLabel(info)
	dialog.Wrapping = fyne.TextWrapWord

	content := container.NewVBox(
		dialog,
		widget.NewButton("Закрыть", func() {}),
	)

	window := a.FyneApp.NewWindow("Детали занятия")
	window.SetContent(content)
	window.Resize(fyne.NewSize(400, 300))
	window.Show()
}
