// Package yamlformat provides consistent YAML/JSON formatting utilities using goccy/go-yaml.
// It ensures proper number handling and provides unified APIs for both encoding and decoding.
package yamlformat

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/goccy/go-yaml"
)

// Format represents the output format for structured data
type Format string

const (
	FormatYAML Format = "yaml"
	FormatJSON Format = "json"
)

// Common options for consistent behavior
var (
	// marshalOptions are the default options for marshaling
	marshalOptions = []yaml.EncodeOption{
		yaml.UseJSONMarshaler(),
		yaml.AutoInt(),
		yaml.UseLiteralStyleIfMultiline(true),
		yaml.CustomMarshaler[float64](marshalFloat64),
	}
	
	// unmarshalOptions are the default options for unmarshaling
	unmarshalOptions = []yaml.DecodeOption{
		yaml.UseJSONUnmarshaler(),
	}
)

// IsValid checks if the format is supported
func (f Format) IsValid() bool {
	return f == FormatYAML || f == FormatJSON
}

// Marshal marshals data to bytes in this format
func (f Format) Marshal(v interface{}, opts ...yaml.EncodeOption) ([]byte, error) {
	switch f {
	case FormatJSON:
		return MarshalJSON(v, opts...)
	case FormatYAML:
		return Marshal(v, opts...)
	default:
		return Marshal(v, opts...) // Default to YAML
	}
}

// NewEncoder creates a new encoder for this format
func (f Format) NewEncoder(w io.Writer, opts ...yaml.EncodeOption) *yaml.Encoder {
	switch f {
	case FormatJSON:
		return NewJSONEncoder(w, opts...)
	case FormatYAML:
		return NewEncoder(w, opts...)
	default:
		return NewEncoder(w, opts...) // Default to YAML
	}
}

// ParseFormat parses a string into a Format
func ParseFormat(s string) (Format, error) {
	format := Format(strings.ToLower(s))
	if !format.IsValid() {
		return "", fmt.Errorf("invalid format: %s (valid: yaml, json)", s)
	}
	return format, nil
}

// Marshal marshals data to YAML bytes using consistent options
func Marshal(v interface{}, opts ...yaml.EncodeOption) ([]byte, error) {
	allOpts := append([]yaml.EncodeOption{}, marshalOptions...)
	allOpts = append(allOpts, opts...)
	return yaml.MarshalWithOptions(v, allOpts...)
}

// MarshalJSON marshals data to JSON bytes and rejects invalid JSON output.
func MarshalJSON(v interface{}, opts ...yaml.EncodeOption) ([]byte, error) {
	data, err := yaml.MarshalWithOptions(v, jsonEncodeOptions(opts)...)
	if err != nil {
		return nil, err
	}
	if !json.Valid(data) {
		return nil, fmt.Errorf("yamlformat: encoder produced invalid JSON")
	}
	return data, nil
}

// Unmarshal unmarshals YAML/JSON bytes using consistent options
func Unmarshal(data []byte, v interface{}, opts ...yaml.DecodeOption) error {
	allOpts := append([]yaml.DecodeOption{}, unmarshalOptions...)
	allOpts = append(allOpts, opts...)
	return yaml.UnmarshalWithOptions(data, v, allOpts...)
}

// NewEncoder creates a new YAML encoder with consistent options
func NewEncoder(w io.Writer, opts ...yaml.EncodeOption) *yaml.Encoder {
	allOpts := append([]yaml.EncodeOption{}, marshalOptions...)
	allOpts = append(allOpts, opts...)
	return yaml.NewEncoder(w, allOpts...)
}

// NewJSONEncoder creates a JSON encoder with default options that reject
// non-finite float32 and float64 values.
func NewJSONEncoder(w io.Writer, opts ...yaml.EncodeOption) *yaml.Encoder {
	return yaml.NewEncoder(w, jsonEncodeOptions(opts)...)
}

func jsonEncodeOptions(opts []yaml.EncodeOption) []yaml.EncodeOption {
	allOpts := append([]yaml.EncodeOption{}, marshalOptions...)
	allOpts = append(allOpts,
		yaml.JSON(),
		yaml.CustomMarshaler(func(v float64) ([]byte, error) {
			return marshalJSONFloat(v, 'f', 64)
		}),
		yaml.CustomMarshaler(func(v float32) ([]byte, error) {
			return marshalJSONFloat(float64(v), 'g', 32)
		}),
	)
	return append(allOpts, opts...)
}

// NewEncoderForFormat creates a new encoder for the specified format
// Deprecated: Use Format.NewEncoder instead
func NewEncoderForFormat(w io.Writer, format Format) *yaml.Encoder {
	switch format {
	case FormatJSON:
		return NewJSONEncoder(w)
	case FormatYAML:
		return NewEncoder(w)
	default:
		return NewEncoder(w) // Default to YAML
	}
}
