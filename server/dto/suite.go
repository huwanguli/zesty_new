package dto

type CreateSuiteReq struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	FailFast    *bool  `json:"fail_fast"`
}

type UpdateSuiteReq struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	FailFast    *bool   `json:"fail_fast"`
}

type AddCaseReq struct {
	CaseID    uint `json:"case_id" binding:"required"`
	SortOrder int  `json:"sort_order"`
}

type ReorderReq struct {
	CaseIDs []uint `json:"case_ids" binding:"required"`
}
