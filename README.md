# Kafka Avro Producer and Consumer

A command-line producer and consumer for Avro messages in Kafka. The schemas come from Confluent Schema Registry or from Apicurio Registry through its Confluent-compatible API.

## Prerequisites

- Kafka cluster with Confluent Schema Registry or Apicurio Registry
- Go 1.26 or later, only to build from source

## Dependencies

- [IBM/sarama](https://github.com/IBM/sarama)
- [linkedin/goavro](https://github.com/linkedin/goavro)
- [riferrei/srclient](https://github.com/riferrei/srclient)
- [spf13/cobra](https://github.com/spf13/cobra)

## Install

Download the file for your system from [the latest release](https://github.com/stn1slv/kafka-console-avro-tools/releases/latest) and rename it to `kafka-avro`, the name that the examples below use. On Linux and macOS, also make it executable:

```sh
chmod +x kafka-avro
```

Or build it from source:

```sh
go build -o kafka-avro
```

## Usage

### Producer

```sh
./kafka-avro producer [flags]
```
Flags:
- `-t, --topic`: Name of the topic (default: "output")
- `-b, --brokerList`: Comma-separated Kafka broker list, for example "broker1:9092,broker2:9092" (default: "localhost:9092")
- `--schemaId`: Schema ID
- `--schemaRegistryURL`: Schema Registry URL (default: "http://localhost:8081")
    - For Confluent Schema Registry, use "http://MY-REGISTRY-URL"
    - For Apicurio Registry, use "http://MY-REGISTRY-URL/apis/ccompat/v7"
- `-m, --msg`: Message
- `-f, --file`: Filename
- `-a, --auth`: Auth type (default: "wo"). Supported options:
    - `wo` - without authentication
    - `tls` - TLS/SSL authentication
- `--certFile`: TLS certificate file (in pem format) (default: "./client.cer.pem")
- `--keyFile`: TLS key file (in pem format) (default: "./client.key.pem")
- `--caCertFile`: TLS CA certificate file (in pem format) (default: "./server.cer.pem")

### Consumer

```sh
./kafka-avro consumer [flags]
```
Flags:

- `-t, --topic`: Name of the topic (default: "output")
- `-b, --brokerList`: Comma-separated Kafka broker list, for example "broker1:9092,broker2:9092" (default: "localhost:9092")
- `-g, --group`: Consumer group (default: "kafka-console-avro-tools")
- `--from-beginning`: Start from the earliest message when the consumer group has no committed offset. Without it, a new group reads only new messages
- `--schemaRegistryURL`: Schema Registry URL (default: "http://localhost:8081")
    - For Confluent Schema Registry, use "http://MY-REGISTRY-URL"
    - For Apicurio Registry, use "http://MY-REGISTRY-URL/apis/ccompat/v7"
- `-a, --auth`: Auth type (default: "wo"). Supported options:
    - `wo` - without authentication
    - `tls` - TLS/SSL authentication 
- `--certFile`: TLS certificate file (in pem format) (default: "./client.cer.pem")
- `--keyFile`: TLS key file (in pem format) (default: "./client.key.pem")
- `--caCertFile`: TLS CA certificate file (in pem format) (default: "./server.cer.pem")

A message with a null value (tombstone) is printed as `null`. A message that cannot be decoded, for example one that is not in the Confluent wire format, is logged with its partition and offset and skipped. If the Schema Registry fails, the consumer stops, and the message is read again after the next start.

### Example

1. Register an Avro schema. The response contains its ID.
```sh
curl -s -L 'http://localhost:8081/subjects/Kafka-value/versions' \
-H 'Content-Type: application/vnd.schemaregistry.v1+json' \
-d '{"schema": "{\"type\":\"record\",\"name\":\"Record\",\"fields\":[{\"name\":\"name\",\"type\":\"string\"},{\"name\":\"address\",\"type\":\"string\"}]}"}'
```
2. Produce a message. Use the ID from the previous step:
```sh
./kafka-avro producer --schemaId=1 --file examples/example.json
```
3. Consume the messages:
```sh
./kafka-avro consumer --from-beginning
```

## License

This project is licensed under the MIT License.
