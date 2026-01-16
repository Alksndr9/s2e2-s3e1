package domain

import "time"

type User struct {
	ID           uint64     `db:"id" json:"id"`
	Username     string     `db:"username" json:"username"`
	PasswordHash string     `db:"password_hash" json:"password"`
	Email        string     `db:"email" json:"email"`
	GroupID      *uint64    `db:"group_id" json:"group_id"`
	PhoneNumber  string     `db:"phone_number" json:"phone_number"`
	Role         string     `db:"role" json:"role"`
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`
	LastLogin    *time.Time `db:"last_login" json:"last_login"`
}

type UserWithGroup struct {
	ID           uint64     `db:"id" json:"id"`
	Username     string     `db:"username" json:"username"`
	PasswordHash string     `db:"password_hash" json:"password"`
	Email        string     `db:"email" json:"email"`
	GroupID      *uint64    `db:"group_id" json:"group_id"`
	GroupCode    *string    `db:"group_code" json:"group_code"` // ← только здесь
	PhoneNumber  string     `db:"phone_number" json:"phone_number"`
	Role         string     `db:"role" json:"role"`
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`
	LastLogin    *time.Time `db:"last_login" json:"last_login"`
}

type Group struct {
	ID   uint64 `db:"id" json:"id"`
	Code string `db:"code" json:"code"`
}

type Subject struct {
	ID   uint64 `db:"id" json:"id"`
	Name string `db:"name" json:"name"`
	Code string `db:"code" json:"code"`
}

type ScheduleItem struct {
	ID        uint64 `db:"id" json:"id"`
	GroupID   uint64 `db:"group_id" json:"group_id"`
	SubjectID uint64 `db:"subject_id" json:"subject_id"`
	TeacherID uint64 `db:"teacher_id" json:"teacher_id"`
	Room      string `db:"room" json:"room"`
	DayOfWeek int    `db:"day_of_week" json:"day_of_week"`
	StartTime string `db:"start_time" json:"start_time"`
	EndTime   string `db:"end_time" json:"end_time"`
	WeekType  string `db:"week_type" json:"week_type"`
	Semester  string `db:"semester" json:"semester"`
}
