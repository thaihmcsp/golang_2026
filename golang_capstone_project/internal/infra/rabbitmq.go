package infra

import (
	"context"
	"log/slog"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/thaihmcsp/golang-capstone/internal/events"
)

type RabbitMQ struct {
	conn   *amqp.Connection
	ch     *amqp.Channel
	logger *slog.Logger
}

func NewRabbitMQ(url string, logger *slog.Logger) (*RabbitMQ, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	r := &RabbitMQ{conn: conn, ch: ch, logger: logger}
	if err := r.declare(); err != nil {
		_ = r.Close()
		return nil, err
	}
	return r, nil
}

func (r *RabbitMQ) declare() error {
	for _, exchange := range []string{events.ExchangeTeam, events.ExchangeAsset} {
		if err := r.ch.ExchangeDeclare(exchange, "topic", true, false, false, false, nil); err != nil {
			return err
		}
	}
	return nil
}

func (r *RabbitMQ) Publish(ctx context.Context, exchange string, event events.Event) error {
	body, err := event.Marshal()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return r.ch.PublishWithContext(ctx, exchange, event.Type, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Timestamp:    time.Now().UTC(),
		Body:         body,
	})
}

func (r *RabbitMQ) ConsumeAudit(ctx context.Context) (<-chan amqp.Delivery, error) {
	queue, err := r.ch.QueueDeclare("audit.worker", true, false, false, false, nil)
	if err != nil {
		return nil, err
	}
	for _, exchange := range []string{events.ExchangeTeam, events.ExchangeAsset} {
		if err := r.ch.QueueBind(queue.Name, "#", exchange, false, nil); err != nil {
			return nil, err
		}
	}
	return r.ch.ConsumeWithContext(ctx, queue.Name, "audit-worker", false, false, false, false, nil)
}

func (r *RabbitMQ) Close() error {
	if r.ch != nil {
		_ = r.ch.Close()
	}
	if r.conn != nil {
		return r.conn.Close()
	}
	return nil
}
