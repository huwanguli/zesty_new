package mq

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"zest-server/config"
	"zest-server/logger"

	amqp "github.com/rabbitmq/amqp091-go"
)

var conn *amqp.Connection
var ch *amqp.Channel

var exchange string
var resultQueue string

func Init(cfg *config.RabbitMQConfig) error {
	exchange = cfg.Exchange
	resultQueue = cfg.ResultQueue

	var err error
	conn, err = amqp.Dial(cfg.URL)
	if err != nil {
		return fmt.Errorf("amqp dial: %w", err)
	}

	ch, err = conn.Channel()
	if err != nil {
		return fmt.Errorf("amqp channel: %w", err)
	}

	if err := ch.ExchangeDeclare(exchange, "topic", true, false, false, false, nil); err != nil {
		return fmt.Errorf("exchange declare: %w", err)
	}

	if _, err := ch.QueueDeclare(resultQueue, true, false, false, false, nil); err != nil {
		return fmt.Errorf("result queue declare: %w", err)
	}

	logger.Info(context.Background(), "rabbitmq connected", "url", cfg.URL)
	return nil
}

func Close() {
	if ch != nil {
		ch.Close()
	}
	if conn != nil {
		conn.Close()
	}
}

type JobMsg struct {
	JobID     string      `json:"job_id"`
	JobType   string      `json:"job_type"`
	RunType   string      `json:"run_type"`
	SuiteID   uint        `json:"suite_id,omitempty"`
	Env       EnvConfig   `json:"environment"`
	Cases     []CaseDef   `json:"cases"`
	SuiteConf SuiteConfig `json:"suite_config"`
}

type EnvConfig struct {
	BaseURL   string                 `json:"base_url"`
	Variables map[string]interface{} `json:"variables"`
}

type CaseDef struct {
	CaseKey       string                   `json:"case_key"`
	Name          string                   `json:"name"`
	BaseURL       string                   `json:"base_url"`
	Protocol      string                   `json:"protocol"`
	Method        string                   `json:"method"`
	Path          string                   `json:"path"`
	Headers       map[string]string        `json:"headers"`
	Body          map[string]interface{}   `json:"body"`
	Variables     map[string]interface{}   `json:"variables"`
	ValidateRules []map[string]interface{} `json:"validate_rules"`
	ExtractRules  map[string]string        `json:"extract_rules"`
	Needs         []string                 `json:"needs"`
}

type SuiteConfig struct {
	FailFast bool `json:"fail_fast"`
}

func PublishJob(routingKey string, job *JobMsg) error {
	if ch == nil {
		return fmt.Errorf("mq not initialized")
	}
	body, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("marshal job: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return ch.PublishWithContext(ctx, exchange, routingKey, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Body:         body,
	})
}

type ResultMsg struct {
	JobID            string                 `json:"job_id"`
	CaseKey          string                 `json:"case_key"`
	CaseName         string                 `json:"case_name"`
	Status           string                 `json:"status"`
	ErrorMessage     string                 `json:"error_message"`
	Extracts         map[string]interface{} `json:"extracts"`
	RequestSnapshot  map[string]interface{} `json:"request_snapshot"`
	ResponseSnapshot map[string]interface{} `json:"response_snapshot"`
	DurationMs       int64                  `json:"duration_ms"`
	EventType        string                 `json:"event_type"`
	Total            int                    `json:"total,omitempty"`
	Passed           int                    `json:"passed,omitempty"`
	Failed           int                    `json:"failed,omitempty"`
	Skipped          int                    `json:"skipped,omitempty"`
}

type ResultHandler func(result *ResultMsg)

func ConsumeResults(handler ResultHandler) error {
	if ch == nil {
		return fmt.Errorf("mq not initialized")
	}
	msgs, err := ch.Consume(resultQueue, "", false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("consume: %w", err)
	}

	go func() {
		for d := range msgs {
			var result ResultMsg
			if err := json.Unmarshal(d.Body, &result); err != nil {
				logger.Error(context.Background(), "bad result msg", "err", err)
				d.Nack(false, false)
				continue
			}
			logger.Info(context.Background(), "result received",
				"job_id", result.JobID,
				"case_key", result.CaseKey,
				"event", result.EventType,
				"status", result.Status,
			)
			handler(&result)
			d.Ack(false)
		}
	}()

	return nil
}
