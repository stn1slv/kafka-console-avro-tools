package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	srclient "github.com/riferrei/srclient"
)

// newRegistry starts a Schema Registry with an Avro schema under ID 1 and a
// schema that is not Avro under ID 2. ID 500 fails; any other ID is unknown.
func newRegistry(t *testing.T) *srclient.SchemaRegistryClient {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch strings.TrimPrefix(r.URL.Path, "/schemas/ids/") {
		case "1":
			_, _ = w.Write([]byte(`{"schema":"{\"type\":\"record\",\"name\":\"R\",\"fields\":[{\"name\":\"name\",\"type\":\"string\"}]}"}`))
		case "2":
			_, _ = w.Write([]byte(`{"schemaType":"PROTOBUF","schema":"syntax = \"proto3\";"}`))
		case "500":
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error_code":50001,"message":"store error"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error_code":40403,"message":"Schema not found"}`))
		}
	}))
	t.Cleanup(srv.Close)
	return srclient.CreateSchemaRegistryClient(srv.URL)
}

func TestDecodeRecord(t *testing.T) {
	registry := newRegistry(t)
	tests := []struct {
		name  string
		value []byte
		want  string
		bad   bool
	}{
		{"valid", []byte{0, 0, 0, 0, 1, 6, 'A', 'n', 'n'}, `{"name":"Ann"}`, false},
		{"tombstone", nil, "null", false},
		{"empty", []byte{}, "", true},
		{"shorter than the header", []byte{0, 0, 0, 1}, "", true},
		{"other magic byte", []byte(`{"name":"Ann"}`), "", true},
		{"no payload", []byte{0, 0, 0, 0, 1}, "", true},
		{"unknown schema", []byte{0, 0, 0, 0, 9, 0}, "", true},
		{"schema is not Avro", []byte{0, 0, 0, 0, 2, 0}, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := decodeRecord(registry, tt.value)
			if errors.Is(err, errBadRecord) != tt.bad || !tt.bad && err != nil {
				t.Fatalf("error = %v, want a bad record: %v", err, tt.bad)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDecodeRecordRegistryFailureIsNotABadRecord(t *testing.T) {
	_, err := decodeRecord(newRegistry(t), []byte{0, 0, 0, 1, 0xf4, 0}) // ID 500
	if err == nil || errors.Is(err, errBadRecord) {
		t.Fatalf("error = %v, want an error that does not skip the record", err)
	}
}

func TestSplitBrokers(t *testing.T) {
	tests := map[string][]string{
		"localhost:9092":      {"localhost:9092"},
		"a:9092,b:9092":       {"a:9092", "b:9092"},
		" a:9092 , b:9092,, ": {"a:9092", "b:9092"},
		"":                    nil,
	}
	for in, want := range tests {
		if got := splitBrokers(in); !slices.Equal(got, want) {
			t.Errorf("splitBrokers(%q) = %q, want %q", in, got, want)
		}
	}
}
