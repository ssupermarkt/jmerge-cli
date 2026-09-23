package main

import (
	"encoding/json"
	"testing"
)

func TestMergeKeepsNewest(t *testing.T) {
	records := []Record{
		{"id": "a", "updated_at": "2024-01-01T00:00:00Z", "v": "old"},
		{"id": "b", "updated_at": "2024-01-02T00:00:00Z", "v": "b"},
		{"id": "a", "updated_at": "2024-01-03T00:00:00Z", "v": "new"},
	}
	got, err := Merge(records, "id", "updated_at")
	if err != nil {
		t.Fatalf("Merge: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	if got[0]["id"] != "a" || got[1]["id"] != "b" {
		t.Fatalf("keys not sorted: %v", got)
	}
	if got[0]["v"] != "new" {
		t.Fatalf("newest record not kept: %v", got[0])
	}
}

func TestMergeNumericTimestamps(t *testing.T) {
	records := []Record{
		{"id": "x", "updated_at": json.Number("100"), "v": "old"},
		{"id": "x", "updated_at": json.Number("200"), "v": "new"},
	}
	got, err := Merge(records, "id", "updated_at")
	if err != nil {
		t.Fatalf("Merge: %v", err)
	}
	if got[0]["v"] != "new" {
		t.Fatalf("newest numeric record not kept: %v", got[0])
	}
}

func TestMergeMissingKey(t *testing.T) {
	_, err := Merge([]Record{{"updated_at": "2024-01-01T00:00:00Z"}}, "id", "updated_at")
	if err == nil {
		t.Fatal("expected missing key error")
	}
}

func TestParseArgsFlagsAfterFiles(t *testing.T) {
	opt, err := parseArgs([]string{"parts/a.jsonl", "--key", "id", "--time", "ts", "parts/b.jsonl"})
	if err != nil {
		t.Fatalf("parseArgs: %v", err)
	}
	if opt.key != "id" || opt.timeField != "ts" {
		t.Fatalf("options = %+v", opt)
	}
	if len(opt.files) != 2 || opt.files[0] != "parts/a.jsonl" || opt.files[1] != "parts/b.jsonl" {
		t.Fatalf("files = %v", opt.files)
	}
}
