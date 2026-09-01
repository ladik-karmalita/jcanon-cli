package canon

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Options controls output formatting.
type Options struct {
	Indent  int
	Compact bool
}

// Canonicalize parses one JSON value and returns a deterministic encoding.
func Canonicalize(data []byte, opts Options) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()

	var value any
	if err := dec.Decode(&value); err != nil {
		return nil, fmt.Errorf("parse json: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("parse json: trailing data")
		}
		return nil, fmt.Errorf("parse json: %w", err)
	}

	normalized, err := normalize(value)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if !opts.Compact {
		if opts.Indent < 0 {
			return nil, fmt.Errorf("indent must be non-negative")
		}
		enc.SetIndent("", strings.Repeat(" ", opts.Indent))
	}
	if err := enc.Encode(normalized); err != nil {
		return nil, fmt.Errorf("encode json: %w", err)
	}
	return buf.Bytes(), nil
}

func normalize(value any) (any, error) {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, item := range v {
			normalized, err := normalize(item)
			if err != nil {
				return nil, err
			}
			out[key] = normalized
		}
		return out, nil
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			normalized, err := normalize(item)
			if err != nil {
				return nil, err
			}
			out[i] = normalized
		}
		return out, nil
	case json.Number:
		number, err := normalizeNumber(string(v))
		if err != nil {
			return nil, err
		}
		return json.Number(number), nil
	default:
		return value, nil
	}
}

func normalizeNumber(input string) (string, error) {
	if input == "" {
		return "", fmt.Errorf("empty number")
	}
	negative := false
	if input[0] == '-' {
		negative = true
		input = input[1:]
	}
	if input == "" {
		return "", fmt.Errorf("invalid number")
	}

	mantissa := input
	exponent := 0
	if i := strings.IndexAny(input, "eE"); i >= 0 {
		mantissa = input[:i]
		rawExponent := input[i+1:]
		if rawExponent == "" {
			return "", fmt.Errorf("invalid exponent")
		}
		parsed, err := strconv.Atoi(rawExponent)
		if err != nil {
			return "", fmt.Errorf("invalid exponent: %w", err)
		}
		exponent = parsed
	}

	integerPart := mantissa
	fractionPart := ""
	if i := strings.IndexByte(mantissa, '.'); i >= 0 {
		integerPart = mantissa[:i]
		fractionPart = mantissa[i+1:]
		if fractionPart == "" {
			return "", fmt.Errorf("invalid fraction")
		}
	}
	if integerPart == "" {
		return "", fmt.Errorf("invalid number")
	}
	for _, r := range integerPart {
		if r < '0' || r > '9' {
			return "", fmt.Errorf("invalid number")
		}
	}
	for _, r := range fractionPart {
		if r < '0' || r > '9' {
			return "", fmt.Errorf("invalid number")
		}
	}

	digits := strings.TrimLeft(integerPart+fractionPart, "0")
	if digits == "" {
		return "0", nil
	}
	exponent -= len(fractionPart)

	trimmed := strings.TrimRight(digits, "0")
	exponent += len(digits) - len(trimmed)
	digits = trimmed

	adjusted := exponent + len(digits) - 1
	if adjusted >= -6 && adjusted <= 20 {
		out := formatDecimal(digits, exponent)
		if negative {
			out = "-" + out
		}
		return out, nil
	}

	var b strings.Builder
	if negative {
		b.WriteByte('-')
	}
	b.WriteByte(digits[0])
	if len(digits) > 1 {
		b.WriteByte('.')
		b.WriteString(digits[1:])
	}
	b.WriteByte('e')
	b.WriteString(strconv.Itoa(adjusted))
	return b.String(), nil
}

func formatDecimal(digits string, exponent int) string {
	point := len(digits) + exponent
	if point <= 0 {
		return "0." + strings.Repeat("0", -point) + digits
	}
	if point >= len(digits) {
		return digits + strings.Repeat("0", point-len(digits))
	}
	return digits[:point] + "." + digits[point:]
}
