package groups

import (
	"encoding/json"
	"fmt"
	"s2e2-s3e1/go-students-tgminiapp-frontend/internal/domain"
	"s2e2-s3e1/go-students-tgminiapp-frontend/internal/repository/groups"

	"go.uber.org/zap"
)

type GroupsService struct {
	repo *groups.GroupsRepo
	log  *zap.Logger
}

func NewUserService(repo *groups.GroupsRepo, log *zap.Logger) *GroupsService {
	return &GroupsService{
		repo: repo,
		log:  log,
	}
}

func (s *GroupsService) GetAllGroups() ([]domain.Group, error) {
	return s.repo.GetAllGroups()
}

func (s *GroupsService) GetGroupByCode(code string) (*domain.Group, error) {
	return s.repo.GetGroupByCode(code)
}

func (s *GroupsService) GetGroupByID(id uint64) (*domain.Group, error) {
	return s.repo.GetGroupByID(id)
}

func (s *GroupsService) SaveGroup(code string) error {
	return s.repo.SaveGroup(code)
}

func (s *GroupsService) Update(id uint64, code string) error {
	return s.repo.UpdateGroup(id, code)
}

func (s *GroupsService) Delete(id uint64) error {
	return s.repo.DeleteGroup(id)
}

func (s *GroupsService) ParseGroupsFromJSON(jsonData string) error {
	var groups []*domain.Group
	err := json.Unmarshal([]byte(jsonData), &groups)
	if err != nil {
		return fmt.Errorf("ошибка парсинга JSON: %w", err)
	}

	for _, group := range groups {
		err := s.repo.SaveGroup(group.Code)
		if err != nil {
			return err
		}
	}

	return nil
}
