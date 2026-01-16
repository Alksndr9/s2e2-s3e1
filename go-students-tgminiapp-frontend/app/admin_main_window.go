package app

import (
	"fmt"
	"image/color"
	"os"
	"s2e2-s3e1/go-students-tgminiapp-frontend/internal/domain"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/validation"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

const (
	EmailRegex    = `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	PasswordRegex = `^.{12,}$`
	FIORegex      = `[a-яА-ЯЁё]+\s+[a-яА-ЯЁё]+\s+[a-яА-ЯЁё]+`
	PhoneRegex    = `^(?:\+7|8)?9(?:\d{9})$`
	CodeRegex     = `^\d{1,5}$`
)

func DeleteButton(text string, delFunc func()) *widget.Button {
	delButton := widget.NewButton(text, func() {
		delFunc()
	})
	delButton.Importance = widget.DangerImportance

	return delButton
}

func ShowConfirmDialog(window fyne.Window, message string, onConfirm func()) {
	dialog.ShowConfirm(
		"Подтверждение удаления",
		message,
		func(confirmed bool) {
			if confirmed {
				onConfirm()
			}
		},
		window,
	)
}

// Главное окно админа
func (a *App) ShowAdminMainWindow() {
	window := a.FyneApp.NewWindow("Расписание")
	window.Resize(fyne.NewSize(1700, 1000))

	usersButton := widget.NewButton("Пользователи", func() {
		window.Close()
		a.ShowAdminUsersWindow(1, "", "", nil, nil, nil, nil)
	})

	groupsButton := widget.NewButton("Группы", func() {
		window.Close()
		a.ShowAdminGroupsWindow()
	})

	subjectButton := widget.NewButton("Дисциплины", func() {
		window.Close()
		a.ShowSubjectsWindow()
	})

	scheduleItemButton := widget.NewButton("Расписание", func() {
		window.Close()
		a.ShowScheduleItemGroupsWindow(&domain.Group{
			ID:   0,
			Code: "",
		}, "", "")
	})

	importDataButton := widget.NewButton("Импорт данных", func() {
		window.Close()
		a.ShowImportDataWindow()
	})
	importDataButton.Importance = widget.HighImportance

	content := container.NewBorder(
		nil, // Верхний элемент
		nil, // Нижний элемент
		nil, // Левый элемент
		nil, // Правый элемент
		container.NewVBox(
			usersButton,
			subjectButton,
			groupsButton,
			scheduleItemButton,
			importDataButton,
		),
	)

	window.SetContent(content)
	window.Show()
}

func (a *App) ShowImportDataWindow() {
	window := a.FyneApp.NewWindow("Импорт данных")
	window.Resize(fyne.NewSize(1700, 1000))
	backButtont := widget.NewButton("←", func() {
		window.Close()
		a.ShowAdminMainWindow()
	})

	groupsImportButton := widget.NewButton("Импорт групп из JSON", func() {
		dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil || reader == nil {
				return
			}
			defer reader.Close()

			data, err := os.ReadFile(reader.URI().Path())
			if err != nil {
				dialog.ShowError(err, window)
				return
			}

			if err := a.groupsService.ParseGroupsFromJSON(string(data)); err != nil {
				dialog.ShowError(err, window)
			} else {
				dialog.ShowInformation("Успех", "Импорт завершён успешно", window)
				window.Close()
				a.ShowImportDataWindow()
			}
		}, window)
	})

	usersImportButton := widget.NewButton("Импорт пользователей из JSON", func() {
		dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil || reader == nil {
				return
			}
			defer reader.Close()
			data, err := os.ReadFile(reader.URI().Path())
			if err != nil {
				dialog.ShowError(err, window)
				return
			}
			if err := a.userService.ParseUsersFromJSON(string(data)); err != nil {
				dialog.ShowError(err, window)
			} else {
				dialog.ShowInformation("Успех", "Импорт завершён успешно", window)
				window.Close()
				a.ShowImportDataWindow()
			}
		}, window)
	})

	subjectsImportButton := widget.NewButton("Импорт предметов из JSON", func() {
		dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil || reader == nil {
				return
			}
			defer reader.Close()
			data, err := os.ReadFile(reader.URI().Path())
			if err != nil {
				dialog.ShowError(err, window)
				return
			}
			if err := a.subjectService.ParseSubjectsFromJSON(string(data)); err != nil {
				dialog.ShowError(err, window)
			} else {
				dialog.ShowInformation("Успех", "Импорт завершён успешно", window)
				window.Close()
				a.ShowImportDataWindow()
			}
		}, window)
	})

	scheduleImportButton := widget.NewButton("Импорт расписания из JSON", func() {
		dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil || reader == nil {
				return
			}
			defer reader.Close()
			data, err := os.ReadFile(reader.URI().Path())

			if err != nil {
				dialog.ShowError(err, window)
				return
			}
			if err := a.scheduleItemService.ParseScheduleItemsFromJSON(string(data)); err != nil {
				dialog.ShowError(err, window)
			} else {
				dialog.ShowInformation("Успех", "Импорт завершён успешно", window)
				window.Close()
				a.ShowImportDataWindow()
			}
		}, window)
	})

	content := container.NewBorder(
		container.NewBorder(
			nil,
			nil,
			container.New(
				layout.NewAdaptiveGridLayout(2),
				backButtont,
			),
			container.New(
				layout.NewAdaptiveGridLayout(2),
			),
			container.New(
				layout.NewAdaptiveGridLayout(8),
			)), // Верхний элемент
		nil, // Нижний элемент
		nil, // Левый элемент
		nil, // Правый элемент
		container.NewVBox(
			groupsImportButton,
			usersImportButton,
			subjectsImportButton,
			scheduleImportButton,
		),
	)
	window.SetContent(content)
	window.Show()
}

// Окно отдельной группы
func (a *App) ShowAdminGroupWindow(group domain.Group) {
	window := a.FyneApp.NewWindow(fmt.Sprintf("Группа №%s", group.Code))
	window.Resize(fyne.NewSize(1700, 1000))
	backButtont := widget.NewButton("←", func() {
		window.Close()
		a.ShowAdminGroupsWindow()
	})

	updateButton := widget.NewButton("Изменить код группы", func() {
		codeEntry := widget.NewEntry()

		form := dialog.NewForm(
			"Изменить код группы",
			"",
			"",
			[]*widget.FormItem{
				widget.NewFormItem("Код", codeEntry),
			},
			func(b bool) {
				if b {
					err := a.groupsService.Update(group.ID, codeEntry.Text)
					if err != nil {
						fmt.Println(err)
					}

					newGroup, err := a.groupsService.GetGroupByCode(codeEntry.Text)
					if err != nil {
						fmt.Println(err)
					}

					window.Close()
					a.ShowAdminGroupWindow(*newGroup)
				}

			},
			window,
		)
		form.Show()
		form.Resize(fyne.NewSize(500, 300))
	})

	addButton := widget.NewButton("+", func() {
		students, err := a.userService.GetStudentsWithoutGroup()
		if err != nil {
			fmt.Println(err)
		}
		emails := []string{}
		for _, stud := range students {
			emails = append(emails, stud.Email)
		}
		studentEntry := widget.NewSelectEntry(emails)

		form := dialog.NewForm(
			"Добавить пользователя в группу",
			"",
			"",
			[]*widget.FormItem{
				widget.NewFormItem("Почта", studentEntry),
			},
			func(b bool) {
				if b {
					user, err := a.userService.GetUserByEmail(studentEntry.Text)
					if err != nil {
						fmt.Println(err)
					}
					user.GroupID = &group.ID
					a.userService.UpdateUser(user.ID, user)
					window.Close()
					a.ShowAdminGroupWindow(group)
				}

			},
			window,
		)
		form.Show()
		form.Resize(fyne.NewSize(500, 300))

	})
	addButton.Importance = widget.HighImportance

	data, err := a.userService.GetStudentsByGroup(group.Code)
	if err != nil {
		fmt.Println(err)
	}

	list := widget.NewTable(
		func() (int, int) {
			return len(data) + 1, 5
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("wide content")
		},
		func(i widget.TableCellID, o fyne.CanvasObject) {
			label := o.(*widget.Label)

			if i.Row == 0 {
				label.TextStyle = fyne.TextStyle{Bold: true}
				switch i.Col {
				case 0:
					label.SetText("")
				case 1:
					label.SetText("ID")
				case 2:
					label.SetText("ФИО")
				case 3:
					label.SetText("Почта")
				case 4:
					label.SetText("Номер телефона")
				}

			} else {
				user := data[i.Row-1]

				switch i.Col {
				case 0:
					label.SetText(fmt.Sprint(i.Row))
				case 1:
					label.SetText(fmt.Sprint(user.ID))
				case 2:
					label.SetText(user.Username)
				case 3:
					label.SetText(user.Email)
				case 4:
					label.SetText(user.PhoneNumber)
				}
			}

		})

	list.OnSelected = func(id widget.TableCellID) {
		if id.Row != 0 {
			user, err := a.userService.GetUserByID(data[id.Row-1].ID)
			if err != nil {
				return
			}
			groups, err := a.groupsService.GetAllGroups()
			if err != nil {
				return
			}
			codes := []string{}
			for _, group := range groups {
				codes = append(codes, group.Code)
			}

			if id.Col == 2 {
				form := dialog.NewForm(
					user.Username,
					"Удалить пользователя из группы",
					"",
					[]*widget.FormItem{
						widget.NewFormItem("ФИО", widget.NewLabel(user.Username)),
						widget.NewFormItem("Почта", widget.NewLabel(user.Email)),
						widget.NewFormItem("Номер телефона", widget.NewLabel(user.PhoneNumber)),
					},
					func(b bool) {
						ShowConfirmDialog(window, "Вы уверены, что хотите удалить этот объект?", func() {
							user.GroupID = nil
							a.userService.UpdateUser(user.ID, user)
							window.Close()
							a.ShowAdminGroupWindow(group)
						})
					},
					window,
				)
				form.Show()
				form.Resize(fyne.NewSize(500, 300))

			}
		}
	}
	list.SetColumnWidth(0, 50)
	list.SetColumnWidth(2, 300)
	list.SetColumnWidth(3, 300)

	content := container.NewBorder(
		container.NewBorder(
			nil,
			nil,
			container.New(
				layout.NewAdaptiveGridLayout(2),
				backButtont,
				addButton,
				updateButton,
			),
			container.New(
				layout.NewAdaptiveGridLayout(2),
			),
			container.New(
				layout.NewAdaptiveGridLayout(8),
			)), // Верхний элемент
		nil, // Нижний элемент
		nil, // Левый элемент
		nil, // Правый элемент
		list,
	)
	window.SetContent(content)
	window.Show()
}

// Окно всех групп
func (a App) ShowAdminGroupsWindow() {
	window := a.FyneApp.NewWindow("Группы")
	window.Resize(fyne.NewSize(1700, 1000))

	backButtont := widget.NewButton("←", func() {
		window.Close()
		a.ShowAdminMainWindow()
	})

	addButton := widget.NewButton("+", func() {
		CodeValidator := validation.NewRegexp(CodeRegex, "Некорректный код группы")
		GroupCodeEntry := widget.NewEntry()
		GroupCodeEntry.Validator = CodeValidator

		form := dialog.NewForm(
			"Создание новой группы",
			"",
			"",
			[]*widget.FormItem{
				widget.NewFormItem("Код группы", GroupCodeEntry),
			},
			func(b bool) {
				if b {
					err := a.groupsService.SaveGroup(GroupCodeEntry.Text)
					if err != nil {
						return
					}
					window.Close()
					a.ShowAdminGroupsWindow()
				}
			},
			window,
		)
		form.Show()
	})
	addButton.Importance = widget.HighImportance

	groups := container.NewVBox()
	groupsData, _ := a.groupsService.GetAllGroups()

	for _, group := range groupsData {
		button := widget.NewButton(group.Code, func() {
			window.Close()
			a.ShowAdminGroupWindow(group)
		})
		deleteButton := DeleteButton("✖️", func() {
			ShowConfirmDialog(window, "Вы уверены, что хотите удалить этот объект?", func() {
				a.groupsService.Delete(group.ID)

				window.Close()
				a.ShowAdminGroupsWindow()
			})
		})
		entryContainer := container.NewBorder(
			nil,
			nil,
			nil,
			deleteButton,
			button,
		)
		groups.Add(entryContainer)
	}

	content := container.NewBorder(
		container.NewBorder(
			nil,
			nil,
			container.New(
				layout.NewAdaptiveGridLayout(2),
				backButtont,
				addButton,
			),
			container.New(
				layout.NewAdaptiveGridLayout(2),
			),
			container.New(
				layout.NewAdaptiveGridLayout(8),
			)), // Верхний элемент
		nil, // Нижний элемент
		nil, // Левый элемент
		nil, // Правый элемент
		container.NewVBox(
			canvas.NewText("", color.Black),
			groups,
		),
	)

	window.SetContent(content)

	window.Show()
}

// Окно отдельного предмета
func (a *App) ShowSubjectWindow(subject domain.Subject) {
	window := a.FyneApp.NewWindow(fmt.Sprintf("Предмет %s", subject.Name))
	window.Resize(fyne.NewSize(1700, 1000))

	header := canvas.NewText(fmt.Sprintf("%s, %s, Преподаватели:", subject.Name, subject.Code), color.Black)
	header.TextStyle = fyne.TextStyle{Bold: true}
	header.TextSize = 24

	backButtont := widget.NewButton("←", func() {
		window.Close()
		a.ShowSubjectsWindow()
	})

	updateButton := widget.NewButton("Изменить предмет", func() {
		SubjectCodeEntry := widget.NewEntry()
		SubjectNameEntry := widget.NewEntry()
		SubjectCodeEntry.SetText(subject.Code)
		SubjectNameEntry.SetText(subject.Name)
		form := dialog.NewForm(
			"Изменить предмет",
			"",
			"",
			[]*widget.FormItem{
				widget.NewFormItem("Код предмета", SubjectCodeEntry),
				widget.NewFormItem("Название предмета", SubjectNameEntry),
			},
			func(b bool) {
				if b {
					err := a.subjectService.UpdateSubject(subject.ID, SubjectNameEntry.Text, SubjectCodeEntry.Text)
					if err != nil {
						fmt.Println(err)
					}
					newSubject, err := a.subjectService.GetSubjectByID(subject.ID)
					window.Close()
					a.ShowSubjectWindow(newSubject)
				}
			},
			window,
		)
		form.Show()
		form.Resize(fyne.NewSize(500, 300))
	})

	teachers := container.NewVBox()
	teachersData, err := a.subjectService.GetTeachersBySubjectID(subject.ID)
	fmt.Println(teachersData)
	if err != nil {
		fmt.Println(err)
	}

	for _, teacher := range teachersData {
		teacherLabel := widget.NewLabel(fmt.Sprintf("%s (%s)", teacher.Username, teacher.Email))
		deleteButton := DeleteButton("✖️", func() {
			ShowConfirmDialog(window, "Вы уверены, что хотите удалить этот объект?", func() {
				a.subjectService.RemoveTeacherFromSubject(teacher.ID, subject.ID)
				window.Close()
				a.ShowSubjectWindow(subject)
			})
		})
		entryContainer := container.NewBorder(
			nil,
			nil,
			nil,
			deleteButton,
			teacherLabel,
		)
		teachers.Add(entryContainer)
	}

	addButton := widget.NewButton("+", func() {
		teachers, err := a.userService.GetAllTeachers()
		if err != nil {
			fmt.Println(err)
		}

		teachersEmails := []string{}
		for _, teacher := range teachers {
			teachersEmails = append(teachersEmails, teacher.Email)
		}

		TeacherEmailEntry := widget.NewSelectEntry(teachersEmails)
		validation := validation.NewRegexp(EmailRegex, "Некорректный email")
		TeacherEmailEntry.Validator = validation

		form := dialog.NewForm(
			"Добавить преподавателя к предмету",
			"",
			"",
			[]*widget.FormItem{
				widget.NewFormItem("Email преподавателя", TeacherEmailEntry),
			},
			func(b bool) {
				if b {
					teacher, err := a.userService.GetUserByEmail(TeacherEmailEntry.Text)
					if err != nil {
						return
					}
					err = a.subjectService.AddTeacherToSubject(subject.ID, teacher.ID)
					if err != nil {
						return
					}
					window.Close()
					a.ShowSubjectWindow(subject)
				}
			},
			window,
		)
		form.Show()
	})
	addButton.Importance = widget.HighImportance

	content := container.NewBorder(
		container.NewBorder(
			nil,
			nil,
			container.New(
				layout.NewAdaptiveGridLayout(2),
				backButtont,
				addButton,
				updateButton,
			),
			container.New(
				layout.NewAdaptiveGridLayout(2),
			),
			container.New(
				layout.NewAdaptiveGridLayout(8),
			)), // Верхний элемент
		nil, // Нижний элемент
		nil, // Левый элемент
		nil, // Правый элемент
		container.NewVBox(
			header,
			teachers,
		),
	)

	window.SetContent(content)

	window.Show()
}

// Окно всех предметов
func (a App) ShowSubjectsWindow() {
	window := a.FyneApp.NewWindow("Дисциплины")
	window.Resize(fyne.NewSize(1700, 1000))

	backButtont := widget.NewButton("←", func() {
		window.Close()
		a.ShowAdminMainWindow()
	})

	subjects := container.NewVBox()
	subjectsData, err := a.subjectService.GetAllSubjects()
	if err != nil {
		fmt.Println(err)
	}

	addButton := widget.NewButton("+", func() {
		SubjectCodeEntry := widget.NewEntry()
		SubjectNameEntry := widget.NewEntry()

		form := dialog.NewForm(
			"Создание нового предмета",
			"",
			"",
			[]*widget.FormItem{
				widget.NewFormItem("Код предмета", SubjectCodeEntry),
				widget.NewFormItem("Название предмета", SubjectNameEntry),
			},
			func(b bool) {
				if b {
					err := a.subjectService.SaveSubject(SubjectNameEntry.Text, SubjectCodeEntry.Text)
					if err != nil {
						return
					}
					window.Close()
					a.ShowSubjectsWindow()
				}
			},
			window,
		)
		form.Show()
	})
	addButton.Importance = widget.HighImportance

	for _, subject := range subjectsData {
		button := widget.NewButton(subject.Name, func() {
			window.Close()
			a.ShowSubjectWindow(subject)
		})
		deleteButton := DeleteButton("✖️", func() {
			ShowConfirmDialog(window, "Вы уверены, что хотите удалить этот объект?", func() {
				a.subjectService.Delete(subject.ID)
				window.Close()
				a.ShowSubjectsWindow()
			})
		})
		entryContainer := container.NewBorder(
			nil,
			nil,
			nil,
			deleteButton,
			button,
		)
		subjects.Add(entryContainer)
	}

	content := container.NewBorder(
		container.NewBorder(
			nil,
			nil,
			container.New(
				layout.NewAdaptiveGridLayout(2),
				backButtont,
				addButton,
			),
			container.New(
				layout.NewAdaptiveGridLayout(2),
			),
			container.New(
				layout.NewAdaptiveGridLayout(8),
			)), // Верхний элемент
		nil, // Нижний элемент
		nil, // Левый элемент
		nil, // Правый элемент
		container.NewVBox(
			canvas.NewText("", color.Black),
			subjects,
		),
	)

	window.SetContent(content)

	window.Show()
}

// Окно Всех пользователей
func (a *App) ShowAdminUsersWindow(
	order int,
	searchQuery, role string,
	createdFrom *time.Time,
	createdTo *time.Time,
	loginFrom *time.Time,
	loginTo *time.Time,
) {
	emailValidator := validation.NewRegexp(EmailRegex, "Некорректный email")
	passwordValidator := validation.NewRegexp(passwordRegex, "Некорректный пароль")
	FIOValidator := validation.NewRegexp(FIORegex, "Некорректное ФИО")
	phonevalidator := validation.NewRegexp(PhoneRegex, "Некорректный номер телефона")

	window := a.FyneApp.NewWindow("Расписание")
	window.Resize(fyne.NewSize(1700, 1000))

	data, err := a.userService.GetUsersWithFilterOrdered(
		order,
		searchQuery,
		role,
		createdFrom,
		createdTo,
		loginFrom,
		loginTo,
	)

	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(order)

	list := widget.NewTable(
		func() (int, int) {
			return len(data) + 1, 9
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("wide content")
		},
		func(i widget.TableCellID, o fyne.CanvasObject) {
			label := o.(*widget.Label)

			if i.Row == 0 {
				label.TextStyle = fyne.TextStyle{Bold: true}
				switch i.Col {
				case 0:
					label.SetText("")
				case 1:
					switch order {
					case 1:
						label.SetText("ID ↓")
					case -1:
						label.SetText("ID ↑")
					default:
						label.SetText("ID")
					}
				case 2:
					switch order {
					case 2:
						label.SetText("ФИО ↓")
					case -2:
						label.SetText("ФИО ↑")
					default:
						label.SetText("ФИО")
					}
				case 3:
					switch order {
					case 9:
						label.SetText("Группа ↓")
					case -9:
						label.SetText("Группа ↑")
					default:
						label.SetText("Группа")
					}
				case 4:
					switch order {
					case 3:
						label.SetText("Почта ↓")
					case -3:
						label.SetText("Почта ↑")
					default:
						label.SetText("Почта")
					}
				case 5:
					switch order {
					case 4:
						label.SetText("Номер телефона ↓")
					case -4:
						label.SetText("Номер телефона ↑")
					default:
						label.SetText("Номер телефона")
					}
				case 6:
					switch order {
					case 5:
						label.SetText("Роль ↓")
					case -5:
						label.SetText("Роль ↑")
					default:
						label.SetText("Роль")
					}
				case 7:
					switch order {
					case 6:
						label.SetText("Дата и время создания ↓")
					case -6:
						label.SetText("Дата и время создания ↑")
					default:
						label.SetText("Дата и время создания")
					}
				case 8:
					switch order {
					case 8:
						label.SetText("Хэш пароля ↓")
					case -8:
						label.SetText("Хэш пароля ↑")
					default:
						label.SetText("Хэш пароля")
					}
				}

			} else {
				user := data[i.Row-1]

				switch i.Col {
				case 0:
					label.SetText(fmt.Sprint(i.Row))
				case 1:
					label.SetText(fmt.Sprint(user.ID))
				case 2:
					label.SetText(user.Username)
				case 3:
					if user.GroupCode != nil {
						label.SetText(*user.GroupCode)
					} else {
						label.SetText("NULL")
					}
				case 4:
					label.SetText(user.Email)
				case 5:
					label.SetText(user.PhoneNumber)
				case 6:
					label.SetText(user.Role)
				case 7:
					label.SetText(user.CreatedAt.Format("2006-01-02 15:04:05"))
				case 8:
					label.SetText(user.PasswordHash)
				}
			}

		})

	list.OnSelected = func(id widget.TableCellID) {
		if id.Row != 0 {
			user, err := a.userService.GetUserByID(data[id.Row-1].ID)
			if err != nil {
				return
			}

			fioUpdateEntry := widget.NewEntry()
			fioUpdateEntry.Validator = FIOValidator

			emailUpdateEntry := widget.NewEntry()
			emailUpdateEntry.Validator = emailValidator

			passwordUpdateEntry := widget.NewPasswordEntry()
			passwordUpdateEntry.Validator = passwordValidator

			phoneUpdateEntry := widget.NewEntry()
			phoneUpdateEntry.Validator = phonevalidator

			roleUpdateEntry := widget.NewSelectEntry([]string{"Студент", "Преподаватель"})

			groups, err := a.groupsService.GetAllGroups()
			if err != nil {
				return
			}
			codes := []string{}
			for _, group := range groups {
				codes = append(codes, group.Code)
			}

			groupUpdateEntry := widget.NewSelectEntry(codes)

			switch id.Col {
			case 1:
				form := dialog.NewConfirm(
					"Удаление пользователя",
					"Вы уверены что хотите удалить пользователя?",
					func(b bool) {
						if b {
							err := a.userService.DeleteUser(user.ID)
							if err != nil {
								return
							}
							window.Close()
							a.ShowAdminUsersWindow(
								order,
								searchQuery,
								role,
								createdFrom,
								createdTo,
								loginFrom,
								loginTo,
							)
						}
					},
					window,
				)
				form.Show()
				form.Resize(fyne.NewSize(500, 300))
			case 2:
				form := dialog.NewForm(
					"Редактирование ФИО пользователя",
					"",
					"",
					[]*widget.FormItem{
						widget.NewFormItem("Новое ФИО", fioUpdateEntry),
					},
					func(b bool) {
						if b {
							user.Username = fioUpdateEntry.Text
							err := a.userService.UpdateUser(user.ID, user)
							if err != nil {
								return
							}
							window.Close()
							a.ShowAdminUsersWindow(
								order,
								searchQuery,
								role,
								createdFrom,
								createdTo,
								loginFrom,
								loginTo,
							)
						}
					},
					window,
				)
				form.Show()
				form.Resize(fyne.NewSize(500, 300))
			case 3:
				form := dialog.NewForm(
					"Редактирование группы пользователя",
					"",
					"",
					[]*widget.FormItem{
						widget.NewFormItem("Новая группа", groupUpdateEntry),
					},
					func(b bool) {
						if b {
							group, err := a.groupsService.GetGroupByCode(groupUpdateEntry.Text)
							if err != nil {
								fmt.Println(err)
								return
							}
							user.GroupID = &group.ID
							err = a.userService.UpdateUser(user.ID, user)
							if err != nil {
								fmt.Println(err)
								return
							}
							window.Close()
							a.ShowAdminUsersWindow(
								order,
								searchQuery,
								role,
								createdFrom,
								createdTo,
								loginFrom,
								loginTo)
						}
					},
					window,
				)
				form.Show()
				form.Resize(fyne.NewSize(500, 300))
			case 4:
				form := dialog.NewForm(
					"Редактирование почты пользователя",
					"",
					"",
					[]*widget.FormItem{
						widget.NewFormItem("Новый email", emailUpdateEntry),
					},
					func(b bool) {
						if b {
							user.Email = emailUpdateEntry.Text
							err := a.userService.UpdateUser(user.ID, user)
							if err != nil {
								return
							}
							window.Close()
							a.ShowAdminUsersWindow(
								order,
								searchQuery,
								role,
								createdFrom,
								createdTo,
								loginFrom,
								loginTo)
						}
					},
					window,
				)
				form.Show()
				form.Resize(fyne.NewSize(500, 300))
			case 5:
				form := dialog.NewForm(
					"Редактирование номера телефона пользователя",
					"",
					"",
					[]*widget.FormItem{
						widget.NewFormItem("Новый номер телефона", phoneUpdateEntry),
					},
					func(b bool) {
						if b {
							user.PhoneNumber = phoneUpdateEntry.Text
							err := a.userService.UpdateUser(user.ID, user)
							if err != nil {
								return
							}
							window.Close()
							a.ShowAdminUsersWindow(
								order,
								searchQuery,
								role,
								createdFrom,
								createdTo,
								loginFrom,
								loginTo)
						}
					},
					window,
				)
				form.Show()
				form.Resize(fyne.NewSize(500, 300))
			case 6:
				form := dialog.NewForm(
					"Редактирование номера телефона пользователя",
					"",
					"",
					[]*widget.FormItem{
						widget.NewFormItem("Новая роль пользователя", roleUpdateEntry),
					},
					func(b bool) {
						if b {
							user.Role = roleUpdateEntry.Text
							err := a.userService.UpdateUser(user.ID, user)
							if err != nil {
								return
							}
							window.Close()
							a.ShowAdminUsersWindow(
								order,
								searchQuery,
								role,
								createdFrom,
								createdTo,
								loginFrom,
								loginTo)
						}
					},
					window,
				)
				form.Show()
				form.Resize(fyne.NewSize(500, 300))
			case 8:
				form := dialog.NewForm(
					"Редактирование пароля пользователя",
					"",
					"",
					[]*widget.FormItem{
						widget.NewFormItem("Новый пароль пользователя", passwordUpdateEntry),
					},
					func(b bool) {
						if b {
							user.PasswordHash = passwordUpdateEntry.Text
							err := a.userService.UpdateUser(user.ID, user)
							if err != nil {
								return
							}
							window.Close()
							a.ShowAdminUsersWindow(
								order,
								searchQuery,
								role,
								createdFrom,
								createdTo,
								loginFrom,
								loginTo)
						}
					},
					window,
				)
				form.Show()
				form.Resize(fyne.NewSize(500, 300))
			}
		} else {
			switch id.Col {
			case 1:
				if order == 1 {
					order = -1
				} else {
					order = 1
				}
			case 2:
				if order == 2 {
					order = -2
				} else {
					order = 2
				}
			case 3:
				if order == 9 {
					order = -9
				} else {
					order = 9
				}
			case 4:
				if order == 3 {
					order = -3
				} else {
					order = 3
				}
			case 5:
				if order == 4 {
					order = -4
				} else {
					order = 4
				}
			case 6:
				if order == 5 {
					order = -5
				} else {
					order = 5
				}
			case 7:
				if order == 6 {
					order = -6
				} else {
					order = 6
				}
			case 8:
				if order == 8 {
					order = -8
				} else {
					order = 8
				}

			}
			window.Close()
			a.ShowAdminUsersWindow(
				order,
				searchQuery,
				role,
				createdFrom,
				createdTo,
				loginFrom,
				loginTo,
			)
		}
	}

	list.SetColumnWidth(0, 50)
	list.SetColumnWidth(2, 300)
	list.SetColumnWidth(3, 70)
	list.SetColumnWidth(4, 200)
	list.SetColumnWidth(5, 150)
	list.SetColumnWidth(7, 200)
	list.SetColumnWidth(8, 200)

	button := widget.NewButton("+", func() {
		FIOEntry := widget.NewEntry()
		FIOEntry.Validator = FIOValidator

		emailEntry := widget.NewEntry()
		emailEntry.Validator = emailValidator

		passwordEntry := widget.NewPasswordEntry()
		passwordEntry.Validator = passwordValidator

		phoneEntry := widget.NewEntry()
		phoneEntry.Validator = phonevalidator

		roleEntry := widget.NewSelectEntry([]string{"Студент", "Преподаватель"})

		form := dialog.NewForm(
			"Создание нового пользователя",
			"",
			"",
			[]*widget.FormItem{
				widget.NewFormItem("ФИО", FIOEntry),
				widget.NewFormItem("Почта", emailEntry),
				widget.NewFormItem("Пароль", passwordEntry),
				widget.NewFormItem("Номер телефона", phoneEntry),
				widget.NewFormItem("Роль", roleEntry),
			},
			func(b bool) {
				if b {
					err := a.userService.CreateUser(
						FIOEntry.Text,
						passwordEntry.Text,
						emailEntry.Text,
						phoneEntry.Text,
						roleEntry.Text,
						nil,
					)
					if err != nil {
						return
					}
					window.Close()
					a.ShowAdminUsersWindow(
						order,
						searchQuery,
						role,
						createdFrom,
						createdTo,
						loginFrom,
						loginTo)
				}
			},
			window,
		)

		newUsersDialog := dialog.NewCustom(
			"Создание новых пользователей",
			"❌",
			&widget.Menu{Items: []fyne.CanvasObject{
				widget.NewButton("Создать одного пользователя", func() {
					form.Show()
				}),
				widget.NewButton("Импорт данных пользователей", func() {
					dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
						if err != nil || reader == nil {
							return
						}
						defer reader.Close()

						data, err := os.ReadFile(reader.URI().Path())
						if err != nil {
							dialog.ShowError(err, window)
							return
						}

						if err := a.userService.ParseUsersFromJSON(string(data)); err != nil {
							dialog.ShowError(err, window)
						} else {
							dialog.ShowInformation("Успех", "Импорт завершён успешно", window)
							window.Close()

							a.ShowAdminUsersWindow(
								order,
								"",
								"",
								nil,
								nil,
								nil,
								nil,
							)
						}

					}, window)

				}),
				widget.NewButton("Экспорт данных пользователей", func() {}),
			},
			},
			window,
		)

		newUsersDialog.Show()
		form.Resize(fyne.NewSize(500, 300))
	})
	button.Importance = widget.HighImportance

	searchEntry := widget.NewEntry()
	searchEntry.SetPlaceHolder("Поиск")

	filterRoleEntry := widget.NewSelectEntry([]string{"Админ", "Студент", "Преподаватель"})
	filterRoleEntry.SetPlaceHolder("Роль")

	filterCreateText := canvas.NewText("\t\tСоздан", color.Black)
	filterLeftCreateEntry := widget.NewDateEntry()
	filterLeftCreateEntry.SetPlaceHolder("c")
	filterRightCreateEntry := widget.NewDateEntry()
	filterRightCreateEntry.SetPlaceHolder("по")

	filterLoginText := canvas.NewText("\t\tОнлайн", color.Black)
	filterLeftLoginEntry := widget.NewDateEntry()
	filterLeftLoginEntry.SetPlaceHolder("c")
	filterRightLoginEntry := widget.NewDateEntry()
	filterRightLoginEntry.SetPlaceHolder("по")

	searchButton := widget.NewButton("🔍", func() {
		searchText := searchEntry.Text
		roleText := filterRoleEntry.Text
		filterCreatedFrom := filterLeftCreateEntry.Date
		filterCreatedTo := filterRightCreateEntry.Date
		filterLoginFrom := filterLeftLoginEntry.Date
		filterLoginTo := filterRightLoginEntry.Date

		window.Close()

		a.ShowAdminUsersWindow(
			order,
			searchText,
			roleText,
			filterCreatedFrom,
			filterCreatedTo,
			filterLoginFrom,
			filterLoginTo,
		)
	})
	searchButton.Importance = widget.SuccessImportance

	noFilterButton := widget.NewButton("❌", func() {
		window.Close()
		a.ShowAdminUsersWindow(
			order,
			"",
			"",
			nil,
			nil,
			nil,
			nil,
		)
	})
	searchButton.Importance = widget.LowImportance

	backButtont := widget.NewButton("←", func() {
		window.Close()
		a.ShowAdminMainWindow()
	})

	content := container.NewBorder(
		container.NewBorder(
			nil,
			nil,
			container.New(
				layout.NewAdaptiveGridLayout(2),
				backButtont,
				button,
			),
			container.New(
				layout.NewAdaptiveGridLayout(2),
				searchButton,
				noFilterButton,
			),
			container.New(
				layout.NewAdaptiveGridLayout(8),
				searchEntry,
				filterRoleEntry,
				filterCreateText, filterLeftCreateEntry, filterRightCreateEntry,
				filterLoginText, filterLeftLoginEntry, filterRightLoginEntry,
			)), // Верхний элемент
		nil, // Нижний элемент
		nil, // Левый элемент
		nil, // Правый элемент
		list,
	)

	window.SetContent(content)
	window.Show()
}

// Окно расписания
func (a App) ShowScheduleItemGroupsWindow(group *domain.Group, week, semestr string) {
	window := a.FyneApp.NewWindow("Расписание")
	window.Resize(fyne.NewSize(1700, 1000))

	backButtont := widget.NewButton("←", func() {
		window.Close()
		a.ShowAdminMainWindow()
	})

	groupCodes := []string{}
	groups, err := a.groupsService.GetAllGroups()
	if err != nil {
		fmt.Println(err)
	}
	for _, group := range groups {
		groupCodes = append(groupCodes, group.Code)
	}
	groupEntry := widget.NewSelectEntry(groupCodes)

	weekEntry := widget.NewSelectEntry([]string{"Нечётная", "Чётная"})

	semestrEntry := widget.NewSelectEntry([]string{"Осенний", "Весенний"})

	itemsMatrix := make([][]*domain.ScheduleItem, 8) // 3 строки
	for i := range itemsMatrix {
		itemsMatrix[i] = make([]*domain.ScheduleItem, 6) // 4 колонки в каждой строке
	}

	searchButton := widget.NewButton("🔍", func() {
		dbGroup, err := a.groupsService.GetGroupByCode(groupEntry.Text)
		if err != nil {
			fmt.Println(err)
		}
		window.Close()
		a.ShowScheduleItemGroupsWindow(dbGroup, weekEntry.Text, semestrEntry.Text)
	})
	searchButton.Importance = widget.SuccessImportance

	list := widget.NewTable(
		func() (int, int) {
			return 9, 6
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("---")
		},
		func(i widget.TableCellID, o fyne.CanvasObject) {
			label := o.(*widget.Label)

			switch i.Row {
			case 0:
				switch i.Col {
				case 0:
					label.SetText("")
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
			case 1:
				switch i.Col {
				case 0:
					label.SetText("8:00 - 9:30")
					label.TextStyle = fyne.TextStyle{Bold: true}
				case 1:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 1, 1)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[0][0] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 2:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 1, 2)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[0][1] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 3:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 1, 3)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[0][2] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 4:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 1, 4)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[0][3] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 5:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 1, 5)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[0][4] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 6:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 1, 6)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[0][5] = item
								label.SetText(subject.Name)
							}
						}
					}
				}
			case 2:
				switch i.Col {
				case 0:
					label.SetText("9:40 - 11:10")
					label.TextStyle = fyne.TextStyle{Bold: true}
				case 1:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 2, 1)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[1][0] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 2:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 2, 2)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[1][1] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 3:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 2, 3)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[1][2] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 4:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 2, 4)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[1][3] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 5:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 2, 5)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[1][4] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 6:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 2, 6)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[1][5] = item
								label.SetText(subject.Name)
							}
						}
					}
				}
			case 3:
				switch i.Col {
				case 0:
					label.SetText("11:20 - 12:50")
					label.TextStyle = fyne.TextStyle{Bold: true}
				case 1:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 3, 1)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[2][0] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 2:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 3, 2)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[2][1] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 3:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 3, 3)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[2][2] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 4:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 3, 4)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[2][3] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 5:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 3, 5)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[2][4] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 6:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 3, 6)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[2][5] = item
								label.SetText(subject.Name)
							}
						}
					}
				}
			case 4:
				switch i.Col {
				case 0:
					label.SetText("13:30 - 15:00")
					label.TextStyle = fyne.TextStyle{Bold: true}
				case 1:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 4, 1)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[3][0] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 2:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 4, 2)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[3][1] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 3:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 4, 3)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[3][2] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 4:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 4, 4)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[3][3] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 5:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 4, 5)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[3][4] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 6:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 4, 6)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[3][5] = item
								label.SetText(subject.Name)
							}
						}
					}
				}
			case 5:
				switch i.Col {
				case 0:
					label.SetText("15:10 - 16:40")
					label.TextStyle = fyne.TextStyle{Bold: true}
				case 1:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 5, 1)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[4][0] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 2:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 5, 2)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[4][1] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 3:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 5, 3)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[4][2] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 4:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 5, 4)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[4][3] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 5:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 5, 5)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[4][4] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 6:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 5, 6)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[4][5] = item
								label.SetText(subject.Name)
							}
						}
					}
				}
			case 6:
				switch i.Col {
				case 0:
					label.SetText("16:50 - 18:20")
					label.TextStyle = fyne.TextStyle{Bold: true}
				case 1:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 6, 1)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[5][0] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 2:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 6, 2)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[5][1] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 3:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 6, 3)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[5][2] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 4:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 6, 4)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[5][3] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 5:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 6, 5)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[5][4] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 6:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 6, 6)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[5][5] = item
								label.SetText(subject.Name)
							}
						}
					}
				}
			case 7:
				switch i.Col {
				case 0:
					label.SetText("18:25 - 19:55")
					label.TextStyle = fyne.TextStyle{Bold: true}
				case 1:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 7, 1)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[6][0] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 2:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 7, 2)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[6][1] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 3:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 7, 3)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[6][2] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 4:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 7, 4)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[6][3] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 5:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 7, 5)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[6][4] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 6:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 7, 6)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[6][5] = item
								label.SetText(subject.Name)
							}
						}
					}
				}
			case 8:
				switch i.Col {
				case 0:
					label.SetText("20:00 - 21:30")
					label.TextStyle = fyne.TextStyle{Bold: true}
				case 1:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 8, 1)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[7][0] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 2:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 8, 2)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[7][1] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 3:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 8, 3)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[7][2] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 4:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 8, 4)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[7][3] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 5:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 8, 5)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[7][4] = item
								label.SetText(subject.Name)
							}
						}
					}
				case 6:
					if group.ID == 0 {
						label.SetText("")
					} else {
						item, err := a.scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr(group.ID, week, semestr, 8, 6)
						if err != nil || item == nil {
							label.SetText("")
						} else {
							subject, err := a.subjectService.GetSubjectByID(item.SubjectID)
							if err != nil || subject.ID == 0 {
								label.SetText("")
							} else {
								itemsMatrix[7][5] = item
								label.SetText(subject.Name)
							}
						}
					}
				}
			}
		})

	list.SetColumnWidth(0, 150)
	list.SetColumnWidth(1, 250)
	list.SetColumnWidth(2, 250)
	list.SetColumnWidth(3, 250)
	list.SetColumnWidth(4, 250)
	list.SetColumnWidth(5, 250)
	list.SetColumnWidth(6, 250)

	// OnSelected: Row = timeSlot (1-8), Col = dayOfWeek (1-6)
	// Функции ожидают: dayOfWeek, timeSlot - поэтому передаём Col, Row
	list.OnSelected = func(id widget.TableCellID) {
		if id.Row == 0 || id.Col == 0 {
			return // пропускаем заголовки
		}
		timeSlot := id.Row  // Row 1-8 = временные слоты
		dayOfWeek := id.Col // Col 1-6 = дни недели
		matrixRow := timeSlot - 1
		matrixCol := dayOfWeek - 1

		if matrixRow >= 0 && matrixRow < 8 && matrixCol >= 0 && matrixCol < 6 {
			if itemsMatrix[matrixRow][matrixCol] != nil {
				a.UpdateOrDeleteScheduleItemForm(window, itemsMatrix[matrixRow][matrixCol], group, week, semestr, dayOfWeek, timeSlot)
			} else {
				a.NewScheduleItemForm(window, group, week, semestr, dayOfWeek, timeSlot)
			}
		}
	}

	content := container.NewBorder(
		container.NewBorder(
			nil,
			nil,
			container.New(
				layout.NewAdaptiveGridLayout(2),
				backButtont,
			),
			container.New(
				layout.NewAdaptiveGridLayout(2),
				searchButton,
			),
			container.New(
				layout.NewAdaptiveGridLayout(9),
				canvas.NewText("Группа", color.Black),
				groupEntry,
				canvas.NewText("Неделя", color.Black),
				weekEntry,
				canvas.NewText("Семестр", color.Black),
				semestrEntry,
				canvas.NewText(fmt.Sprintf("%s|%s|%s", group.Code, week, semestr), color.Black),
			)), // Верхний элемент
		nil, // Нижний элемент
		nil, // Левый элемент
		nil, // Правый элемент
		list,
	)

	window.SetContent(content)

	window.Show()
}

func (a *App) NewScheduleItemForm(window fyne.Window, group *domain.Group, weekType, semestr string, dayOfWeek, timeSlot int) {
	subjects, err := a.subjectService.GetAllSubjects()
	if err != nil {
		fmt.Println(err)
	}
	subjectNames := []string{}
	for _, subject := range subjects {
		subjectNames = append(subjectNames, subject.Name)
	}

	subjectEntry := widget.NewSelectEntry(subjectNames)

	dialog.NewForm(
		"Добавление нового предмета в расписание",
		"",
		"",
		[]*widget.FormItem{
			widget.NewFormItem("Предмет", subjectEntry),
		},
		func(b bool) {
			if b {
				teachers, err := a.subjectService.GetTeachersBySubjectName(subjectEntry.Text)
				if err != nil {
					fmt.Println(err)
					return
				}
				teachersEmails := []string{}
				for _, teacher := range teachers {
					teachersEmails = append(teachersEmails, teacher.Email)
				}
				teachersEntry := widget.NewSelectEntry(teachersEmails)
				roomEntry := widget.NewEntry()

				dialog.NewForm(
					"Добавление нового предмета в расписание",
					"",
					"",
					[]*widget.FormItem{
						widget.NewFormItem("Преподаватель", teachersEntry),
						widget.NewFormItem("Аудитория", roomEntry),
					},
					func(b bool) {
						if b {
							bdSubgect, err := a.subjectService.GetSubjectByName(subjectEntry.Text)
							if err != nil {
								fmt.Println(err)
								return
							}
							teacher, err := a.userService.GetUserByEmail(teachersEntry.Text)
							if err != nil {
								fmt.Println(err)
								return
							}
							err = a.scheduleItemService.SaveScheduleItem(
								roomEntry.Text,
								weekType,
								semestr,
								dayOfWeek,
								timeSlot,
								group.ID,
								bdSubgect.ID,
								teacher.ID,
							)
							if err != nil {
								fmt.Println(err)
								return
							}
							window.Close()
							a.ShowScheduleItemGroupsWindow(group, weekType, semestr)
						}
					},
					window,
				).Show()
			}
		},
		window,
	).Show()
}

func (a *App) UpdateOrDeleteScheduleItemForm(window fyne.Window, item *domain.ScheduleItem, group *domain.Group, weekType, semestr string, dayOfWeek, timeSlot int) {
	subjects, err := a.subjectService.GetAllSubjects()
	if err != nil {
		fmt.Println(err)
	}
	subjectNames := []string{}
	for _, subject := range subjects {
		subjectNames = append(subjectNames, subject.Name)
	}

	subjectEntry := widget.NewSelectEntry(subjectNames)

	deleteButton := DeleteButton("Удалить предмет из расписания", func() {
		ShowConfirmDialog(window, "Вы уверены, что хотите удалить этот объект?", func() {
			err := a.scheduleItemService.DeleteScheduleItem(item.ID)
			if err != nil {
				fmt.Println(err)
				return
			}
			window.Close()
			a.ShowScheduleItemGroupsWindow(group, weekType, semestr)
		})
	})
	deleteButton.Importance = widget.DangerImportance

	dialog.NewForm(
		"Изменение предмета в расписании",
		"",
		"",
		[]*widget.FormItem{
			widget.NewFormItem("Предмет", subjectEntry),
			widget.NewFormItem("", deleteButton),
		},
		func(b bool) {
			if b {
				teachers, err := a.subjectService.GetTeachersBySubjectName(subjectEntry.Text)
				if err != nil {
					fmt.Println(err)
					return
				}
				teachersEmails := []string{}
				for _, teacher := range teachers {
					teachersEmails = append(teachersEmails, teacher.Email)
				}
				teachersEntry := widget.NewSelectEntry(teachersEmails)
				roomEntry := widget.NewEntry()

				dialog.NewForm(
					"Изменение предмета в расписании",
					"",
					"",
					[]*widget.FormItem{
						widget.NewFormItem("Преподаватель", teachersEntry),
						widget.NewFormItem("Аудитория", roomEntry),
					},
					func(b bool) {
						if b {
							bdSubgect, err := a.subjectService.GetSubjectByName(subjectEntry.Text)
							if err != nil {
								fmt.Println(err)
								return
							}
							teacher, err := a.userService.GetUserByEmail(teachersEntry.Text)
							if err != nil {
								fmt.Println(err)
								return
							}
							item.SubjectID = bdSubgect.ID
							item.TeacherID = teacher.ID
							item.Room = roomEntry.Text
							err = a.scheduleItemService.UpdateScheduleItem(item.ID, item.Room, weekType, semestr, dayOfWeek, timeSlot, item.GroupID, item.SubjectID, item.TeacherID)
							if err != nil {
								fmt.Println(err)
								return
							}
							window.Close()
							a.ShowScheduleItemGroupsWindow(group, weekType, semestr)
						}
					},
					window,
				).Show()
			}
		},
		window,
	).Show()
}
