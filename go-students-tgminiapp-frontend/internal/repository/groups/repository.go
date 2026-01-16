package groups

import (
	"context"
	"errors"
	"fmt"
	"s2e2-s3e1/go-students-tgminiapp-frontend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type GroupsRepo struct {
	db *pgxpool.Pool
}

func NewRepo(db *pgxpool.Pool) *GroupsRepo {
	return &GroupsRepo{db: db}
}

var (
	ErrUserNotFound = errors.New("user not found")
	ErrUserExists   = errors.New("user already exists")
)

func (r *GroupsRepo) GetGroupByCode(code string) (*domain.Group, error) {
	const op = "repository.psql.GetUserByEmail"

	const query = `
			SELECT
				id,
				code
			FROM student_groups
			WHERE code = $1`

	row := r.db.QueryRow(context.Background(), query, code)

	var sg domain.Group

	err := row.Scan(
		&sg.ID,
		&sg.Code,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, ErrUserNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &sg, nil
}

func (r *GroupsRepo) GetGroupByID(id uint64) (*domain.Group, error) {
	const op = "repository.psql.GetGroupByID"

	const query = `
			SELECT
				id,
				code
			FROM student_groups
			WHERE id = $1`

	row := r.db.QueryRow(context.Background(), query, id)

	var sg domain.Group

	err := row.Scan(
		&sg.ID,
		&sg.Code,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, ErrUserNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &sg, nil
}

func (r *GroupsRepo) GetAllGroups() ([]domain.Group, error) {
	ctx := context.Background()
	const op = "repository.psql.GetAllUsers"

	const query = `SELECT * FROM student_groups`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	groups, err := pgx.CollectRows(
		rows,
		pgx.RowToStructByName[domain.Group],
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return groups, nil
}

func (r *GroupsRepo) DeleteGroup(id uint64) error {
	const op = "repository.psql.DeleteGroup"

	const query = `
			DELETE FROM student_groups
			WHERE id = $1`

	_, err := r.db.Exec(context.Background(), query, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%s: %w", op, ErrUserNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *GroupsRepo) SaveGroup(code string) error {
	ctx := context.Background()
	const op = "repository.psql.SaveUser"

	const query = `
			INSERT INTO student_groups (code)
			VALUES ($1)`

	_, err := r.db.Exec(ctx, query, code)
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			return fmt.Errorf("%s: %w", op, ErrUserExists)
		}

		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *GroupsRepo) UpdateGroup(id uint64, code string) error {
	ctx := context.Background()
	const op = "repository.psql.SaveUser"

	const query = `
				UPDATE student_groups
				SET 
					code = @code
				WHERE id = @id
			`

	args := pgx.NamedArgs{
		"id":   id,
		"code": code,
	}

	_, err := r.db.Exec(ctx, query, args)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%s: %w", op, ErrUserNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
