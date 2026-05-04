package handler

import (
	"strconv"

	"zest-server/dto"
	"zest-server/service"
	"zest-server/util"

	"github.com/gin-gonic/gin"
)

type CaseHandler struct {
	svc     *service.CaseService
	importSvc *service.ImportService
}

func NewCaseHandler(svc *service.CaseService, importSvc *service.ImportService) *CaseHandler {
	return &CaseHandler{svc: svc, importSvc: importSvc}
}

func (h *CaseHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	search := c.Query("search")
	userID := c.GetUint("user_id")
	cases, total, err := h.svc.List(userID, search, page, pageSize)
	if err != nil {
		util.InternalError(c, err.Error())
		return
	}
	util.Success(c, gin.H{"list": cases, "total": total})
}

func (h *CaseHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		util.BadRequest(c, "invalid id")
		return
	}
	userID := c.GetUint("user_id")
	tc, err := h.svc.FindByID(uint(id), userID)
	if err != nil {
		util.NotFound(c, err.Error())
		return
	}
	util.Success(c, tc)
}

func (h *CaseHandler) Create(c *gin.Context) {
	var req dto.CreateCaseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequest(c, err.Error())
		return
	}
	userID := c.GetUint("user_id")
	tc, err := h.svc.Create(&req, userID)
	if err != nil {
		util.BizError(c, err.Error())
		return
	}
	util.Success(c, tc)
}

func (h *CaseHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		util.BadRequest(c, "invalid id")
		return
	}
	var req dto.UpdateCaseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequest(c, err.Error())
		return
	}
	userID := c.GetUint("user_id")
	tc, err := h.svc.Update(uint(id), userID, &req)
	if err != nil {
		util.NotFound(c, err.Error())
		return
	}
	util.Success(c, tc)
}

func (h *CaseHandler) Delete(c *gin.Context) {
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

func (h *CaseHandler) Import(c *gin.Context) {
	var req dto.ImportReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.BadRequest(c, err.Error())
		return
	}
	userID := c.GetUint("user_id")

	if req.DryRun {
		reqs, err := service.ParseOnly(req.Format, req.Content, req.BaseURL)
		if err != nil {
			util.BizError(c, err.Error())
			return
		}
		cases := make([]gin.H, 0, len(reqs))
		for _, r := range reqs {
			cases = append(cases, gin.H{
				"case_key": r.CaseKey, "name": r.Name, "method": r.Method, "path": r.Path,
			})
		}
		util.Success(c, gin.H{"cases": cases})
		return
	}

	result, err := h.importSvc.Import(req.Format, req.Content, req.BaseURL, userID)
	if err != nil {
		util.BizError(c, err.Error())
		return
	}
	util.Success(c, dto.ImportResp{
		Created: len(result.Created),
		Skipped: result.Skipped,
		Cases:   result.Created,
	})
}
