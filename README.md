# Kafka Avro Producer and Consumer

This application demonstrates how to use Kafka with Avro serialization and deserialization. It includes a producer and a consumer that can send and receive Avro-encoded messages using the Confluent Schema Registry.

## Prerequisites

- Go 1.26 or later
- Kafka cluster with Confluent Schema Registry

## Dependencies

- [IBM/sarama](https://github.com/IBM/sarama)
- [linkedin/goavro](https://github.com/linkedin/goavro)
- [riferrei/srclient](https://github.com/riferrei/srclient)
- [spf13/cobra](https://github.com/spf13/cobra)

## Usage

### Build

To build the application, run the following command:

```sh
go build -o kafka-avro
```
### Producer

To run the producer, use the following command:
```sh
./kafka-avro producer [flags]
```
Flags:
- `-t, --topic`: Name of the topic (default: "output")
- `-b, --brokerList`: Comma-separated Kafka broker list, for example "broker1:9092,broker2:9092" (default: "localhost:9092")
- `--schemaId`: Schema ID
- `--schemaRegistryURL`: Schema Registry URL (default: "http://localhost:8081")
    - For Confluent Schema Registry, please specify "http://MY-REGISTRY-URL"
    - For Apicurio Registry, please specify "http://MY-REGISTRY-URL/apis/ccompat/v7"
- `-m, --msg`: Message
- `-f, --file`: Filename
- `-a, --auth`: Auth type (default: "wo"). Supported options:
    - `wo` - without authentication
    - `tls` - TLS/SSL authentication
- `--certFile`: TLS certificate file (in pem format) (default: "./client.cer.pem")
- `--keyFile`: TLS key file (in pem format) (default: "./client.key.pem")
- `--caCertFile`: TLS CA certificate file (in pem format) (default: "./server.cer.pem")

### Consumer

To run the consumer, use the following command:
```sh
./kafka-avro consumer [flags]
```
Flags:

- `-t, --topic`: Name of the topic (default: "output")
- `-b, --brokerList`: Comma-separated Kafka broker list, for example "broker1:9092,broker2:9092" (default: "localhost:9092")
- `-g, --group`: Consumer group (default: "kafka-console-avro-tools")
- `--from-beginning`: Start from the earliest message when the consumer group has no committed offset. Without it, a new group reads only new messages
- `--schemaRegistryURL`: Schema Registry URL (default: "http://localhost:8081")
    - For Confluent Schema Registry, please specify "http://MY-REGISTRY-URL"
    - For Apicurio Registry, please specify "http://MY-REGISTRY-URL/apis/ccompat/v7"
- `-a, --auth`: Auth type (default: "wo"). Supported options:
    - `wo` - without authentication
    - `tls` - TLS/SSL authentication 
- `--certFile`: TLS certificate file (in pem format) (default: "./client.cer.pem")
- `--keyFile`: TLS key file (in pem format) (default: "./client.key.pem")
- `--caCertFile`: TLS CA certificate file (in pem format) (default: "./server.cer.pem")

A message with a null value (tombstone) is printed as `null`. A message that cannot be decoded, for example one that is not in the Confluent wire format, is logged with its partition and offset and skipped. If the Schema Registry fails, the consumer stops, and the message is read again after the next start.

### Testing

1. Register simple Avro schema
```sh
curl -s -L 'http://localhost:8081/subjects/Kafka-value/versions' \
-H 'Content-Type: application/vnd.schemaregistry.v1+json' \
-d '{"schema": "{\"type\":\"record\",\"name\":\"Record\",\"fields\":[{\"name\":\"name\",\"type\":\"string\"},{\"name\":\"address\",\"type\":\"string\"}]}"}'
```
2. Produce a message to kafka topic
```sh
./kafka-avro producer --schemaId=1 --file examples/example.json
```
3. Consume messages from kafka topic
```sh
./kafka-avro consumer --from-beginning
```

### License

This project is licensed under the MIT License.
