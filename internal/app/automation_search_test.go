package app

import (
	"strings"
	"testing"

	"netease-music-mygo/internal/netease"
)

func TestAutomationSearchArgs(t *testing.T) {
	if _, _, err := automationSearchArgs("   ", nil); err == nil {
		t.Fatal("expected error for blank query")
	}
	if _, _, err := automationSearchArgs(strings.Repeat("a", 513), nil); err == nil {
		t.Fatal("expected error for query over 512 bytes")
	}

	q, limit, err := automationSearchArgs("  Christmas Tree  ", nil)
	if err != nil || q != "Christmas Tree" || limit != 10 {
		t.Fatalf("default args = (%q, %d, %v), want (%q, 10, nil)", q, limit, err, "Christmas Tree")
	}

	_, limit, err = automationSearchArgs("test", map[string]any{"limit": float64(5)})
	if err != nil || limit != 5 {
		t.Fatalf("float64 limit = (%d, %v), want (5, nil)", limit, err)
	}

	_, limit, err = automationSearchArgs("test", map[string]any{"limit": float64(99)})
	if err != nil || limit != 30 {
		t.Fatalf("clamped limit = (%d, %v), want (30, nil)", limit, err)
	}

	_, limit, err = automationSearchArgs("test", map[string]any{"limit": float64(0)})
	if err != nil || limit != 10 {
		t.Fatalf("non-positive limit = (%d, %v), want (10, nil)", limit, err)
	}
}

func TestAutomationBoolArg(t *testing.T) {
	if automationBoolArg(nil, "shuffle") {
		t.Fatal("nil args should be false")
	}
	if !automationBoolArg(map[string]any{"shuffle": true}, "shuffle") {
		t.Fatal("expected true")
	}
	if automationBoolArg(map[string]any{"shuffle": "yes"}, "shuffle") {
		t.Fatal("non-bool should be false")
	}
}

func TestMatchUserPlaylist(t *testing.T) {
	lists := []netease.Playlist{
		{ID: 1, Name: "我的最爱歌单"},
		{ID: 2, Name: "最爱"},
	}
	pl, ok := matchUserPlaylist(lists, "最爱")
	if !ok || pl.ID != 2 {
		t.Fatalf("exact match = (%+v, %v), want ID 2", pl, ok)
	}
	pl, ok = matchUserPlaylist(lists, "歌单")
	if !ok || pl.ID != 1 {
		t.Fatalf("substring match = (%+v, %v), want ID 1", pl, ok)
	}
	if _, ok := matchUserPlaylist(lists, "不存在"); ok {
		t.Fatal("expected no match")
	}
}

func TestDescribeAutomationTrack(t *testing.T) {
	got := describeAutomationTrack(netease.Track{
		ID:       42,
		Name:     "Song",
		Duration: 180000,
		Artists:  []netease.Artist{{Name: "A"}, {Name: "B"}},
	})
	if got.ID != 42 || got.Name != "Song" || got.Artist != "A / B" || got.Duration != 180000 || got.Local {
		t.Fatalf("unexpected track description: %+v", got)
	}
}

func TestAutomationActionDescriptions(t *testing.T) {
	byName := map[string]string{}
	for _, a := range automationActions {
		byName[a.Name] = a.About
	}
	if !strings.Contains(byName["play_song"], "listening history") {
		t.Fatalf("play_song description missing listening history: %q", byName["play_song"])
	}
	if !strings.Contains(byName["play_playlist"], "replaces its queue") || !strings.Contains(byName["play_playlist"], "listening history") {
		t.Fatalf("play_playlist description missing queue/history note: %q", byName["play_playlist"])
	}
}
