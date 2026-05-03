package main

import (
	"fmt"
	"log/slog"

	"Zest/internal/mq"
	"Zest/internal/model"
	"Zest/internal/runner"

	amqp "github.com/rabbitmq/amqp091-go"
)

type serveConfig struct {
	amqpURL   string
	queueName string
	workers   int
}

func runServe(cfg serveConfig) error {
	conn, err := amqp.Dial(cfg.amqpURL)
	if err != nil {
		return fmt.Errorf("amqp dial: %w", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("amqp channel: %w", err)
	}
	defer ch.Close()

	if err := ch.ExchangeDeclare("test_jobs", "topic", true, false, false, false, nil); err != nil {
		return fmt.Errorf("exchange declare: %w", err)
	}

	if _, err := ch.QueueDeclare(cfg.queueName, true, false, false, false, nil); err != nil {
		return fmt.Errorf("queue declare: %w", err)
	}

	if err := ch.QueueBind(cfg.queueName, cfg.queueName, "test_jobs", false, nil); err != nil {
		return fmt.Errorf("queue bind: %w", err)
	}

	if err := ch.Qos(1, 0, false); err != nil {
		return fmt.Errorf("qos: %w", err)
	}

	msgs, err := ch.Consume(cfg.queueName, "", false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("consume: %w", err)
	}

	runner.SetSuiteWorkers(cfg.workers)
	runner.SetTimingEnabled(true)

	slog.Info("zest serve started", "queue", cfg.queueName, "workers", cfg.workers)

	for d := range msgs {
		job, err := mq.ParseJob(d.Body)
		if err != nil {
			slog.Error("bad job message", "err", err)
			d.Nack(false, false)
			continue
		}

		slog.Info("job received", "job_id", job.JobID, "cases", len(job.Cases))
		processJob(ch, job)
		d.Ack(false)
	}

	return nil
}

func processJob(ch *amqp.Channel, job *mq.JobMsg) {
	tcList := make([]*model.TestCase, 0, len(job.Cases))
	for _, c := range job.Cases {
		tcList = append(tcList, buildTestCase(c))
	}

	result := runner.RunSuiteCases(tcList, job.SuiteConf.FailFast, func(ce runner.CaseExecution) {
		elapsed := ce.Result.TotalDurationMs
		publishResult(ch, job.JobID, ce, elapsed, "case_done")
	})

	doneMsg := &mq.ResultMsg{
		JobID:     job.JobID,
		EventType: "job_done",
		Total:     result.Total,
		Passed:    result.Passed,
		Failed:    result.Failed,
		Skipped:   result.Skipped,
	}
	body, _ := mq.MarshalResult(doneMsg)
	ch.Publish("", "test_results", false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Body:         body,
	})

	slog.Info("job completed",
		"job_id", job.JobID,
		"total", result.Total,
		"passed", result.Passed,
		"failed", result.Failed,
		"skipped", result.Skipped,
	)
}

func buildTestCase(cdef mq.CaseDef) *model.TestCase {
	baseURL := cdef.BaseURL
	if baseURL == "" {
		baseURL = "http://localhost"
	}

	protocol := cdef.Protocol
	if protocol == "" {
		protocol = "http"
	}

	headers := make(map[string]string, len(cdef.Headers))
	for k, v := range cdef.Headers {
		headers[k] = v
	}

	variables := make(map[string]interface{})
	for k, v := range cdef.Variables {
		variables[k] = v
	}

	validate := make([]model.ValidationRule, 0, len(cdef.ValidateRules))
	for _, r := range cdef.ValidateRules {
		v := model.ValidationRule{}
		for k, vv := range r {
			v[k] = vv
		}
		validate = append(validate, v)
	}

	extract := make(map[string]string, len(cdef.ExtractRules))
	for k, v := range cdef.ExtractRules {
		extract[k] = v
	}

	return &model.TestCase{
		ID:        cdef.CaseKey,
		Name:      cdef.Name,
		BaseURL:   baseURL,
		Variables: variables,
		Request: model.GenericRequest{
			Protocol: protocol,
			Method:   cdef.Method,
			Path:     cdef.Path,
			Headers:  headers,
			Body:     cdef.Body,
			BaseURL:  baseURL,
		},
		Validate: validate,
		Extract:  extract,
		Needs:    cdef.Needs,
	}
}

func publishResult(ch *amqp.Channel, jobID string, ce runner.CaseExecution, elapsedMs int64, eventType string) {
	msg := &mq.ResultMsg{
		JobID:      jobID,
		CaseKey:    ce.CaseID,
		CaseName:   ce.CaseName,
		Status:     string(ce.Result.Status),
		Extracts:   ce.Result.Extracts,
		DurationMs: elapsedMs,
		EventType:  eventType,
	}
	if ce.Result.Error != "" {
		msg.ErrorMessage = ce.Result.Error
	}
	if r := ce.Result; r.RespBody != nil || r.RespRaw != "" {
		msg.ResponseSnapshot = map[string]interface{}{
			"status_code": r.StatusCode,
			"body":        r.RespBody,
			"raw":         r.RespRaw,
		}
	}

	body, err := mq.MarshalResult(msg)
	if err != nil {
		slog.Error("marshal result failed", "err", err)
		return
	}

	if err := ch.Publish("", "test_results", false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Body:         body,
	}); err != nil {
		slog.Error("publish result failed", "err", err)
		return
	}
}
