package kafka

import (
	"log/slog"
	"main/internal/config"

	"github.com/twmb/franz-go/pkg/kgo"
)

type Client struct {
	conn *kgo.Client
	log  *slog.Logger
}

func NewClient(cfg config.Kafka, log *slog.Logger) (*Client, error) {
	cl, err := kgo.NewClient(
		kgo.SeedBrokers(
			cfg.Brokers...),
		kgo.ConsumeTopics(cfg.Topic),
		kgo.ConsumerGroup(cfg.Group),
		kgo.DisableAutoCommit(),
	)
	if err != nil {
		return nil, err
	}

	return &Client{
		conn: cl,
		log:  log,
	}, nil
}

func (c *Client) Close() {
	c.conn.Close()
}
