package main

import (
	"context"
	"log"

	"github.com/twmb/franz-go/pkg/kgo"
)

func main() {
	cl, err := kgo.NewClient(
		kgo.SeedBrokers("localhost:9092"),
		kgo.ConsumeTopics("test"),
		kgo.ConsumerGroup("my-group"),
	)
	if err != nil {
		log.Fatal("failed to create client: ", err)
	}
	defer cl.Close()

	ctx := context.Background()

	go func() {
		for {
			fetches := cl.PollFetches(ctx)
			if errs := fetches.Errors(); len(errs) > 0 {
				log.Println("failed to fetch records: ", errs)
			}

			fetches.EachRecord(func(r *kgo.Record) {
				log.Println(string(r.Value), r.Offset)
			})
		}
	}()

	record := &kgo.Record{
		Value: []byte("assalamuagalaikum"),
		Topic: "test",
	}

	cl.Produce(ctx, record, func(r *kgo.Record, err error) {
		if err != nil {
			log.Println("failed to produce record: ", err)
		}
	})

	select {}
}
