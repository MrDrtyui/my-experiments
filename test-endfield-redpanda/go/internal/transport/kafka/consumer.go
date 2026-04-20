package kafka

import (
	"context"

	"github.com/twmb/franz-go/pkg/kgo"
)

type MessageHandler func(ctx context.Context, record *kgo.Record) error

type Consumer struct {
	cl      *Client
	handler MessageHandler
}

func NewConsumer(client *Client, handler MessageHandler) *Consumer {
	return &Consumer{
		cl:      client,
		handler: handler,
	}
}

func (c *Consumer) Run(ctx context.Context) error {
	c.cl.log.Info("starting Kafka consumer")

	for {
		fetches := c.cl.conn.PollFetches(ctx)

		if ctx.Err() != nil {
			c.cl.log.Info("stopping Kafka consumer")
			return nil
		}

		if err := fetches.Err(); err != nil {
			c.cl.log.Error("error fetching messages", "error", err.Error())
		}

		fetches.EachRecord(func(r *kgo.Record) {
			if err := c.handler(ctx, r); err != nil {
				c.cl.log.Error("error handling message", "error", err.Error())
			}

			c.cl.conn.CommitRecords(ctx, r)
		})
	}
}
