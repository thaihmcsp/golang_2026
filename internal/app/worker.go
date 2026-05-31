package app

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/thaihmcsp/golang-capstone/internal/config"
	"github.com/thaihmcsp/golang-capstone/internal/events"
	"github.com/thaihmcsp/golang-capstone/internal/infra"
	"github.com/thaihmcsp/golang-capstone/internal/models"
	"github.com/thaihmcsp/golang-capstone/internal/repository"
)

type Worker struct {
	rabbit *infra.RabbitMQ
	audits *repository.AuditRepository
	logger *slog.Logger
}

func NewWorker(cfg config.Config, logger *slog.Logger) (*Worker, func(), error) {
	db, err := infra.NewDatabase(cfg.DatabaseDSN)
	if err != nil {
		return nil, nil, err
	}
	rabbit, err := infra.NewRabbitMQ(cfg.RabbitMQURL, logger)
	if err != nil {
		return nil, nil, err
	}
	audits := repository.NewAuditRepository(db)
	cleanup := func() {
		_ = rabbit.Close()
		sqlDB, _ := db.DB()
		if sqlDB != nil {
			_ = sqlDB.Close()
		}
	}
	return &Worker{rabbit: rabbit, audits: audits, logger: logger}, cleanup, nil
}
func (w *Worker) Run(ctx context.Context) error {
	deliveries, err := w.rabbit.ConsumeAudit(ctx)
	if err != nil {
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case d, ok := <-deliveries:
			if !ok {
				return nil
			}
			var ev events.Event
			if err := json.Unmarshal(d.Body, &ev); err != nil {
				w.logger.Error("bad event", "error", err)
				_ = d.Nack(false, false)
				continue
			}
			payload := string(d.Body)
			actor := ev.ActorID
			log := &models.AuditLog{EventType: ev.Type, RoutingKey: d.RoutingKey, ActorID: &actor, Payload: payload, ProcessedAt: time.Now().UTC()}
			if err := w.audits.Create(log); err != nil {
				w.logger.Error("failed to save audit", "error", err)
				_ = d.Nack(false, true)
				continue
			}
			w.logger.Info("audit saved", "event", ev.Type)
			_ = d.Ack(false)
		}
	}
}
