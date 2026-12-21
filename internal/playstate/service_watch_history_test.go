// SPDX-License-Identifier: GPL-2.0-only

package playstate_test

import (
	"reflect"
	"testing"

	"github.com/deadfin-org/deadfin/internal/dto"
	"github.com/deadfin-org/deadfin/internal/item"
	"github.com/deadfin-org/deadfin/internal/playstate"
	"github.com/deadfin-org/deadfin/internal/session"
	"github.com/deadfin-org/deadfin/internal/store"
)

// A session user whose policy sets DisableWatchHistory (D-134) gets no
// user-data write from start, progress or stop reports. The live session
// follows the reports as for any user, and another user of the same session
// still records.
func TestServiceWatchHistoryDisabledUserKeepsUserData(t *testing.T) {
	fixture := newPlaystateServiceFixture(t, item.KindMovie)
	guest := fixture.users.byID[fixture.primaryUser]
	guest.Policy = []byte(`{"IsHidden":false,"DisableWatchHistory":true}`)
	fixture.users.byID[fixture.primaryUser] = guest
	guestBefore := fixture.seedUserData(t, fixture.primaryUser)
	additionalBefore := fixture.seedUserData(t, fixture.additionalUser)

	start := ticks(0)
	if err := fixture.application.Start(t.Context(), fixture.actor, playstate.Report{PlaybackState: session.PlaybackState{
		ItemID: fixture.item.ID, PositionTicks: &start, PlayMethod: "DirectPlay", PlaySessionID: "guest-play",
	}}); err != nil {
		t.Fatalf("start playback: %v", err)
	}
	if got := fixture.session(t).NowPlaying; got == nil || got.ItemID != fixture.item.ID {
		t.Fatalf("started session playback state = %#v, want the reported item", got)
	}

	position := ticks(500)
	audio, subtitle := 4, 5
	if err := fixture.application.Progress(t.Context(), fixture.actor, playstate.Report{PlaybackState: session.PlaybackState{
		ItemID: fixture.item.ID, PositionTicks: &position, AudioStreamIndex: &audio, SubtitleStreamIndex: &subtitle, PlaySessionID: "guest-play",
	}}); err != nil {
		t.Fatalf("report progress: %v", err)
	}
	if got := fixture.session(t).NowPlaying; got == nil || got.PositionTicks == nil || *got.PositionTicks != position {
		t.Fatalf("progress session playback state = %#v, want position %d", got, position)
	}
	if got := fixture.userData(t, fixture.additionalUser); got.PositionTicks != position || got.AudioStreamIndex == nil || *got.AudioStreamIndex != audio {
		t.Fatalf("additional user progress = %#v, want position %d and audio %d", got, position, audio)
	}

	// A stop without a position completes the item for a recording user.
	if err := fixture.application.Stop(t.Context(), fixture.actor, playstate.Report{PlaybackState: session.PlaybackState{
		ItemID: fixture.item.ID, PlaySessionID: "guest-play",
	}}); err != nil {
		t.Fatalf("stop playback: %v", err)
	}
	if got := fixture.session(t).NowPlaying; got != nil {
		t.Fatalf("stopped session retained now-playing state %#v", got)
	}

	if got := fixture.userData(t, fixture.primaryUser); !reflect.DeepEqual(got, guestBefore) {
		t.Fatalf("watch-history-disabled user data = %#v, want unchanged %#v", got, guestBefore)
	}
	got := fixture.userData(t, fixture.additionalUser)
	if got.PlayCount != additionalBefore.PlayCount+2 || !got.Played || got.PositionTicks != 0 || got.LastPlayed == nil || !got.LastPlayed.Equal(fixture.clock.Now()) {
		t.Fatalf("recording user data = %#v, want start and completion recorded", got)
	}
	fixture.assertEvents(t, 2)
}

// With every session user's watch history disabled, the reports change only
// the live session: no user data row is created and no UserDataChanged event
// is published.
func TestServiceWatchHistoryDisabledCreatesNoUserData(t *testing.T) {
	fixture := newPlaystateServiceFixture(t, item.KindMovie)
	for _, userID := range []dto.UUID{fixture.primaryUser, fixture.additionalUser} {
		account := fixture.users.byID[userID]
		account.Policy = []byte(`{"DisableWatchHistory":true}`)
		fixture.users.byID[userID] = account
	}
	position := ticks(900)
	report := playstate.Report{PlaybackState: session.PlaybackState{ItemID: fixture.item.ID, PositionTicks: &position, PlayMethod: "DirectPlay"}}
	if err := fixture.application.Start(t.Context(), fixture.actor, report); err != nil {
		t.Fatalf("start playback: %v", err)
	}
	if err := fixture.application.Progress(t.Context(), fixture.actor, report); err != nil {
		t.Fatalf("report progress: %v", err)
	}
	if err := fixture.application.Stop(t.Context(), fixture.actor, report); err != nil {
		t.Fatalf("stop playback: %v", err)
	}
	fixture.assertNoUserData(t)
	fixture.assertEvents(t, 0)
}

func TestRecordsWatchHistory(t *testing.T) {
	for _, tc := range []struct {
		policy string
		want   bool
	}{
		{policy: "", want: true},
		{policy: `{}`, want: true},
		{policy: `{"IsAdministrator":true}`, want: true},
		{policy: `{"DisableWatchHistory":false}`, want: true},
		{policy: `{"DisableWatchHistory":true}`, want: false},
		{policy: `not json`, want: true},
	} {
		if got := playstate.RecordsWatchHistory(store.User{Policy: []byte(tc.policy)}); got != tc.want {
			t.Errorf("RecordsWatchHistory(%q) = %v, want %v", tc.policy, got, tc.want)
		}
	}
}
