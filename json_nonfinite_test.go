package yamlformat

import (
	"bytes"
	"math"
	"testing"
)

func TestJSONRejectsNonFiniteFloats(t *testing.T) {
	for _, tt := range []struct {
		name  string
		value float64
	}{
		{"NaN", math.NaN()},
		{"positive infinity", math.Inf(1)},
		{"negative infinity", math.Inf(-1)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, value := range []any{tt.value, float32(tt.value)} {
				if got, err := MarshalJSON(value); err == nil || len(got) != 0 {
					t.Errorf("MarshalJSON(%T) = %q, %v, want no bytes and an error", value, got, err)
				}
			}

			var buf bytes.Buffer
			encoder := NewJSONEncoder(&buf)
			if err := encoder.Encode(map[string]any{"value": []any{tt.value}}); err == nil || buf.Len() != 0 {
				t.Fatalf("Encode() wrote %q with error %v, want no bytes and an error", &buf, err)
			}
			if err := encoder.Encode(map[string]any{"value": 1}); err != nil || buf.String() != "{\"value\": 1}\n" {
				t.Errorf("Encode() after invalid input wrote %q with error %v", &buf, err)
			}
		})
	}
}

func TestMarshalJSONRejectsNonFiniteDefinedFloat(t *testing.T) {
	type measurement float64
	value := measurement(math.NaN())
	if got, err := FormatJSON.Marshal(map[string]any{"value": &value}); err == nil || len(got) != 0 {
		t.Errorf("FormatJSON.Marshal() = %q, %v, want no bytes and an error", got, err)
	}
}

func TestMarshalKeepsYAMLNonFiniteFloats(t *testing.T) {
	got, err := Marshal([]float64{math.NaN(), math.Inf(1), math.Inf(-1)})
	if err != nil || string(got) != "- .nan\n- .inf\n- -.inf\n" {
		t.Errorf("Marshal() = %q, %v, want YAML non-finite values", got, err)
	}
}
