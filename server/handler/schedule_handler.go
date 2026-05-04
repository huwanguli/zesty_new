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

type ScheduleHandler struct {
	svc     *service.ScheduleService
	jobRepo *repository.JobRepo
}

func NewScheduleHandler(svc *service.ScheduleService, jobRepo *repository.JobRepo) *ScheduleHandler {
	return &ScheduleHandler{svc: svc, jobRepo: jobRepo}
}

func (h *ScheduleHandler) List(c *gin.Context) {
	userID := c.GetUint("user_id")
	schedules, err := h.svc.List(userID)
	if err != nil {
		util.InternalError(c, err.Error())
		return
	}

	ids := make([]uint, len(schedules))
	for i, s := range schedules {
		ids[i] = s.ID
	}
	latestMap, _ := h.jobRepo.LatestByScheduleIDs(ids)

	type schedWithLatest struct {
		model.Schedule
		LatestStatus string `json:"latest_status,omitempty"`
		LatestRunAt  string `json:"latest_run_at,omitempty"`
		LatestJobID  string `json:"latest_job_id,omitempty"`
	}
	result := make([]schedWithLatest, len(schedules))
	for i, s := range schedules {
		r := schedWithLatest{Schedule: s}
		if l, ok := latestMap[s.ID]; ok {
			r.LatestStatus = l.Status
			r.LatestRunAt = l.DoneAt
			r.LatestJobID = l.JobID
		}
		result[i] = r
	}
	util.Success(c, result)
}

func (h *ScheduleHandler) Create(c *gin.Context) {
	var req dto.CreateScheduleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequest(c, err.Error())
		return
	}
	userID := c.GetUint("user_id")
	sch, err := h.svc.Create(&req, userID)
	if err != nil {
		util.InternalError(c, err.Error())
		return
	}
	util.Success(c, sch)
}

func (h *ScheduleHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		util.BadRequest(c, "invalid id")
		return
	}
	var req dto.UpdateScheduleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequest(c, err.Error())
		return
	}
	userID := c.GetUint("user_id")
	sch, err := h.svc.Update(uint(id), userID, &req)
	if err != nil {
		util.NotFound(c, err.Error())
		return
	}
	util.Success(c, sch)
}

func (h *ScheduleHandler) Delete(c *gin.Context) {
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
