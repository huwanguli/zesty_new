package repository

import (
	"zest-server/model"

	"gorm.io/gorm"
)

type SuiteRepo struct {
	db *gorm.DB
}

func NewSuiteRepo(db *gorm.DB) *SuiteRepo { return &SuiteRepo{db: db} }

func (r *SuiteRepo) List(userID uint) ([]model.TestSuite, error) {
	var suites []model.TestSuite
	err := r.db.Where("user_id = ?", userID).Order("created_at desc").Find(&suites).Error
	return suites, err
}

func (r *SuiteRepo) FindByID(id uint) (*model.TestSuite, error) {
	var suite model.TestSuite
	err := r.db.Preload("Cases.CaseItem").First(&suite, id).Error
	if err != nil {
		return nil, err
	}
	return &suite, nil
}

func (r *SuiteRepo) Create(suite *model.TestSuite) error {
	return r.db.Create(suite).Error
}

func (r *SuiteRepo) Update(suite *model.TestSuite) error {
	return r.db.Save(suite).Error
}

func (r *SuiteRepo) Delete(id uint) error {
	return r.db.Select("Cases").Delete(&model.TestSuite{}, id).Error
}

func (r *SuiteRepo) AddCase(suiteID, caseID uint, order int) error {
	sc := &model.SuiteCase{SuiteID: suiteID, CaseID: caseID, SortOrder: order}
	return r.db.Create(sc).Error
}

func (r *SuiteRepo) RemoveCase(suiteID, caseID uint) error {
	return r.db.Where("suite_id = ? AND case_id = ?", suiteID, caseID).Delete(&model.SuiteCase{}).Error
}

func (r *SuiteRepo) FindSuiteCases(suiteID uint) ([]model.SuiteCase, error) {
	var cases []model.SuiteCase
	err := r.db.Where("suite_id = ?", suiteID).Order("sort_order asc").Find(&cases).Error
	return cases, err
}

func (r *SuiteRepo) LoadCaseIDs(suiteID uint) ([]uint, error) {
	var ids []uint
	err := r.db.Model(&model.SuiteCase{}).Where("suite_id = ?", suiteID).Order("sort_order asc").Pluck("case_id", &ids).Error
	return ids, err
}
