package main

import (
	"fmt"
	"log/slog"
	"time"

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
	sharedVars := make(map[string]interface{})
	total := len(job.Cases)
	passed := 0
	failed := 0

	for i, c := range job.Cases {
		tc := buildTestCase(c, sharedVars)
		start := time.Now()
		result := runner.RunCase(tc)
		elapsed := time.Since(start).Milliseconds()

		status := string(result.Status)
		if status == "passed" {
			passed++
			for k, v := range result.Extracts {
				sharedVars[k] = v
			}
		} else {
			failed++
		}

		publishResult(ch, job, &c, &result, elapsed, "case_done")

		slog.Info("case done",
			"job_id", job.JobID,
			"case_key", c.CaseKey,
			"n", fmt.Sprintf("%d/%d", i+1, total),
			"status", status,
			"elapsed_ms", elapsed,
		)
	}

	// job_done
	doneMsg := &mq.ResultMsg{
		JobID:     job.JobID,
		EventType: "job_done",
		Total:     total,
		Passed:    passed,
		Failed:    failed,
		Skipped:   total - passed - failed,
	}
	body, _ := mq.MarshalResult(doneMsg)
	ch.Publish("", "test_results", false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Body:         body,
	})

	slog.Info("job completed",
		"job_id", job.JobID,
		"total", total,
		"passed", passed,
		"failed", failed,
	)
}

func buildTestCase(cdef mq.CaseDef, sharedVars map[string]interface{}) *model.TestCase {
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
	for k, v := range sharedVars {
		variables[k] = v
	}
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
		ID:       cdef.CaseKey,
		Name:     cdef.Name,
		BaseURL:  baseURL,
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

func publishResult(ch *amqp.Channel, job *mq.JobMsg, c *mq.CaseDef, result *runner.CaseResult, elapsedMs int64, eventType string) {
	msg := &mq.ResultMsg{
		JobID:      job.JobID,
		CaseKey:    c.CaseKey,
		CaseName:   c.Name,
		Status:     string(result.Status),
		Extracts:   result.Extracts,
		DurationMs: elapsedMs,
		EventType:  eventType,
	}
	if result.Error != "" {
		msg.ErrorMessage = result.Error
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
