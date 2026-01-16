package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/mail"
	"regexp"
	"s2e2-s3e1/go-students-tgminiapp-frontend/internal/domain"
	repository "s2e2-s3e1/go-students-tgminiapp-frontend/internal/repository/user"
	"strings"
	"time"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo *repository.Repo
	log  *zap.Logger
}

func NeUserService(repo *repository.Repo, log *zap.Logger) *UserService {
	return &UserService{
		repo: repo,
		log:  log,
	}
}

func (s *UserService) Login(email, password string) (*domain.User, error) {
	ctx := context.Background()
	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		s.log.Info("db err", zap.Error(err))
		return nil, err
	}

	err = s.CheckPassword(password, user.PasswordHash)
	if err != nil {
		s.log.Info("incorrect password", zap.Error(err))
		return nil, err
	}

	s.log.Info("got user", zap.String("email", email))

	return user, nil
}

func (s *UserService) GetAllUsers() ([]domain.User, error) {
	return s.repo.GetAllUsers()
}

func (s *UserService) GetUsersOrderBy(order int) ([]domain.User, error) {
	return s.repo.GetAllUsersOrdered(order)
}

func (s *UserService) GetStudentsByGroup(code string) ([]domain.UserWithGroup, error) {
	return s.repo.GetStudentByGroup(code)
}

func (s *UserService) GetStudentsWithoutGroup() ([]domain.UserWithGroup, error) {
	return s.repo.GetStudentWithoutGoup()
}

func (s *UserService) GetUserByEmail(email string) (*domain.User, error) {
	return s.repo.GetUserByEmail(context.Background(), email)
}

func (s *UserService) GetAllTeachers() ([]domain.User, error) {
	return s.repo.GetAllTeachers()
}

func (s *UserService) GetUsersWithFilterOrdered(
	order int,
	searchQuery, role string,
	createdFrom *time.Time,
	createdTo *time.Time,
	loginFrom *time.Time,
	loginTo *time.Time,
) ([]domain.UserWithGroup, error) {
	var dbRole string
	switch role {
	case "Студент":
		dbRole = "student"
	case "Преподаватель":
		dbRole = "teacher"
	case "Админ":
		dbRole = "admin"
	}
	return s.repo.GetUsersWithFilterOrdered(
		order,
		searchQuery,
		dbRole,
		createdFrom,
		createdTo,
		loginFrom,
		loginTo,
	)
}

func (s *UserService) GetUserByID(id uint64) (*domain.User, error) {
	return s.repo.GetUserByID(context.Background(), id)
}

func (s *UserService) UpdateUser(id uint64, user *domain.User) error {
	fmt.Println(user.Role)
	switch user.Role {
	case "Студент":
		user.Role = "student"
	case "Преподаватель":
		user.Role = "teacher"
	}

	hashPassword, err := s.HashPassword(user.PasswordHash)
	if err != nil {
		return err
	}
	user.PasswordHash = hashPassword

	return s.repo.UpdateUser(context.Background(), id, user)
}

func (s *UserService) DeleteUser(id uint64) error {
	return s.repo.DeleteUser(context.Background(), id)
}

func (s *UserService) CreateUser(username, password, email, phone, role string, group_id *uint64) error {
	var dbRole string
	switch role {
	case "Студент":
		dbRole = "student"
	case "Преподаватель":
		dbRole = "teacher"
	}

	hashPassword, err := s.HashPassword(password)
	if err != nil {
		return err
	}

	user := &domain.User{
		Username:     username,
		PasswordHash: hashPassword,
		Email:        email,
		PhoneNumber:  phone,
		GroupID:      group_id,
		Role:         dbRole,
	}
	return s.repo.SaveUser(context.Background(), user)
}

func (s *UserService) ParseUsersFromJSON(jsonData string) error {
	var users []*domain.User
	err := json.Unmarshal([]byte(jsonData), &users)
	if err != nil {
		return fmt.Errorf("ошибка парсинга JSON: %w", err)
	}
	fmt.Println(users)

	for _, user := range users {
		err := s.repo.SaveUser(context.Background(), user)
		if err != nil {
			return err
		}
	}

	return nil
}

func (s *UserService) ValidateEmail(email string) (string, error) {
	addr, err := mail.ParseAddress(email)
	if err != nil {
		return "", err
	}

	return addr.Address, nil
}

func (s *UserService) ValidatePhoneNumber(phoneNumber string) error {
	pattern := `^\+7\s?\(\d{3}\)\s?\d{3}-\d{2}-\d{2}$`
	matched, err := regexp.MatchString(pattern, phoneNumber)
	if err != nil {
		return err
	}
	if !matched {
		return fmt.Errorf("does not match format +7 (XXX) XXX-XX-XX")
	}
	return nil
}

func (s *UserService) ValidatePassword(password string) error {
	// 1. Длина ≥ 12 символов
	if len(password) < 12 {
		return fmt.Errorf("password must be at least 12 characters long")
	}

	// 2. Заглавные буквы
	if !regexp.MustCompile(`[A-Z]`).MatchString(password) {
		return fmt.Errorf("password must contain uppercase letters")
	}

	// 3. Строчные буквы
	if !regexp.MustCompile(`[a-z]`).MatchString(password) {
		return fmt.Errorf("password must contain lowercase letters")
	}
	// 4. Цифры
	if !regexp.MustCompile(`\d`).MatchString(password) {
		return fmt.Errorf("password must contain digits")
	}
	// 5. Спецсимволы
	if !regexp.MustCompile(`[^A-Za-z0-9]`).MatchString(password) {
		return fmt.Errorf("password must contain special characters")
	}

	// 6. Запрещённые слова (упрощённо)
	bannedWords := []string{"password", "123456", "qwerty", "admin"}
	lowerPass := strings.ToLower(password)
	for _, word := range bannedWords {
		if strings.Contains(lowerPass, word) {
			return fmt.Errorf("password contains banned word: %s", word)
		}
	}

	return nil
}

func (s *UserService) HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func (s *UserService) CheckPassword(password, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
