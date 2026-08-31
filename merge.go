package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"time"
)

type Record map[string]any

type mergeEntry struct {
	key string
	rec Record
	ts  time.Time
}

func Merge(records []Record, keyField, timeField string) ([]Record, error) {
	if keyField == "" {
		return nil, errors.New("key field is required")
	}
	byKey := make(map[string]mergeEntry)
	for i, rec := range records {
		key, err := keyOf(rec, keyField)
		if err != nil {
			return nil, fmt.Errorf("record %d: %w", i+1, err)
		}
		ts, err := timestampOf(rec, timeField)
		if err != nil {
			return nil, fmt.Errorf("record %d (%s): %w", i+1, key, err)
		}
		current, ok := byKey[key]
		if !ok || ts.After(current.ts) {
			byKey[key] = mergeEntry{key: key, rec: rec, ts: ts}
		}
	}
	entries := make([]mergeEntry, 0, len(byKey))
	for _, entry := range byKey {
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].key < entries[j].key
	})
	out := make([]Record, len(entries))
	for i, entry := range entries {
		out[i] = entry.rec
	}
	return out, nil
}

func keyOf(rec Record, field string) (string, error) {
	value, ok := rec[field]
	if !ok {
		return "", fmt.Errorf("missing key field %q", field)
	}
	switch v := value.(type) {
	case string:
		if v == "" {
			return "", fmt.Errorf("key field %q is empty", field)
		}
		return v, nil
	case json.Number:
		return v.String(), nil
	case float64:
		return strconv.FormatFloat(v, 'g', -1, 64), nil
	case int:
		return strconv.Itoa(v), nil
	default:
		return "", fmt.Errorf("key field %q must be a string or number", field)
	}
}

func timestampOf(rec Record, field string) (time.Time, error) {
	if field == "" {
		return time.Time{}, nil
	}
	value, ok := rec[field]
	if !ok || value == nil {
		return time.Time{}, nil
	}
	switch v := value.(type) {
	case string:
		if v == "" {
			return time.Time{}, nil
		}
		if t, err := time.Parse(time.RFC3339Nano, v); err == nil {
			return t.UTC(), nil
		}
		n, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return time.Time{}, fmt.Errorf("time field %q must be RFC3339 or unix seconds", field)
		}
		return unixTime(n), nil
	case json.Number:
		n, err := strconv.ParseFloat(v.String(), 64)
		if err != nil {
			return time.Time{}, fmt.Errorf("time field %q: %w", field, err)
		}
		return unixTime(n), nil
	case float64:
		return unixTime(v), nil
	case int:
		return time.Unix(int64(v), 0).UTC(), nil
	case int64:
		return time.Unix(v, 0).UTC(), nil
	default:
		return time.Time{}, fmt.Errorf("time field %q must be a string or number", field)
	}
}

func unixTime(seconds float64) time.Time {
	whole := int64(seconds)
	nanos := int64((seconds - float64(whole)) * 1e9)
	return time.Unix(whole, nanos).UTC()
}
