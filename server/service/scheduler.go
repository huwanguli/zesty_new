package service

import (
	"context"
	"sync"

	"zest-server/logger"
	"zest-server/model"
	"zest-server/repository"

	"github.com/robfig/cron/v3"
)

type Scheduler struct {
	cron    *cron.Cron
	entries map[uint]cron.EntryID
	repo    *repository.ScheduleRepo
	jobSvc  *JobService
	mu      sync.Mutex
}

func NewScheduler(repo *repository.ScheduleRepo, jobSvc *JobService) *Scheduler {
	return &Scheduler{
		cron:    cron.New(cron.WithSeconds()),
		entries: make(map[uint]cron.EntryID),
		repo:    repo,
		jobSvc:  jobSvc,
	}
}

func (s *Scheduler) Start() error {
	schedules, err := s.repo.ListEnabled()
	if err != nil {
		return err
	}
	for _, sch := range schedules {
		s.addCron(sch)
	}
	s.cron.Start()
	logger.Info(context.Background(), "cron scheduler started", "jobs", len(schedules))
	return nil
}

func (s *Scheduler) Stop() {
	s.cron.Stop()
}

func (s *Scheduler) addCron(sch model.Schedule) {
	entryID, err := s.cron.AddFunc(sch.CronExpr, func() {
		logger.Info(context.Background(), "cron triggered",
			"schedule", sch.Name, "target_type", sch.TargetType, "target_id", sch.TargetID,
		)
		switch sch.TargetType {
		case "case":
			s.jobSvc.RunJob([]uint{sch.TargetID}, sch.UserID, sch.Name, &sch.ID)
		case "suite":
			s.jobSvc.RunSuite(sch.TargetID, sch.UserID, sch.Name, &sch.ID)
		}
	})
	if err != nil {
		logger.Error(context.Background(), "add cron failed", "name", sch.Name, "err", err)
		return
	}
	s.mu.Lock()
	s.entries[sch.ID] = entryID
	s.mu.Unlock()
}

func (s *Scheduler) Reload(scheduleID uint, sch model.Schedule) {
	s.mu.Lock()
	if old, ok := s.entries[scheduleID]; ok {
		s.cron.Remove(old)
		delete(s.entries, scheduleID)
	}
	s.mu.Unlock()
	if sch.Enabled {
		s.addCron(sch)
	}
}

func (s *Scheduler) Remove(scheduleID uint) {
	s.mu.Lock()
	if old, ok := s.entries[scheduleID]; ok {
		s.cron.Remove(old)
		delete(s.entries, scheduleID)
	}
	s.mu.Unlock()
}
