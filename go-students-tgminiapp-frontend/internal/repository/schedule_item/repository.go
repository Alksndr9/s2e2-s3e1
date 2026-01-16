package scheduleitem

import (
	"context"
	"errors"
	"fmt"
	"s2e2-s3e1/go-students-tgminiapp-frontend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ScheduleItemRepo struct {
	db *pgxpool.Pool
}

func NewRepo(db *pgxpool.Pool) *ScheduleItemRepo {
	return &ScheduleItemRepo{db: db}
}

// Сохранение элемента расписания
func (r *ScheduleItemRepo) SaveScheduleItem(item *domain.ScheduleItem) error {
	ctx := context.Background()
	const op = "repository.psql.SaveScheduleItem"

	const query = `
			INSERT INTO schedule_items (
				group_id,
				subject_id,
				teacher_id,
				room,
				day_of_week,
				start_time,
				end_time,
				week_type,
				semester
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	_, err := r.db.Exec(ctx, query, item.GroupID, item.SubjectID, item.TeacherID, item.Room, item.DayOfWeek, item.StartTime, item.EndTime, item.WeekType, item.Semester)
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			return fmt.Errorf("%s: %w", op, err)
		}

		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *ScheduleItemRepo) GetScheduleItemsByGroupWeekSemester(groupID uint64, weekType, semester string, timeSlot, day_of_week int) (*domain.ScheduleItem, error) {
	ctx := context.Background()
	const op = "repository.psql.GetScheduleItemsByGroupWeekSemester"

	// Маппинг timeSlot на start_time
	timeSlotToStartTime := map[int]string{
		1: "8:00",
		2: "9:40",
		3: "11:20",
		4: "13:30",
		5: "15:10",
		6: "16:50",
		7: "18:25",
		8: "20:00",
	}
	startTime := timeSlotToStartTime[timeSlot]

	const query = `
			SELECT
				id,
				group_id,
				subject_id,
				teacher_id,
				room,
				day_of_week,
				start_time,
				end_time,
				week_type,
				semester
			FROM schedule_items
			WHERE group_id = $1 AND week_type = $2 AND semester = $3 AND day_of_week = $4 AND start_time = $5`
	var scheduleItem domain.ScheduleItem
	err := r.db.QueryRow(ctx, query, groupID, weekType, semester, day_of_week, startTime).Scan(
		&scheduleItem.ID,
		&scheduleItem.GroupID,
		&scheduleItem.SubjectID,
		&scheduleItem.TeacherID,
		&scheduleItem.Room,
		&scheduleItem.DayOfWeek,
		&scheduleItem.StartTime,
		&scheduleItem.EndTime,
		&scheduleItem.WeekType,
		&scheduleItem.Semester,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &scheduleItem, nil
}

func (s *ScheduleItemRepo) DeleteScheduleItem(id uint64) error {
	const op = "repository.psql.DeleteScheduleItem"

	const query = `
			DELETE FROM schedule_items
			WHERE id = $1`

	_, err := s.db.Exec(context.Background(), query, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%s: %w", op, err)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

// Получение расписания преподавателя по teacher_id, week_type и semester
func (r *ScheduleItemRepo) GetScheduleItemsByTeacher(teacherID uint64, weekType, semester string) ([]domain.ScheduleItem, error) {
	ctx := context.Background()
	const op = "repository.psql.GetScheduleItemsByTeacher"

	const query = `
			SELECT
				id,
				group_id,
				subject_id,
				teacher_id,
				room,
				day_of_week,
				start_time,
				end_time,
				week_type,
				semester
			FROM schedule_items
			WHERE teacher_id = $1 AND week_type = $2 AND semester = $3
			ORDER BY day_of_week, start_time`

	rows, err := r.db.Query(ctx, query, teacherID, weekType, semester)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	items, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.ScheduleItem])
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return items, nil
}

// Получение расписания группы по group_id, week_type и semester
func (r *ScheduleItemRepo) GetScheduleItemsByGroup(groupID uint64, weekType, semester string) ([]domain.ScheduleItem, error) {
	ctx := context.Background()
	const op = "repository.psql.GetScheduleItemsByGroup"

	const query = `
			SELECT
				id,
				group_id,
				subject_id,
				teacher_id,
				room,
				day_of_week,
				start_time,
				end_time,
				week_type,
				semester
			FROM schedule_items
			WHERE group_id = $1 AND week_type = $2 AND semester = $3
			ORDER BY day_of_week, start_time`

	rows, err := r.db.Query(ctx, query, groupID, weekType, semester)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	items, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.ScheduleItem])
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return items, nil
}

func (s *ScheduleItemRepo) UpdateScheduleItem(scheduleItem *domain.ScheduleItem) error {
	const op = "repository.psql.UpdateScheduleItem"

	const query = `
			UPDATE schedule_items
			SET room = $1,
				week_type = $2,
				semester = $3,
				day_of_week = $4,
				start_time = $5,
				end_time = $6,
				group_id = $7,
				subject_id = $8,
				teacher_id = $9
			WHERE id = $10`

	_, err := s.db.Exec(context.Background(), query, scheduleItem.Room, scheduleItem.WeekType, scheduleItem.Semester, scheduleItem.DayOfWeek, scheduleItem.StartTime, scheduleItem.EndTime, scheduleItem.GroupID, scheduleItem.SubjectID, scheduleItem.TeacherID, scheduleItem.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%s: %w", op, err)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
