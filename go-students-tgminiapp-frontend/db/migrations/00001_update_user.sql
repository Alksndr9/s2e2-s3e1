-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS student_groups (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    username TEXT UNIQUE NOT NULL,
    group_id BIGINT REFERENCES student_groups(id),
    password_hash VARCHAR(256) NOT NULL,
    email TEXT UNIQUE NOT NULL,
    phone_number VARCHAR(20) NOT NULL,
    role VARCHAR(20) NOT NULL CHECK (role IN ('student', 'teacher', 'admin')),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    last_login TIMESTAMP NULL
);

CREATE TABLE subjects (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name TEXT NOT NULL,
    code TEXT NOT NULL UNIQUE
);

CREATE TABLE teacher_subjects (
    teacher_id BIGINT REFERENCES users(id),
    subject_id BIGINT REFERENCES subjects(id),
    PRIMARY KEY (teacher_id, subject_id)
);

CREATE TABLE schedule_items (
    id SERIAL PRIMARY KEY,
    group_id BIGINT NOT NULL REFERENCES student_groups(id),
    subject_id BIGINT NOT NULL REFERENCES subjects(id),
    teacher_id BIGINT NOT NULL REFERENCES users(id),
    room TEXT NOT NULL,
    day_of_week INT NOT NULL CHECK (day_of_week BETWEEN 1 AND 7),
    start_time TEXT NOT NULL, -- '09:00'
    end_time TEXT NOT NULL,
    week_type TEXT NOT NULL CHECK (week_type IN ('even', 'odd', 'both')),
    semester TEXT NOT NULL DEFAULT 'current'
);
-- +goose StatementEnd
-- +goose Down

-- +goose StatementBegin
DROP TABLE IF EXISTS student_groups;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS subjects;
DROP TABLE IF EXISTS teacher_subjects;
DROP TABLE IF EXISTS schedule_items;
-- +goose StatementEnd