package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net/http"

	srclient "github.com/riferrei/srclient"
)

const (
	magicByte = 0
	// headerSize is the magic byte plus the 4-byte schema ID.
	headerSize = 5
	// errSchemaNotFound is the Schema Registry error code for an unknown schema ID.
	errSchemaNotFound = 40403
)

// errBadRecord marks a record that can never be decoded, so reading it again
// does not help. Other errors, such as an unreachable Schema Registry, do not
// have this mark.
var errBadRecord = errors.New("cannot decode record")

type schemaGetter interface {
	GetSchema(schemaID int) (*srclient.Schema, error)
}

// decodeRecord converts a record value in the Confluent wire format (magic
// byte, schema ID, Avro binary) to JSON. A null value (tombstone) gives "null".
func decodeRecord(schemas schemaGetter, value []byte) (string, error) {
	if value == nil {
		return "null", nil
	}
	if len(value) < headerSize {
		return "", fmt.Errorf("%w: %d bytes is too short for the Confluent wire format", errBadRecord, len(value))
	}
	if value[0] != magicByte {
		return "", fmt.Errorf("%w: unknown magic byte 0x%02x", errBadRecord, value[0])
	}

	schemaID := binary.BigEndian.Uint32(value[1:headerSize])
	schema, err := schemas.GetSchema(int(schemaID))
	if err != nil {
		if isSchemaNotFound(err) {
			return "", fmt.Errorf("%w: schema with id %d is not found", errBadRecord, schemaID)
		}
		return "", fmt.Errorf("getting the schema with id %d: %w", schemaID, err)
	}

	codec := schema.Codec()
	if codec == nil {
		return "", fmt.Errorf("%w: schema with id %d is not a valid Avro schema", errBadRecord, schemaID)
	}
	native, _, err := codec.NativeFromBinary(value[headerSize:])
	if err != nil {
		return "", fmt.Errorf("%w: %w", errBadRecord, err)
	}
	text, err := codec.TextualFromNative(nil, native)
	if err != nil {
		return "", fmt.Errorf("%w: %w", errBadRecord, err)
	}
	return string(text), nil
}

// isSchemaNotFound reports that the registry answered and does not have the schema.
func isSchemaNotFound(err error) bool {
	var regErr srclient.Error
	return errors.As(err, &regErr) && (regErr.Code == errSchemaNotFound || regErr.Code == http.StatusNotFound)
}
