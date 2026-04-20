package kafka

import (
	"context"

	"github.com/twmb/franz-go/pkg/kgo"
)

type Producer struct {
	cl *Client
}

func NewProducer(client *Client) *Producer {
	return &Producer{cl: client}
}

func (p *Producer) Send(ctx context.Context, topic string, value []byte) error {
	record := &kgo.Record{
		Topic: topic,
		Value: value,
	}

	if err := p.cl.conn.ProduceSync(ctx, record).FirstErr(); err != nil {
		return err
	}

	p.cl.log.Debug("message sent", "topic", topic)
	return nil
}
