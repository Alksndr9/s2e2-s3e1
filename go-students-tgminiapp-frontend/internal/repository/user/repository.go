package repository

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"s2e2-s3e1/go-students-tgminiapp-frontend/internal/domain"
	"s2e2-s3e1/go-students-tgminiapp-frontend/internal/infrastructure/db/pgxutils"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrUserExists   = errors.New("user already exists")
)

type Repo struct {
	db *pgxpool.Pool
}

func NewRepo(db *pgxpool.Pool) *Repo {
	return &Repo{db: db}
}

func (r *Repo) SaveUser(ctx context.Context, user *domain.User) error {
	const op = "repository.psql.SaveUser"

	const query = `
			INSERT INTO users (
				username,
				password_hash,
				email,
				phone_number,
				group_id,
				role
			)
			VALUES (
				@username,
				@password_hash,
				@email,
				@phone_number,
				@group_id,
				@role
			)`

	args := pgxutils.UserArgs(user)

	_, err := r.db.Exec(ctx, query, args)
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			return fmt.Errorf("%s: %w", op, ErrUserExists)
		}

		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repo) GetUserByID(ctx context.Context, id uint64) (*domain.User, error) {
	const op = "repository.psql.GetUserByEmail"

	const query = `
			SELECT 
				id,
				username,
				password_hash,
				email,
				group_id,
				phone_number,
				role,
				created_at,
				last_login
			FROM users
			WHERE id = $1`

	row := r.db.QueryRow(ctx, query, id)

	var u domain.User

	err := row.Scan(
		&u.ID,
		&u.Username,
		&u.PasswordHash,
		&u.Email,
		&u.GroupID,
		&u.PhoneNumber,
		&u.Role,
		&u.CreatedAt,
		&u.LastLogin,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, ErrUserNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &u, nil
}

func (r *Repo) UpdateUser(ctx context.Context, id uint64, user *domain.User) error {
	const op = "repository.psql.UpdateUser"

	const query = `
			UPDATE users
			SET 
				username = @username,
				password_hash = @password_hash,
				email = @email,
				phone_number = @phone_number,
				group_id = @group_id,
				role = @role
			WHERE id = @id`

	args := pgxutils.UserArgs(user)
	args["id"] = id

	_, err := r.db.Exec(ctx, query, args)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%s: %w", op, ErrUserNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repo) DeleteUser(ctx context.Context, id uint64) error {
	const op = "repository.psql.DeleteUser"

	// Удаляем связанные записи из schedule_items (если пользователь - преподаватель)
	const deleteScheduleItems = `DELETE FROM schedule_items WHERE teacher_id = $1`
	_, err := r.db.Exec(ctx, deleteScheduleItems, id)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	// Удаляем связи с предметами (если пользователь - преподаватель)
	const deleteTeacherSubjects = `DELETE FROM teacher_subjects WHERE teacher_id = $1`
	_, err = r.db.Exec(ctx, deleteTeacherSubjects, id)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	// Удаляем самого пользователя
	const query = `DELETE FROM users WHERE id = $1`
	_, err = r.db.Exec(ctx, query, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%s: %w", op, ErrUserNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repo) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	const op = "repository.psql.GetUserByEmail"

	const query = `
			SELECT 
				id,
				username,
				password_hash,
				email,
				group_id,
				phone_number,
				role,
				created_at,
				last_login
			FROM users
			WHERE email = $1`

	row := r.db.QueryRow(ctx, query, email)

	var u domain.User

	err := row.Scan(
		&u.ID,
		&u.Username,
		&u.PasswordHash,
		&u.Email,
		&u.GroupID,
		&u.PhoneNumber,
		&u.Role,
		&u.CreatedAt,
		&u.LastLogin,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, ErrUserNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &u, nil
}

func (r *Repo) GetAllUsers() ([]domain.User, error) {
	ctx := context.Background()
	const op = "repository.psql.GetAllUsers"

	const query = `SELECT * FROM users`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	users, err := pgx.CollectRows(
		rows,
		pgx.RowToStructByName[domain.User],
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return users, nil
}

func (r *Repo) GetAllUsersOrdered(order int) ([]domain.User, error) {
	ctx := context.Background()
	const op = "repository.psql.GetAllUsers"

	var columnName string
	abs := int(math.Abs(float64(order)))

	switch abs {
	case 1:
		columnName = "id"
	case 2:
		columnName = "username"
	case 3:
		columnName = "email"
	case 4:
		columnName = "phone_number"
	case 5:
		columnName = "role"
	case 6:
		columnName = "created_at"
	case 7:
		columnName = "last_login"
	case 8:
		columnName = "password_hash"
	}

	var query string

	if order > 0 {
		query = fmt.Sprintf("SELECT * FROM users ORDER BY %s", columnName)
	} else {
		query = fmt.Sprintf("SELECT * FROM users ORDER BY %s DESC", columnName)
	}

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	users, err := pgx.CollectRows(
		rows,
		pgx.RowToStructByName[domain.User],
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return users, nil
}

func (r *Repo) GetUsersWithFilterOrdered(
	order int,
	searchQuery, role string,
	createdFrom *time.Time,
	createdTo *time.Time,
	loginFrom *time.Time,
	loginTo *time.Time,
) ([]domain.UserWithGroup, error) {
	query := `
				SELECT 
					u.id,
					u.username,
					u.password_hash,
					u.email,
					u.phone_number,
					u.role,
					u.created_at,
					u.last_login,
					u.group_id,
					g.code AS group_code
				FROM users u
				LEFT JOIN student_groups g ON u.group_id = g.id
				WHERE (
					$1 = ''
					OR (
						u.username ILIKE '%' || $1 || '%'
						OR u.email ILIKE '%' || $1 || '%'
						OR u.phone_number ILIKE '%' || $1 || '%'
						OR CAST(u.id AS TEXT) ILIKE '%' || $1 || '%'
						OR g.code ILIKE '%' || $1 || '%'
					)
				)
				AND ($2 = '' OR u.role = $2)
				AND ($3::TIMESTAMPTZ IS NULL OR u.created_at >= $3)
				AND ($4::TIMESTAMPTZ IS NULL OR u.created_at <= $4)
				AND ($5::TIMESTAMPTZ IS NULL OR u.last_login >= $5)
				AND ($6::TIMESTAMPTZ IS NULL OR u.last_login <= $6)
			`

	var columnName string
	abs := int(math.Abs(float64(order)))

	switch abs {
	case 1:
		columnName = "id"
	case 2:
		columnName = "username"
	case 3:
		columnName = "email"
	case 4:
		columnName = "phone_number"
	case 5:
		columnName = "role"
	case 6:
		columnName = "created_at"
	case 7:
		columnName = "last_login"
	case 8:
		columnName = "password_hash"
	case 9:
		columnName = "group_code"
	}

	if order > 0 {
		query = fmt.Sprintf("%s ORDER BY %s", query, columnName)
	} else {
		query = fmt.Sprintf("%s ORDER BY %s DESC", query, columnName)
	}

	rows, err := r.db.Query(
		context.Background(),
		query,
		searchQuery,
		role,
		createdFrom,
		createdTo,
		loginFrom,
		loginTo,
	)
	if err != nil {
		return nil, err
	}

	users, err := pgx.CollectRows(
		rows,
		pgx.RowToStructByName[domain.UserWithGroup],
	)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}

	return users, nil
}

func (r *Repo) GetStudentByGroup(code string) ([]domain.UserWithGroup, error) {
	query := `
				SELECT 
					u.id,
					u.username,
					u.email,
					u.phone_number,
					u.role,
					u.created_at,
					u.last_login,
					u.group_id,
					u.password_hash,
					g.code AS group_code
				FROM users u
				LEFT JOIN student_groups g ON u.group_id = g.id
				WHERE u.role = 'student' AND g.code = $1
			`

	rows, err := r.db.Query(
		context.Background(),
		query,
		code,
	)
	if err != nil {
		return nil, err
	}

	users, err := pgx.CollectRows(
		rows,
		pgx.RowToStructByName[domain.UserWithGroup],
	)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}

	return users, nil
}

func (r *Repo) GetStudentWithoutGoup() ([]domain.UserWithGroup, error) {
	query := `
				SELECT 
					u.id,
					u.username,
					u.email,
					u.phone_number,
					u.role,
					u.created_at,
					u.last_login,
					u.group_id,
					u.password_hash,
					g.code AS group_code
				FROM users u
				LEFT JOIN student_groups g ON u.group_id = g.id
				WHERE u.role = 'student' AND u.group_id IS NULL
			`

	rows, err := r.db.Query(
		context.Background(),
		query,
	)
	if err != nil {
		return nil, err
	}

	users, err := pgx.CollectRows(
		rows,
		pgx.RowToStructByName[domain.UserWithGroup],
	)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}

	return users, nil
}

func (r *Repo) GetAllTeachers() ([]domain.User, error) {
	ctx := context.Background()
	const op = "repository.psql.GetAllTeachers"

	const query = `SELECT * FROM users WHERE role = 'teacher'`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	users, err := pgx.CollectRows(
		rows,
		pgx.RowToStructByName[domain.User],
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return users, nil
}
