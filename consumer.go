package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"

	"github.com/IBM/sarama"
	srclient "github.com/riferrei/srclient"
	"github.com/spf13/cobra"
)

type consumerOptions struct {
	Topic             string
	BrokerList        string
	Group             string
	Auth              string
	TLSclientCertFile string
	TLSclientKeyFile  string
	TLScaCertFile     string
	SchemaRegistryURL string
	FromBeginning     bool
}

func newConsumerCommand() *cobra.Command {
	opts := &consumerOptions{}

	cmd := &cobra.Command{
		Use:   "consumer",
		Short: "Run Kafka Avro consumer",
		Run: func(cmd *cobra.Command, args []string) {
			runConsumer(opts)
		},
	}

	cmd.Flags().StringVarP(&opts.Topic, "topic", "t", "output", "name of the topic")
	cmd.Flags().StringVarP(&opts.BrokerList, "brokerList", "b", "localhost:9092", "Kafka broker list (comma-separated)")
	cmd.Flags().StringVarP(&opts.Group, "group", "g", "kafka-console-avro-tools", "Consumer group")
	cmd.Flags().StringVarP(&opts.Auth, "auth", "a", "wo", "Auth type")
	cmd.Flags().StringVar(&opts.TLSclientCertFile, "certFile", "./client.cer.pem", "TLS certificate file (in pem format)")
	cmd.Flags().StringVar(&opts.TLSclientKeyFile, "keyFile", "./client.key.pem", "TLS key file (in pem format)")
	cmd.Flags().StringVar(&opts.TLScaCertFile, "caCertFile", "./server.cer.pem", "TLS CA certificate file (in pem format)")
	cmd.Flags().StringVar(&opts.SchemaRegistryURL, "schemaRegistryURL", "http://localhost:8081", "Schema Registry URL")
	cmd.Flags().BoolVar(&opts.FromBeginning, "from-beginning", false, "Start from the earliest message when the consumer group has no committed offset")

	return cmd
}

func runConsumer(opts *consumerOptions) {
	brokers := splitBrokers(opts.BrokerList)

	config := sarama.NewConfig()
	config.Producer.RequiredAcks = sarama.WaitForAll
	config.Producer.Retry.Max = 5
	config.Producer.Return.Successes = true
	config.ClientID = "go-kafka-consumer"
	config.Consumer.Return.Errors = true
	if opts.FromBeginning {
		config.Consumer.Offsets.Initial = sarama.OffsetOldest
	}

	if strings.EqualFold(opts.Auth, "TLS") {
		tlsConfig, err := NewTLSConfig(opts.TLSclientCertFile,
			opts.TLSclientKeyFile, opts.TLScaCertFile)
		failOnError(err, "Error creating TLS config")
		config.Net.TLS.Enable = true
		config.Net.TLS.Config = tlsConfig
	}

	schemaRegistryClient := srclient.CreateSchemaRegistryClient(opts.SchemaRegistryURL)

	/**
	 * Setup a new Sarama consumer group
	 */
	consumer := Consumer{
		ready:    make(chan bool),
		srClient: schemaRegistryClient,
	}

	ctx, cancel := context.WithCancel(context.Background())
	client, err := sarama.NewConsumerGroup(brokers, opts.Group, config)
	if err != nil {
		log.Panicf("Error creating consumer group client: %v", err)
	}

	wg := &sync.WaitGroup{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			// `Consume` should be called inside an infinite loop, when a
			// server-side rebalance happens, the consumer session will need to be
			// recreated to get the new claims
			if err := client.Consume(ctx, []string{opts.Topic}, &consumer); err != nil {
				log.Panicf("Error from consumer: %v", err)
			}
			// check if context was cancelled, signaling that the consumer should stop
			if ctx.Err() != nil {
				return
			}
			consumer.ready = make(chan bool)
		}
	}()

	<-consumer.ready // Await till the consumer has been set up
	log.Println("Consumer up and running!...")

	sigterm := make(chan os.Signal, 1)
	signal.Notify(sigterm, syscall.SIGINT, syscall.SIGTERM)
	select {
	case <-ctx.Done():
		log.Println("terminating: context cancelled")
	case <-sigterm:
		log.Println("terminating: via signal")
	}
	cancel()
	wg.Wait()
	if err = client.Close(); err != nil {
		log.Panicf("Error closing client: %v", err)
	}
}

// Consumer represents a Sarama consumer group consumer
type Consumer struct {
	ready    chan bool
	srClient schemaGetter
}

// Setup is run at the beginning of a new session, before ConsumeClaim
func (consumer *Consumer) Setup(sarama.ConsumerGroupSession) error {
	// Mark the consumer as ready
	close(consumer.ready)
	return nil
}

// Cleanup is run at the end of a session, once all ConsumeClaim goroutines have exited
func (consumer *Consumer) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

// ConsumeClaim must start a consumer loop of ConsumerGroupClaim's Messages().
func (consumer *Consumer) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	// NOTE:
	// Do not move the code below to a goroutine.
	// The `ConsumeClaim` itself is called within a goroutine, see:
	// https://github.com/Shopify/sarama/blob/main/consumer_group.go#L27-L29
	for message := range claim.Messages() {
		value, err := decodeRecord(consumer.srClient, message.Value)
		if errors.Is(err, errBadRecord) {
			// Skip the record. Otherwise the consumer would stop on it after every start.
			log.Printf("Skipped message at %s/%d, offset %d: %v", message.Topic, message.Partition, message.Offset, err)
			session.MarkMessage(message, "")
			continue
		}
		// Any other error can be temporary, so the message is not marked as read.
		failOnError(err, "Error reading message")
		fmt.Printf("Received: %s\n", value)

		session.MarkMessage(message, "")
	}

	return nil
}
