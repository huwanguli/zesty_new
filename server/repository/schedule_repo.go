package repository

import (
	"zest-server/model"

	"gorm.io/gorm"
)

type ScheduleRepo struct {
	db *gorm.DB
}

func NewScheduleRepo(db *gorm.DB) *ScheduleRepo { return &ScheduleRepo{db: db} }

func (r *ScheduleRepo) List(userID uint) ([]model.Schedule, error) {
	var schedules []model.Schedule
	err := r.db.Where("user_id = ?", userID).Order("created_at desc").Find(&schedules).Error
	return schedules, err
}

func (r *ScheduleRepo) ListEnabled() ([]model.Schedule, error) {
	var schedules []model.Schedule
	err := r.db.Where("enabled = ?", true).Find(&schedules).Error
	return schedules, err
}

func (r *ScheduleRepo) FindByID(id uint) (*model.Schedule, error) {
	var s model.Schedule
	err := r.db.First(&s, id).Error
	return &s, err
}

func (r *ScheduleRepo) Create(s *model.Schedule) error { return r.db.Create(s).Error }
func (r *ScheduleRepo) Update(s *model.Schedule) error { return r.db.Save(s).Error }
func (r *ScheduleRepo) Delete(id uint) error           { return r.db.Delete(&model.Schedule{}, id).Error }
