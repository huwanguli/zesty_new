package dto

import "zest-server/model"

type CreateCaseReq struct {
	CaseKey       string                  `json:"case_key" binding:"required"`
	Name          string                  `json:"name" binding:"required"`
	Description   string                  `json:"description"`
	BaseURL       string                  `json:"base_url"`
	Protocol      string                  `json:"protocol"`
	Method        string                  `json:"method" binding:"required"`
	Path          string                  `json:"path" binding:"required"`
	Headers       model.JSONMap           `json:"headers"`
	Body          model.JSONMap           `json:"body"`
	BodyType      string                  `json:"body_type"`
	Variables     model.JSONMap           `json:"variables"`
	ValidateRules model.JSONArray         `json:"validate_rules" binding:"required"`
	ExtractRules  model.JSONMap           `json:"extract_rules"`
	Needs         model.JSONStringArray   `json:"needs"`
}

type UpdateCaseReq struct {
	Name          *string                 `json:"name"`
	Description   *string                 `json:"description"`
	BaseURL       *string                 `json:"base_url"`
	Protocol      *string                 `json:"protocol"`
	Method        *string                 `json:"method"`
	Path          *string                 `json:"path"`
	Headers       *model.JSONMap          `json:"headers"`
	Body          *model.JSONMap          `json:"body"`
	BodyType      *string                 `json:"body_type"`
	Variables     *model.JSONMap          `json:"variables"`
	ValidateRules *model.JSONArray        `json:"validate_rules"`
	ExtractRules  *model.JSONMap          `json:"extract_rules"`
	Needs         *model.JSONStringArray  `json:"needs"`
}

type ImportReq struct {
	Format  string `json:"format" binding:"required"`  // swagger / postman / url_list
	Content string `json:"content" binding:"required"`  // JSON text or URL list
	BaseURL string `json:"base_url"`                    // optional override
	DryRun  bool   `json:"dry_run"`                    // true = only parse, don't create
}

type ImportResp struct {
	Created int              `json:"created"`
	Skipped int              `json:"skipped"`
	Cases   []model.TestCase `json:"cases"`
}
