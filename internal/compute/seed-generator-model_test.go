package internal

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestRealizationModel(t *testing.T) {

	seeds := make([]string, 0)
	seeds = append(seeds, "fc")
	seeds = append(seeds, "pluginB")
	seeds = append(seeds, "pluginC")

	expectedModel := RealizationModel{
		InitialEventSeed:       1234,
		InitialRealizationSeed: 9876,
		EventsPerRealization:   10,
		Plugins:                seeds,
	}
	b, err := json.Marshal(expectedModel)
	if err != nil {
		t.Fail()
	}

	actualModel := RealizationModel{}
	err = json.Unmarshal(b, &actualModel)
	if err != nil {
		t.Error(err)
	}
	if !reflect.DeepEqual(expectedModel, actualModel) {
		t.Errorf("expected %v got %v", expectedModel, actualModel)
	}
}

func TestComputeModel(t *testing.T) {
	m := RealizationModel{
		InitialEventSeed: 1000, InitialRealizationSeed: 2000,
		EventsPerRealization: 4, Plugins: []string{"demo"},
	}
	// RealizationModel uses zero-based event indexes. Check both sides of the boundary.
	for index, want := range []int64{
		3860999636368249101, 3860999636368249101, 3860999636368249101, 3860999636368249101,
		1615132029854513671,
	} {
		got, err := m.Compute(index)
		if err != nil {
			t.Fatal(err)
		}
		if seed := got.Seeds["demo"].RealizationSeed; seed != want {
			t.Errorf("event %d: realization seed %d, want %d", index, seed, want)
		}
	}
}

func TestBlockSeedGrouping(t *testing.T) {
	g := BlockGenerator{TargetTotalEvents: 8, BlocksPerRealization: 2, TargetEventsPerBlock: 2}
	blocks := g.GenerateBlocksFixedLength()
	m := BlockModel{InitialEventSeed: 1000, InitialRealizationSeed: 2000, Plugins: []string{"a", "b"}}
	all, err := m.ComputeAll(blocks)
	if err != nil || len(all) != 8 {
		t.Fatalf("got %d events, want 8, error %v", len(all), err)
	}
	// The order of plugin names determines which random draws each plugin receives.
	first := map[string]SeedSet{
		"a": {EventSeed: 6278013164014963327, BlockSeed: 8717895732742165505, RealizationSeed: 3860999636368249101},
		"b": {EventSeed: 2673062197574995715, BlockSeed: 2259404117704393152, RealizationSeed: 1615132029854513671},
	}
	if !reflect.DeepEqual(all[0].Seeds, first) {
		t.Fatalf("first event seeds %v, want %v", all[0].Seeds, first)
	}
	encoded, err := json.Marshal(all)
	if err != nil {
		t.Fatal(err)
	}
	var decoded []EventConfiguration
	if err := json.Unmarshal(encoded, &decoded); err != nil || !reflect.DeepEqual(decoded, all) {
		t.Fatalf("event configurations changed during JSON round trip: %v", err)
	}
	// The per-event and bulk paths advance their random streams differently.
	// Check the grouping of each path independently for both plugins.
	single := make([]EventConfiguration, len(all))
	for i := range single {
		single[i], err = m.Compute(i+1, blocks)
		if err != nil {
			t.Fatal(err)
		}
	}
	for name, events := range map[string][]EventConfiguration{"bulk": all, "single": single} {
		for i, event := range events {
			for _, plugin := range m.Plugins {
				seed, ok := event.Seeds[plugin]
				if !ok {
					t.Fatalf("%s event %d missing plugin %s", name, i+1, plugin)
				}
				if seed.BlockSeed != events[i/2*2].Seeds[plugin].BlockSeed ||
					seed.RealizationSeed != events[i/4*4].Seeds[plugin].RealizationSeed {
					t.Errorf("%s event %d plugin %s: inconsistent grouping", name, i+1, plugin)
				}
			}
		}
	}
	for _, index := range []int{0, 9} {
		if _, err := m.Compute(index, blocks); err == nil {
			t.Errorf("expected error for event %d outside blocks", index)
		}
	}
}
