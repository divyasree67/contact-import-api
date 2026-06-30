package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/divyasree67/contact-import-api/storage"
	"github.com/segmentio/kafka-go"
)

type ContactImportPublisher struct {
	writer *kafka.Writer
	topic  string
}

func NewContactImportPublisher(brokers []string, topic string) (*ContactImportPublisher, error) {
	if len(brokers) == 0 {
		return nil, errors.New("kafka brokers are required")
	}
	if topic == "" {
		return nil, errors.New("kafka contact import topic is required")
	}
	return &ContactImportPublisher{
		topic: topic,
		writer: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Topic:        topic,
			Balancer:     &kafka.LeastBytes{},
			RequiredAcks: kafka.RequireOne,
			Async:        false,
		},
	}, nil
}

func (p *ContactImportPublisher) PublishContactImport(ctx context.Context, message storage.ContactImportMessage) error {
	payload, err := json.Marshal(message)
	if err != nil {
		return err
	}
	return p.writer.WriteMessages(ctx, kafka.Message{
		Topic: p.topic,
		Key:   []byte(message.JobID),
		Value: payload,
		Time:  time.Now().UTC(),
	})
}

func (p *ContactImportPublisher) Close() error {
	return p.writer.Close()
}

type ContactImportConsumer struct {
	reader   *kafka.Reader
	contacts storage.ContactStore
	jobs     storage.ContactImportJobStore
}

func NewContactImportConsumer(
	brokers []string,
	topic string,
	groupID string,
	contacts storage.ContactStore,
	jobs storage.ContactImportJobStore,
) (*ContactImportConsumer, error) {
	if len(brokers) == 0 {
		return nil, errors.New("kafka brokers are required")
	}
	if topic == "" {
		return nil, errors.New("kafka contact import topic is required")
	}
	if groupID == "" {
		groupID = "user-access-contact-import-worker"
	}
	return &ContactImportConsumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers: brokers,
			Topic:   topic,
			GroupID: groupID,
		}),
		contacts: contacts,
		jobs:     jobs,
	}, nil
}

func (c *ContactImportConsumer) Run(ctx context.Context) error {
	for {
		message, err := c.reader.FetchMessage(ctx)
		if err != nil {
			return err
		}

		var payload storage.ContactImportMessage
		if err := json.Unmarshal(message.Value, &payload); err != nil {
			_ = c.reader.CommitMessages(ctx, message)
			continue
		}

		_ = c.jobs.MarkProcessing(ctx, payload.JobID)
		imported, failed, err := c.contacts.BulkCreate(ctx, payload.Contacts)
		if err != nil {
			_ = c.jobs.MarkFailed(ctx, payload.JobID, err.Error())
			_ = c.reader.CommitMessages(ctx, message)
			continue
		}
		_ = c.jobs.MarkCompleted(ctx, payload.JobID, imported, failed)
		if err := c.reader.CommitMessages(ctx, message); err != nil {
			return err
		}
	}
}

func (c *ContactImportConsumer) Close() error {
	return c.reader.Close()
}
