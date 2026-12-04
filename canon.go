package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const maxExponent = 1000

func canonicalize(data []byte) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()

	var value any
	if err := dec.Decode(&value); err != nil {
		return nil, fmt.Errorf("parse json: %w", err)
	}
	if err := ensureEOF(dec); err != nil {
		return nil, err
	}

	normalized, err := normalizeValue(value)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(normalized); err != nil {
		return nil, fmt.Errorf("encode json: %w", err)
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

func ensureEOF(dec *json.Decoder) error {
	var extra any
	err := dec.Decode(&extra)
	if errors.Is(err, io.EOF) {
		return nil
	}
	if err == nil {
		return errors.New("multiple json values")
	}
	return fmt.Errorf("parse trailing data: %w", err)
}

func normalizeValue(value any) (any, error) {
	switch typed := value.(type) {
	case map[string]any:
		for key, item := range typed {
			next, err := normalizeValue(item)
			if err != nil {
				return nil, err
			}
			typed[key] = next
		}
		return typed, nil
	case []any:
		for i, item := range typed {
			next, err := normalizeValue(item)
			if err != nil {
				return nil, err
			}
			typed[i] = next
		}
		return typed, nil
	case json.Number:
		number, err := normalizeNumber(typed.String())
		if err != nil {
			return nil, err
		}
		return json.Number(number), nil
	default:
		return value, nil
	}
}

func normalizeNumber(raw string) (string, error) {
	if raw == "" {
		return "", errors.New("empty number")
	}
	sign := ""
	if raw[0] == '-' {
		sign = "-"
		raw = raw[1:]
	}
	if raw == "" {
		return "", errors.New("sign without digits")
	}

	mantissa := raw
	exp := 0
	if idx := strings.IndexAny(raw, "eE"); idx >= 0 {
		mantissa = raw[:idx]
		expText := raw[idx+1:]
		if expText == "" {
			return "", errors.New("empty exponent")
		}
		parsed, err := strconv.Atoi(expText)
		if err != nil {
			return "", fmt.Errorf("invalid exponent: %w", err)
		}
		if parsed > maxExponent || parsed < -maxExponent {
			return "", fmt.Errorf("exponent out of range: %d", parsed)
		}
		exp = parsed
	}

	intPart := mantissa
	fracPart := ""
	if idx := strings.IndexByte(mantissa, '.'); idx >= 0 {
		intPart = mantissa[:idx]
		fracPart = mantissa[idx+1:]
		if fracPart == "" {
			return "", errors.New("empty fraction")
		}
	}
	if intPart == "" {
		return "", errors.New("missing integer part")
	}
	if !allDigits(intPart) || !allDigits(fracPart) {
		return "", fmt.Errorf("invalid number %q", raw)
	}

	digits := intPart + fracPart
	point := len(intPart) + exp

	var plain string
	switch {
	case point <= 0:
		plain = "0." + strings.Repeat("0", -point) + digits
	case point >= len(digits):
		plain = digits + strings.Repeat("0", point-len(digits))
	default:
		plain = digits[:point] + "." + digits[point:]
	}

	plain = trimNumber(plain)
	if plain == "0" {
		return "0", nil
	}
	return sign + plain, nil
}

func allDigits(value string) bool {
	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return true
}

func trimNumber(value string) string {
	intPart := value
	fracPart := ""
	if idx := strings.IndexByte(value, '.'); idx >= 0 {
		intPart = value[:idx]
		fracPart = value[idx+1:]
	}
	intPart = strings.TrimLeft(intPart, "0")
	if intPart == "" {
		intPart = "0"
	}
	fracPart = strings.TrimRight(fracPart, "0")
	if fracPart == "" {
		return intPart
	}
	return intPart + "." + fracPart
}
