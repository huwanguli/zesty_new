package handler

import (
	"strconv"

	"zest-server/dto"
	"zest-server/model"
	"zest-server/repository"
	"zest-server/service"
	"zest-server/util"

	"github.com/gin-gonic/gin"
)

type SuiteHandler struct {
	svc     *service.SuiteService
	jobRepo *repository.JobRepo
}

func NewSuiteHandler(svc *service.SuiteService, jobRepo *repository.JobRepo) *SuiteHandler {
	return &SuiteHandler{svc: svc, jobRepo: jobRepo}
}

func (h *SuiteHandler) List(c *gin.Context) {
	userID := c.GetUint("user_id")
	suites, err := h.svc.List(userID)
	if err != nil {
		util.InternalError(c, err.Error())
		return
	}

	ids := make([]uint, len(suites))
	for i, s := range suites {
		ids[i] = s.ID
	}
	latestMap, _ := h.jobRepo.LatestBySuiteIDs(ids)

	type suiteWithLatest struct {
		model.TestSuite
		LatestStatus string `json:"latest_status,omitempty"`
		LatestRunAt  string `json:"latest_run_at,omitempty"`
		LatestJobID  string `json:"latest_job_id,omitempty"`
	}
	result := make([]suiteWithLatest, len(suites))
	for i, s := range suites {
		r := suiteWithLatest{TestSuite: s}
		if l, ok := latestMap[s.ID]; ok {
			r.LatestStatus = l.Status
			r.LatestRunAt = l.DoneAt
			r.LatestJobID = l.JobID
		}
		result[i] = r
	}
	util.Success(c, result)
}

func (h *SuiteHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		util.BadRequest(c, "invalid id")
		return
	}
	userID := c.GetUint("user_id")
	suite, err := h.svc.GetByID(uint(id), userID)
	if err != nil {
		util.NotFound(c, err.Error())
		return
	}
	util.Success(c, suite)
}

func (h *SuiteHandler) Create(c *gin.Context) {
	var req dto.CreateSuiteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequest(c, err.Error())
		return
	}
	userID := c.GetUint("user_id")
	suite, err := h.svc.Create(&req, userID)
	if err != nil {
		util.InternalError(c, err.Error())
		return
	}
	util.Success(c, suite)
}

func (h *SuiteHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		util.BadRequest(c, "invalid id")
		return
	}
	var req dto.UpdateSuiteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequest(c, err.Error())
		return
	}
	userID := c.GetUint("user_id")
	suite, err := h.svc.Update(uint(id), userID, &req)
	if err != nil {
		util.NotFound(c, err.Error())
		return
	}
	util.Success(c, suite)
}

func (h *SuiteHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		util.BadRequest(c, "invalid id")
		return
	}
	userID := c.GetUint("user_id")
	if err := h.svc.Delete(uint(id), userID); err != nil {
		util.NotFound(c, err.Error())
		return
	}
	util.Success(c, nil)
}

func (h *SuiteHandler) AddCase(c *gin.Context) {
	suiteID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		util.BadRequest(c, "invalid suite id")
		return
	}
	var req dto.AddCaseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequest(c, err.Error())
		return
	}
	userID := c.GetUint("user_id")
	if err := h.svc.AddCase(uint(suiteID), req.CaseID, userID, req.SortOrder); err != nil {
		util.NotFound(c, err.Error())
		return
	}
	util.Success(c, nil)
}

func (h *SuiteHandler) RemoveCase(c *gin.Context) {
	suiteID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		util.BadRequest(c, "invalid suite id")
		return
	}
	caseID, err := strconv.ParseUint(c.Param("caseId"), 10, 64)
	if err != nil {
		util.BadRequest(c, "invalid case id")
		return
	}
	userID := c.GetUint("user_id")
	if err := h.svc.RemoveCase(uint(suiteID), uint(caseID), userID); err != nil {
		util.NotFound(c, err.Error())
		return
	}
	util.Success(c, nil)
}
