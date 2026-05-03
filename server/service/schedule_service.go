package service

import (
	"errors"

	"zest-server/dto"
	"zest-server/model"
	"zest-server/repository"

	"gorm.io/gorm"
)

type ScheduleService struct {
	repo      *repository.ScheduleRepo
	scheduler *Scheduler
}

func NewScheduleService(repo *repository.ScheduleRepo, scheduler *Scheduler) *ScheduleService {
	return &ScheduleService{repo: repo, scheduler: scheduler}
}

func (s *ScheduleService) List(userID uint) ([]model.Schedule, error) {
	return s.repo.List(userID)
}

func (s *ScheduleService) Create(req *dto.CreateScheduleReq, userID uint) (*model.Schedule, error) {
	sch := &model.Schedule{
		Name: req.Name, CronExpr: req.CronExpr,
		TargetType: req.TargetType, TargetID: req.TargetID,
		Enabled: true, UserID: userID,
	}
	if sch.Enabled {
		sch.Enabled = req.Enabled == nil || *req.Enabled
	}
	if err := s.repo.Create(sch); err != nil {
		return nil, err
	}
	s.scheduler.addCron(*sch)
	return sch, nil
}

func (s *ScheduleService) Update(id, userID uint, req *dto.UpdateScheduleReq) (*model.Schedule, error) {
	sch, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("schedule not found")
		}
		return nil, err
	}
	if sch.UserID != userID {
		return nil, errors.New("permission denied")
	}
	if req.Name != nil {
		sch.Name = *req.Name
	}
	if req.CronExpr != nil {
		sch.CronExpr = *req.CronExpr
	}
	if req.TargetType != nil {
		sch.TargetType = *req.TargetType
	}
	if req.TargetID != nil {
		sch.TargetID = *req.TargetID
	}
	if req.Enabled != nil {
		sch.Enabled = *req.Enabled
	}
	if err := s.repo.Update(sch); err != nil {
		return nil, err
	}
	s.scheduler.Reload(sch.ID, *sch)
	return sch, nil
}

func (s *ScheduleService) Delete(id, userID uint) error {
	sch, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("schedule not found")
		}
		return err
	}
	if sch.UserID != userID {
		return errors.New("permission denied")
	}
	s.scheduler.Remove(id)
	return s.repo.Delete(id)
}
