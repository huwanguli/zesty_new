package dto

type CreateScheduleReq struct {
	Name       string `json:"name" binding:"required"`
	CronExpr   string `json:"cron_expr" binding:"required"`
	TargetType string `json:"target_type" binding:"required"`
	TargetID   uint   `json:"target_id" binding:"required"`
	Enabled    *bool  `json:"enabled"`
}

type UpdateScheduleReq struct {
	Name       *string `json:"name"`
	CronExpr   *string `json:"cron_expr"`
	TargetType *string `json:"target_type"`
	TargetID   *uint   `json:"target_id"`
	Enabled    *bool   `json:"enabled"`
}
