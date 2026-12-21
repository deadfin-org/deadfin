// SPDX-License-Identifier: GPL-2.0-only

package tuner_test

import (
	"slices"
	"testing"

	"github.com/deadfin-org/deadfin/internal/config"
	"github.com/deadfin-org/deadfin/internal/livetv/tuner"
)

func TestFilterGroups(t *testing.T) {
	channels := []tuner.Channel{
		{ID: "a", Group: "News", Name: "WI | GREEN BAY | ABC 2 WBAY", TunerChannelID: "ABCWBAY.us"},
		{ID: "b", Group: " sports ", Name: "ESPN"},
		{ID: "c", Name: "No Group"},
		{ID: "d", Group: "FR | Kids", TunerChannelID: "gulli.fr"},
	}
	ids := func(list []tuner.Channel) []string {
		out := []string{}
		for _, channel := range list {
			out = append(out, channel.ID)
		}
		return out
	}
	for _, tc := range []struct {
		name                             string
		include, exclude                 []string
		includeChannels, excludeChannels []string
		want                             []string
	}{
		{"none", nil, nil, nil, nil, []string{"a", "b", "c", "d"}},
		{"empty lists", []string{}, []string{}, []string{}, []string{}, []string{"a", "b", "c", "d"}},
		{"include", []string{"SPORTS", "fr | kids"}, nil, nil, nil, []string{"b", "d"}},
		{"exclude", nil, []string{"news ", ""}, nil, nil, []string{"b", "d"}},
		{"include then exclude", []string{"news", "sports"}, []string{"Sports"}, nil, nil, []string{"a"}},
		{"include channel by tvg-id", []string{"sports"}, nil, []string{" abcwbay.US "}, nil, []string{"a", "b"}},
		{"include channel by name", nil, nil, []string{"no group", "wi | green bay | abc 2 wbay"}, nil, []string{"a", "c"}},
		{"included channel beats excluded group", []string{"news", "sports"}, []string{"news"}, []string{"ABCWBAY.us"}, nil, []string{"a", "b"}},
		{"include channel alone keeps only it", nil, []string{"news"}, []string{"ABCWBAY.us"}, nil, []string{"a"}},
		{"exclude channel", nil, nil, nil, []string{"Gulli.fr", "espn", ""}, []string{"a", "c"}},
		{"exclude channel beats include", []string{"sports"}, nil, []string{"ESPN", "ABCWBAY.us"}, []string{"espn"}, []string{"a"}},
	} {
		host := config.TunerHostInfo{IncludeGroups: tc.include, ExcludeGroups: tc.exclude, IncludeChannels: tc.includeChannels, ExcludeChannels: tc.excludeChannels}
		got := ids(tuner.FilterGroups(host, channels))
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestCountGroups(t *testing.T) {
	got := tuner.CountGroups([]tuner.Channel{{Group: "News"}, {Group: "Sports"}, {Group: " news"}, {}, {Group: "Sports"}})
	want := []tuner.GroupCount{{Name: "News", Count: 2}, {Name: "Sports", Count: 2}, {Name: "", Count: 1}}
	if !slices.Equal(got, want) {
		t.Fatalf("%+v, want %+v", got, want)
	}
	if got := tuner.CountGroups(nil); got == nil || len(got) != 0 {
		t.Fatalf("empty = %#v", got)
	}
}
