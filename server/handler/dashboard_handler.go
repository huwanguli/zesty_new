package handler

import (
	"zest-server/repository"
	"zest-server/util"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	jobRepo *repository.JobRepo
}

func NewDashboardHandler(jobRepo *repository.JobRepo) *DashboardHandler {
	return &DashboardHandler{jobRepo: jobRepo}
}

func (h *DashboardHandler) Stats(c *gin.Context) {
	stats, err := h.jobRepo.GetDashboardStats()
	if err != nil {
		util.InternalError(c, err.Error())
		return
	}
	util.Success(c, stats)
}
