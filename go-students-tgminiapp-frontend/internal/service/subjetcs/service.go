package subjects_service

import (
	"encoding/json"
	"fmt"
	"s2e2-s3e1/go-students-tgminiapp-frontend/internal/domain"
	subjects "s2e2-s3e1/go-students-tgminiapp-frontend/internal/repository/subjetcs"

	"go.uber.org/zap"
)

type SubjectsService struct {
	repo *subjects.SubjectsRepo
	log  *zap.Logger
}

func NewUserService(repo *subjects.SubjectsRepo, log *zap.Logger) *SubjectsService {
	return &SubjectsService{
		repo: repo,
		log:  log,
	}
}

func (s *SubjectsService) GetAllSubjects() ([]domain.Subject, error) {
	return s.repo.GetAllSubjects()
}

// func (s *SubjectsService) GetGroupByCode(code string) (*domain.Group, error) {
// 	return s.repo.GetGroupByCode(code)
// }

func (s *SubjectsService) SaveSubject(name, code string) error {
	return s.repo.SaveSubject(name, code)
}

// func (s *SubjectsService) Update(id uint64, code string) error {
// 	return s.repo.UpdateGroup(id, code)
// }

func (s *SubjectsService) Delete(id uint64) error {
	return s.repo.DeleteSubject(id)
}

func (s *SubjectsService) AddTeacherToSubject(idSubject, idTeacher uint64) error {
	return s.repo.SaveSubjectTeacherLink(idTeacher, idSubject)
}

func (s *SubjectsService) GetTeachersBySubjectID(subjectID uint64) ([]domain.User, error) {
	return s.repo.GetTeachersBySubjectID(subjectID)
}

func (s *SubjectsService) RemoveTeacherFromSubject(teacherID, subjectID uint64) error {
	return s.repo.RemoveTeacherFromSubject(teacherID, subjectID)
}

func (s *SubjectsService) GetTeachersBySubjectName(subjectName string) ([]domain.User, error) {
	subject, err := s.repo.GetSubjectByName(subjectName)
	if err != nil {
		return nil, err
	}
	return s.repo.GetTeachersBySubjectID(subject.ID)
}

func (s *SubjectsService) GetSubjectByName(name string) (*domain.Subject, error) {
	return s.repo.GetSubjectByName(name)
}

func (s *SubjectsService) GetSubjectByID(id uint64) (domain.Subject, error) {
	return s.repo.GetSubjectByID(id)
}

func (s *SubjectsService) UpdateSubject(id uint64, name, code string) error {
	return s.repo.UpdateSubject(id, name, code)
}

func (s *SubjectsService) ParseSubjectsFromJSON(jsonData string) error {
	var subjects []*domain.Subject
	err := json.Unmarshal([]byte(jsonData), &subjects)
	if err != nil {
		return fmt.Errorf("ошибка парсинга JSON: %w", err)
	}

	for _, subject := range subjects {
		err := s.repo.SaveSubject(subject.Name, subject.Code)
		if err != nil {
			return err
		}
	}

	return nil
}
