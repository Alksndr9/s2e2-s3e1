package scheduleitem_service

import (
	"encoding/json"
	"fmt"
	"s2e2-s3e1/go-students-tgminiapp-frontend/internal/domain"
	scheduleitem "s2e2-s3e1/go-students-tgminiapp-frontend/internal/repository/schedule_item"

	"go.uber.org/zap"
)

type ScheduleItemService struct {
	repo *scheduleitem.ScheduleItemRepo
	log  *zap.Logger
}

func NewScheduleItemService(repo *scheduleitem.ScheduleItemRepo, log *zap.Logger) *ScheduleItemService {
	return &ScheduleItemService{
		repo: repo,
		log:  log,
	}
}

func (s *ScheduleItemService) SaveScheduleItem(room, weekType, semestr string, dayOfWeek, time int, groupID, subsjectID, teacherID uint64) error {
	var startTime, endTime string

	// Конвертация русских названий в английские для БД
	var dbWeekType string
	switch weekType {
	case "Нечётная":
		dbWeekType = "odd"
	case "Чётная":
		dbWeekType = "even"
	default:
		dbWeekType = "both"
	}

	var dbSemester string
	switch semestr {
	case "Осенний":
		dbSemester = "fall"
	case "Весенний":
		dbSemester = "spring"
	default:
		dbSemester = "current"
	}

	switch time {
	case 1:
		startTime = "8:00"
		endTime = "9:30"
	case 2:
		startTime = "9:40"
		endTime = "11:10"
	case 3:
		startTime = "11:20"
		endTime = "12:50"
	case 4:
		startTime = "13:30"
		endTime = "15:00"
	case 5:
		startTime = "15:10"
		endTime = "16:40"
	case 6:
		startTime = "16:50"
		endTime = "18:20"
	case 7:
		startTime = "18:25"
		endTime = "19:55"
	case 8:
		startTime = "20:00"
		endTime = "21:30"
	}

	scheduleItem := &domain.ScheduleItem{
		GroupID:   groupID,
		SubjectID: subsjectID,
		TeacherID: teacherID,
		Room:      room,
		DayOfWeek: dayOfWeek,
		StartTime: startTime,
		EndTime:   endTime,
		WeekType:  dbWeekType,
		Semester:  dbSemester,
	}

	return s.repo.SaveScheduleItem(scheduleItem)
}

func (s *ScheduleItemService) GetScheduleItemByTimeGroupWeekSemestr(groupID uint64, weekType, semester string, time, day_of_week int) (*domain.ScheduleItem, error) {
	// Конвертация русских названий в английские для запроса к БД
	var dbWeekType string
	switch weekType {
	case "Нечётная":
		dbWeekType = "odd"
	case "Чётная":
		dbWeekType = "even"
	default:
		dbWeekType = "both"
	}

	var dbSemester string
	switch semester {
	case "Осенний":
		dbSemester = "fall"
	case "Весенний":
		dbSemester = "spring"
	default:
		dbSemester = "current"
	}

	scheduleItem, err := s.repo.GetScheduleItemsByGroupWeekSemester(groupID, dbWeekType, dbSemester, time, day_of_week)
	if err != nil {
		s.log.Error("Ошибка получения элемента расписания", zap.Error(err))
		return nil, err
	}
	// scheduleItem может быть nil если запись не найдена - это нормально
	return scheduleItem, nil
}

func (s *ScheduleItemService) DeleteScheduleItem(id uint64) error {
	return s.repo.DeleteScheduleItem(id)
}

// Получение расписания преподавателя
func (s *ScheduleItemService) GetScheduleByTeacher(teacherID uint64, weekType, semester string) ([]domain.ScheduleItem, error) {
	// Конвертация русских названий в английские для запроса к БД
	var dbWeekType string
	switch weekType {
	case "Нечётная":
		dbWeekType = "odd"
	case "Чётная":
		dbWeekType = "even"
	default:
		dbWeekType = "both"
	}

	var dbSemester string
	switch semester {
	case "Осенний":
		dbSemester = "fall"
	case "Весенний":
		dbSemester = "spring"
	default:
		dbSemester = "current"
	}

	items, err := s.repo.GetScheduleItemsByTeacher(teacherID, dbWeekType, dbSemester)
	if err != nil {
		s.log.Error("Ошибка получения расписания преподавателя", zap.Error(err))
		return nil, err
	}

	return items, nil
}

// Получение расписания группы
func (s *ScheduleItemService) GetScheduleByGroup(groupID uint64, weekType, semester string) ([]domain.ScheduleItem, error) {
	// Конвертация русских названий в английские для запроса к БД
	var dbWeekType string
	switch weekType {
	case "Нечётная":
		dbWeekType = "odd"
	case "Чётная":
		dbWeekType = "even"
	default:
		dbWeekType = "both"
	}

	var dbSemester string
	switch semester {
	case "Осенний":
		dbSemester = "fall"
	case "Весенний":
		dbSemester = "spring"
	default:
		dbSemester = "current"
	}

	items, err := s.repo.GetScheduleItemsByGroup(groupID, dbWeekType, dbSemester)
	if err != nil {
		s.log.Error("Ошибка получения расписания группы", zap.Error(err))
		return nil, err
	}

	return items, nil
}

func (s *ScheduleItemService) UpdateScheduleItem(id uint64, room, weekType, semestr string, dayOfWeek, time int, groupID, subsjectID, teacherID uint64) error {
	var startTime, endTime string

	// Конвертация русских названий в английские для БД
	var dbWeekType string
	switch weekType {
	case "Нечётная":
		dbWeekType = "odd"
	case "Чётная":
		dbWeekType = "even"
	default:
		dbWeekType = "both"
	}

	var dbSemester string
	switch semestr {
	case "Осенний":
		dbSemester = "fall"
	case "Весенний":
		dbSemester = "spring"
	default:
		dbSemester = "current"
	}

	switch time {
	case 1:
		startTime = "8:00"
		endTime = "9:30"
	case 2:
		startTime = "9:40"
		endTime = "11:10"
	case 3:
		startTime = "11:20"
		endTime = "12:50"
	case 4:
		startTime = "13:30"
		endTime = "15:00"
	case 5:
		startTime = "15:10"
		endTime = "16:40"
	case 6:
		startTime = "16:50"
		endTime = "18:20"
	case 7:
		startTime = "18:25"
		endTime = "19:55"
	case 8:
		startTime = "20:00"
		endTime = "21:30"
	}

	scheduleItem := &domain.ScheduleItem{
		ID:        id,
		GroupID:   groupID,
		SubjectID: subsjectID,
		TeacherID: teacherID,
		Room:      room,
		DayOfWeek: dayOfWeek,
		StartTime: startTime,
		EndTime:   endTime,
		WeekType:  dbWeekType,
		Semester:  dbSemester,
	}

	return s.repo.UpdateScheduleItem(scheduleItem)
}

func (s *ScheduleItemService) ParseScheduleItemsFromJSON(jsonData string) error {
	var scheduleItems []*domain.ScheduleItem
	err := json.Unmarshal([]byte(jsonData), &scheduleItems)
	if err != nil {
		return fmt.Errorf("ошибка парсинга JSON: %w", err)
	}
	// fmt.Println(scheduleItems)

	for _, scheduleItem := range scheduleItems {
		err := s.repo.SaveScheduleItem(scheduleItem)
		if err != nil {
			return err
		}
	}

	return nil
}
