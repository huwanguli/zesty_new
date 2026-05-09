package handler

import (
	"strconv"

	"zest-server/service"
	"zest-server/util"

	"github.com/gin-gonic/gin"
	"net/http"
)

type JobHandler struct {
	svc       *service.JobService
	reportSvc *service.ReportService
}

func NewJobHandler(svc *service.JobService, reportSvc *service.ReportService) *JobHandler {
	return &JobHandler{svc: svc, reportSvc: reportSvc}
}

func (h *JobHandler) Run(c *gin.Context) {
	var req struct {
		CaseIDs []uint `json:"case_ids"`
		SuiteID *uint  `json:"suite_id"`
		Name    string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequest(c, err.Error())
		return
	}
	userID := c.GetUint("user_id")
	var jobID string
	var err error
	if req.SuiteID != nil {
		jobID, err = h.svc.RunSuite(*req.SuiteID, userID, req.Name, nil)
	} else {
		if len(req.CaseIDs) == 0 {
			util.BadRequest(c, "case_ids or suite_id required")
			return
		}
		jobID, err = h.svc.RunJob(req.CaseIDs, userID, req.Name, nil)
	}
	if err != nil {
		util.InternalError(c, err.Error())
		return
	}
	util.Success(c, gin.H{"job_id": jobID})
}

func (h *JobHandler) Status(c *gin.Context) {
	jobID := c.Param("id")
	status, err := h.svc.GetJobStatus(jobID)
	if err != nil {
		util.NotFound(c, err.Error())
		return
	}
	util.Success(c, status)
}

func (h *JobHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	userID := c.GetUint("user_id")
	jobs, total, err := h.svc.ListJobs(userID, page, pageSize)
	if err != nil {
		util.InternalError(c, err.Error())
		return
	}
	util.Success(c, gin.H{"list": jobs, "total": total})
}

func (h *JobHandler) Report(c *gin.Context) {
	jobID := c.Param("id")
	html, err := h.reportSvc.GetReport(jobID)
	if err != nil {
		// Try generating on the fly if file doesn't exist
		if _, genErr := h.reportSvc.Generate(jobID); genErr != nil {
			util.NotFound(c, "report not found")
			return
		}
		html, err = h.reportSvc.GetReport(jobID)
		if err != nil {
			util.NotFound(c, "report not found")
			return
		}
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", html)
}
