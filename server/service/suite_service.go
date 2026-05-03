package service

import (
	"errors"

	"zest-server/dto"
	"zest-server/model"
	"zest-server/repository"

	"gorm.io/gorm"
)

type SuiteService struct {
	repo     *repository.SuiteRepo
	caseRepo *repository.CaseRepo
}

func NewSuiteService(repo *repository.SuiteRepo, caseRepo *repository.CaseRepo) *SuiteService {
	return &SuiteService{repo: repo, caseRepo: caseRepo}
}

func (s *SuiteService) List(userID uint) ([]model.TestSuite, error) {
	return s.repo.List(userID)
}

func (s *SuiteService) GetByID(id, userID uint) (*model.TestSuite, error) {
	suite, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("suite not found")
	}
	if suite.UserID != userID {
		return nil, errors.New("permission denied")
	}
	return suite, nil
}

func (s *SuiteService) Create(req *dto.CreateSuiteReq, userID uint) (*model.TestSuite, error) {
	suite := &model.TestSuite{
		Name: req.Name, Description: req.Description, UserID: userID,
	}
	if req.FailFast != nil {
		suite.FailFast = *req.FailFast
	}
	return suite, s.repo.Create(suite)
}

func (s *SuiteService) Update(id, userID uint, req *dto.UpdateSuiteReq) (*model.TestSuite, error) {
	suite, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("suite not found")
		}
		return nil, err
	}
	if suite.UserID != userID {
		return nil, errors.New("permission denied")
	}
	if req.Name != nil {
		suite.Name = *req.Name
	}
	if req.Description != nil {
		suite.Description = *req.Description
	}
	if req.FailFast != nil {
		suite.FailFast = *req.FailFast
	}
	return suite, s.repo.Update(suite)
}

func (s *SuiteService) Delete(id, userID uint) error {
	suite, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("suite not found")
		}
		return err
	}
	if suite.UserID != userID {
		return errors.New("permission denied")
	}
	return s.repo.Delete(id)
}

func (s *SuiteService) AddCase(suiteID, caseID, userID uint, order int) error {
	suite, err := s.repo.FindByID(suiteID)
	if err != nil {
		return errors.New("suite not found")
	}
	if suite.UserID != userID {
		return errors.New("permission denied")
	}
	_, err = s.caseRepo.FindByID(caseID)
	if err != nil {
		return errors.New("case not found")
	}
	return s.repo.AddCase(suiteID, caseID, order)
}

func (s *SuiteService) RemoveCase(suiteID, caseID, userID uint) error {
	suite, err := s.repo.FindByID(suiteID)
	if err != nil {
		return errors.New("suite not found")
	}
	if suite.UserID != userID {
		return errors.New("permission denied")
	}
	return s.repo.RemoveCase(suiteID, caseID)
}
