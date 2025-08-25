package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/IBM/sarama"
)

func main() {
	brokers := os.Getenv("KAFKA_BROKERS")
	topic := os.Getenv("KAFKA_TOPIC")
	group := os.Getenv("KAFKA_CONSUMER_GROUP")
	if brokers == "" || topic == "" || group == "" {
		log.Fatal("KAFKA_BROKERS, KAFKA_TOPIC, KAFKA_CONSUMER_GROUP must be set")
	}
	brokersList := []string{brokers}

	config := sarama.NewConfig()
	config.Consumer.Offsets.Initial = sarama.OffsetOldest
	config.Consumer.Group.Rebalance.Strategy = sarama.BalanceStrategyRange
	config.Version = sarama.V2_1_0_0

	consumer := &notifierConsumer{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	client, err := sarama.NewConsumerGroup(brokersList, group, config)
	if err != nil {
		log.Fatalf("failed to create consumer group: %v", err)
	}
	defer client.Close()

	sigchan := make(chan os.Signal, 1)
	signal.Notify(sigchan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigchan
		log.Printf("Received signal: %v", sig)
		cancel()
	}()

	for {
		if err := client.Consume(ctx, []string{topic}, consumer); err != nil {
			log.Printf("consume error: %v", err)
		}
		if ctx.Err() != nil {
			return
		}
	}
}

type notifierConsumer struct{}

func (n *notifierConsumer) Setup(_ sarama.ConsumerGroupSession) error   { return nil }
func (n *notifierConsumer) Cleanup(_ sarama.ConsumerGroupSession) error { return nil }
func (n *notifierConsumer) ConsumeClaim(sess sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		fmt.Printf("[NOTIFIER] Event: %s\n", string(msg.Value))
		sess.MarkMessage(msg, "")
	}
	return nil
}
