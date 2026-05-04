package repository

import (
	"zest-server/model"

	"gorm.io/gorm"
)

type CaseRepo struct {
	db *gorm.DB
}

func NewCaseRepo(db *gorm.DB) *CaseRepo { return &CaseRepo{db: db} }

func (r *CaseRepo) List(userID uint, search string, offset, limit int) ([]model.TestCase, int64, error) {
	var cases []model.TestCase
	var total int64
	query := r.db.Model(&model.TestCase{}).Where("user_id = ?", userID)
	if search != "" {
		like := "%" + search + "%"
		query = query.Where("case_key LIKE ? OR name LIKE ? OR path LIKE ? OR base_url LIKE ?", like, like, like, like)
	}
	query.Count(&total)
	err := query.Order("created_at desc").Offset(offset).Limit(limit).Find(&cases).Error
	return cases, total, err
}

func (r *CaseRepo) FindByID(id uint) (*model.TestCase, error) {
	var tc model.TestCase
	err := r.db.First(&tc, id).Error
	return &tc, err
}

func (r *CaseRepo) Create(tc *model.TestCase) error { return r.db.Create(tc).Error }

func (r *CaseRepo) Update(tc *model.TestCase) error { return r.db.Save(tc).Error }

func (r *CaseRepo) Delete(id uint) error { return r.db.Delete(&model.TestCase{}, id).Error }
