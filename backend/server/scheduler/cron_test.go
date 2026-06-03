package scheduler

import (
	"testing"
	"time"
)

func TestParseEvery(t *testing.T) {
	s, err := Parse("@every 30s")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if s.Every != 30*time.Second {
		t.Fatalf("expected 30s, got %v", s.Every)
	}

	if _, err := Parse("@every 5s"); err == nil {
		t.Fatal("expected error for too-short interval")
	}
	if _, err := Parse("@every "); err == nil {
		t.Fatal("expected error for missing duration")
	}
}

func TestParseFiveField(t *testing.T) {
	cases := []struct {
		expr string
		ok   bool
	}{
		{"* * * * *", true},
		{"*/5 * * * *", true},
		{"0 9-17 * * 1-5", true},
		{"0,15,30,45 * * * *", true},
		{"0 0 1 1 *", true},
		{"60 * * * *", false}, // out of range
		{"* *", false},        // wrong field count
		{"a * * * *", false},
	}
	for _, tc := range cases {
		_, err := Parse(tc.expr)
		got := err == nil
		if got != tc.ok {
			t.Errorf("expr=%q ok=%v err=%v", tc.expr, tc.ok, err)
		}
	}
}

func TestNextEvery(t *testing.T) {
	s, _ := Parse("@every 1m")
	from := time.Date(2026, 1, 1, 12, 0, 30, 0, time.UTC)
	got := s.Next(from)
	want := from.Add(time.Minute).Truncate(time.Second)
	if !got.Equal(want) {
		t.Fatalf("want %v got %v", want, got)
	}
}

func TestNextCronEveryMinute(t *testing.T) {
	s, _ := Parse("* * * * *")
	from := time.Date(2026, 1, 1, 12, 0, 30, 0, time.UTC)
	got := s.Next(from)
	want := time.Date(2026, 1, 1, 12, 1, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("want %v got %v", want, got)
	}
}

func TestNextCronWeekdayAt9am(t *testing.T) {
	s, err := Parse("0 9 * * 1-5")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	// Saturday 2026-01-03 12:00 — next firing should be Mon 2026-01-05 09:00.
	from := time.Date(2026, 1, 3, 12, 0, 0, 0, time.UTC)
	got := s.Next(from)
	want := time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("want %v got %v", want, got)
	}
}

func TestNextCronEvery15Min(t *testing.T) {
	s, _ := Parse("*/15 * * * *")
	from := time.Date(2026, 1, 1, 12, 7, 0, 0, time.UTC)
	got := s.Next(from)
	want := time.Date(2026, 1, 1, 12, 15, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("want %v got %v", want, got)
	}
}
