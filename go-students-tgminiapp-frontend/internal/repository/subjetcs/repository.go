package subjects

import (
	"context"
	"errors"
	"fmt"
	"s2e2-s3e1/go-students-tgminiapp-frontend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SubjectsRepo struct {
	db *pgxpool.Pool
}

func NewRepo(db *pgxpool.Pool) *SubjectsRepo {
	return &SubjectsRepo{db: db}
}

var (
	ErrSubjectNotFound = errors.New("subject not found")
	ErrSubjectExists   = errors.New("subject already exists")
)

func (r *SubjectsRepo) GetSubjectByCode(code string) (*domain.Subject, error) {
	const op = "repository.psql.GetSubjectByCode"

	const query = `
			SELECT
				id,
				name,
				code
			FROM subjects
			WHERE code = $1`

	row := r.db.QueryRow(context.Background(), query, code)

	var subject domain.Subject

	err := row.Scan(
		&subject.ID,
		&subject.Name,
		&subject.Code,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, ErrSubjectNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &subject, nil
}

func (r *SubjectsRepo) GetAllSubjects() ([]domain.Subject, error) {
	ctx := context.Background()
	const op = "repository.psql.GetAllSubjects"

	const query = `SELECT * FROM subjects`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	subjects, err := pgx.CollectRows(
		rows,
		pgx.RowToStructByName[domain.Subject],
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return subjects, nil
}

func (r *SubjectsRepo) DeleteSubject(id uint64) error {
	const op = "repository.psql.DeleteSubject"

	ctx := context.Background()

	// Удаляем связанные записи из schedule_items
	const deleteScheduleItems = `DELETE FROM schedule_items WHERE subject_id = $1`
	_, err := r.db.Exec(ctx, deleteScheduleItems, id)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	// Удаляем связи с преподавателями
	const deleteTeacherSubjects = `DELETE FROM teacher_subjects WHERE subject_id = $1`
	_, err = r.db.Exec(ctx, deleteTeacherSubjects, id)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	// Удаляем сам предмет
	const query = `DELETE FROM subjects WHERE id = $1`
	_, err = r.db.Exec(ctx, query, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%s: %w", op, ErrSubjectNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *SubjectsRepo) SaveSubject(name, code string) error {
	ctx := context.Background()
	const op = "repository.psql.SaveSubject"

	const query = `
			INSERT INTO subjects (name, code)
			VALUES ($1, $2)`

	_, err := r.db.Exec(ctx, query, name, code)
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			return fmt.Errorf("%s: %w", op, ErrSubjectExists)
		}

		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *SubjectsRepo) UpdateSubject(id uint64, name, code string) error {
	ctx := context.Background()
	const op = "repository.psql.UpdateSubject"

	const query = `
				UPDATE subjects
				SET
					name = @name,
					code = @code
				WHERE id = @id
			`

	args := pgx.NamedArgs{
		"id":   id,
		"name": name,
		"code": code,
	}

	_, err := r.db.Exec(ctx, query, args)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%s: %w", op, ErrSubjectNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

// Создает связь между дисциплинной и преподавателем
func (r *SubjectsRepo) SaveSubjectTeacherLink(teacher_id, subject_id uint64) error {
	const op = "repository.psql.SaveSubjectTeacherLink"

	const query = `
			INSERT INTO teacher_subjects (teacher_id, subject_id)
			VALUES ($1, $2)`

	_, err := r.db.Exec(context.Background(), query, teacher_id, subject_id)
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			return fmt.Errorf("%s: %w", op, ErrSubjectExists)
		}

		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *SubjectsRepo) GetTeachersBySubjectID(subjectID uint64) ([]domain.User, error) {
	const op = "repository.psql.GetTeachersBySubjectID"

	const query = `
			SELECT u.id, u.username, u.email, u.phone_number, u.role, u.group_id, u.password_hash, u.created_at, u.last_login
			FROM users u
			JOIN teacher_subjects ts ON u.id = ts.teacher_id
			WHERE ts.subject_id = $1`

	rows, err := r.db.Query(context.Background(), query, subjectID)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	teachers, err := pgx.CollectRows(
		rows,
		pgx.RowToStructByName[domain.User],
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return teachers, nil
}

func (r *SubjectsRepo) RemoveTeacherFromSubject(teacherID, subjectID uint64) error {
	const op = "repository.psql.RemoveTeacherFromSubject"

	const query = `
			DELETE FROM teacher_subjects
			WHERE teacher_id = $1 AND subject_id = $2`

	_, err := r.db.Exec(context.Background(), query, teacherID, subjectID)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *SubjectsRepo) GetSubjectByName(name string) (*domain.Subject, error) {
	const op = "repository.psql.GetSubjectByName"

	const query = `
			SELECT
				id,
				name,
				code
			FROM subjects
			WHERE name = $1`

	row := r.db.QueryRow(context.Background(), query, name)

	var subject domain.Subject

	err := row.Scan(
		&subject.ID,
		&subject.Name,
		&subject.Code,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, ErrSubjectNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &subject, nil
}

func (r *SubjectsRepo) GetSubjectByID(id uint64) (domain.Subject, error) {
	const op = "repository.psql.GetSubjectByID"

	const query = `
			SELECT
				id,
				name,
				code
			FROM subjects
			WHERE id = $1`

	row := r.db.QueryRow(context.Background(), query, id)

	var subject domain.Subject

	err := row.Scan(
		&subject.ID,
		&subject.Name,
		&subject.Code,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Subject{}, fmt.Errorf("%s: %w", op, ErrSubjectNotFound)
		}
		return domain.Subject{}, fmt.Errorf("%s: %w", op, err)
	}

	return subject, nil
}
