package service

import (
	"errors"

	"zest-server/dto"
	"zest-server/model"
	"zest-server/repository"

	"gorm.io/gorm"
)

type CaseService struct {
	repo *repository.CaseRepo
}

func NewCaseService(repo *repository.CaseRepo) *CaseService {
	return &CaseService{repo: repo}
}

func (s *CaseService) List(userID uint, search string, page, pageSize int) ([]model.TestCase, int64, error) {
	offset := (page - 1) * pageSize
	return s.repo.List(userID, search, offset, pageSize)
}

func (s *CaseService) FindByID(id uint, userID uint) (*model.TestCase, error) {
	tc, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("test case not found")
		}
		return nil, err
	}
	if tc.UserID != userID {
		return nil, errors.New("permission denied")
	}
	return tc, nil
}

func (s *CaseService) Create(req *dto.CreateCaseReq, userID uint) (*model.TestCase, error) {
	tc := &model.TestCase{UserID: userID}
	s.fillCase(tc, req)
	return tc, s.repo.Create(tc)
}

func (s *CaseService) Update(id, userID uint, req *dto.UpdateCaseReq) (*model.TestCase, error) {
	tc, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("test case not found")
		}
		return nil, err
	}
	if tc.UserID != userID {
		return nil, errors.New("permission denied")
	}
	s.patchCase(tc, req)
	return tc, s.repo.Update(tc)
}

func (s *CaseService) Delete(id, userID uint) error {
	tc, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("test case not found")
		}
		return err
	}
	if tc.UserID != userID {
		return errors.New("permission denied")
	}
	return s.repo.Delete(id)
}

func (s *CaseService) fillCase(tc *model.TestCase, req *dto.CreateCaseReq) {
	tc.CaseKey = req.CaseKey
	tc.Name = req.Name
	tc.Description = req.Description
	tc.BaseURL = req.BaseURL
	if tc.BaseURL == "" {
		tc.BaseURL = "http://localhost"
	}
	tc.Protocol = req.Protocol
	if tc.Protocol == "" {
		tc.Protocol = "http"
	}
	tc.Method = req.Method
	tc.Path = req.Path
	tc.Headers = req.Headers
	tc.Body = req.Body
	tc.BodyType = req.BodyType
	if tc.BodyType == "" {
		tc.BodyType = "json"
	}
	tc.Variables = req.Variables
	tc.ValidateRules = req.ValidateRules
	tc.ExtractRules = req.ExtractRules
	tc.Needs = req.Needs
}

func (s *CaseService) patchCase(tc *model.TestCase, req *dto.UpdateCaseReq) {
	if req.Name != nil {
		tc.Name = *req.Name
	}
	if req.Description != nil {
		tc.Description = *req.Description
	}
	if req.BaseURL != nil {
		tc.BaseURL = *req.BaseURL
	}
	if req.Protocol != nil {
		tc.Protocol = *req.Protocol
	}
	if req.Method != nil {
		tc.Method = *req.Method
	}
	if req.Path != nil {
		tc.Path = *req.Path
	}
	if req.Headers != nil {
		tc.Headers = *req.Headers
	}
	if req.Body != nil {
		tc.Body = *req.Body
	}
	if req.BodyType != nil {
		tc.BodyType = *req.BodyType
	}
	if req.Variables != nil {
		tc.Variables = *req.Variables
	}
	if req.ValidateRules != nil {
		tc.ValidateRules = *req.ValidateRules
	}
	if req.ExtractRules != nil {
		tc.ExtractRules = *req.ExtractRules
	}
	if req.Needs != nil {
		tc.Needs = *req.Needs
	}
}
