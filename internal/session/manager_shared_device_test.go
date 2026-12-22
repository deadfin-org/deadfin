// SPDX-License-Identifier: GPL-2.0-only

package session_test

import (
	"sync"
	"testing"

	"github.com/deadfin-org/deadfin/internal/dto"
	"github.com/deadfin-org/deadfin/internal/session"
)

// TestRecordAuthenticatedActivityMovesASharedDeviceSessionToTheCaller defends
// #942: a second user on the same Client+DeviceID takes the session, as pinned
// SessionManager.GetSessionInfo sets UserId to the current caller. The move
// rotates the target generation and ends the previous user's playback, so a
// report that the previous user resolved before the move is not applied.
func TestRecordAuthenticatedActivityMovesASharedDeviceSessionToTheCaller(t *testing.T) {
	manager, _ := newManager(t)
	ctx := t.Context()
	activity := func(user dto.UUID) session.Activity {
		return session.Activity{Client: "Swiftfin tvOS", Version: "1.7.2", DeviceID: "apple-tv", DeviceName: "Master", UserID: user}
	}

	if outcome := manager.RecordAuthenticatedActivity(activity(sessionTestUserA)); outcome != session.AuthenticatedActivityCreated {
		t.Fatalf("first activity = %v, want created", outcome)
	}
	first, _ := manager.Session("Swiftfin tvOS", "apple-tv")
	item := dto.UUID{0x94, 0x2}
	if err := manager.StartPlayback(ctx, first.Target, session.PlaybackState{ItemID: item}); err != nil {
		t.Fatalf("start playback of user A: %v", err)
	}
	if err := manager.ReportCapabilities(ctx, session.CapabilityReport{CurrentID: first.ID, Capabilities: session.Capabilities{SupportsMediaControl: true}}); err != nil {
		t.Fatalf("report capabilities: %v", err)
	}

	if outcome := manager.RecordAuthenticatedActivity(activity(sessionTestUserB)); outcome != session.AuthenticatedActivityReassigned {
		t.Fatalf("activity of user B = %v, want reassigned", outcome)
	}
	moved, found := manager.Session("Swiftfin tvOS", "apple-tv")
	if !found {
		t.Fatal("shared device session is missing")
	}
	if moved.ID != first.ID || moved.UserID != sessionTestUserB {
		t.Fatalf("moved session = id %s user %s, want id %s user B", moved.ID, moved.UserID, first.ID)
	}
	if moved.Target.Generation == first.Target.Generation {
		t.Fatal("move kept the previous target generation")
	}
	if moved.NowPlaying != nil {
		t.Fatalf("moved session kept user A playback %#v", moved.NowPlaying)
	}
	if !moved.Capabilities.SupportsMediaControl {
		t.Fatal("move dropped the device capabilities")
	}
	if err := manager.StartPlayback(ctx, first.Target, session.PlaybackState{ItemID: item}); err != session.ErrNotFound {
		t.Fatalf("stale start of user A = %v, want ErrNotFound", err)
	}
	if err := manager.StartPlayback(ctx, moved.Target, session.PlaybackState{ItemID: item}); err != nil {
		t.Fatalf("start playback of user B: %v", err)
	}

	if outcome := manager.RecordAuthenticatedActivity(activity(sessionTestUserB)); outcome != session.AuthenticatedActivityTouched {
		t.Fatalf("repeat activity of user B = %v, want touched", outcome)
	}
	same, _ := manager.Session("Swiftfin tvOS", "apple-tv")
	if same.Target != moved.Target || same.NowPlaying == nil {
		t.Fatalf("touch by the owner changed target %#v or playback %#v", same.Target, same.NowPlaying)
	}

	if outcome := manager.RecordAuthenticatedActivity(activity(sessionTestUserA)); outcome != session.AuthenticatedActivityReassigned {
		t.Fatalf("activity of user A again = %v, want reassigned", outcome)
	}
	back, _ := manager.Session("Swiftfin tvOS", "apple-tv")
	if back.ID != first.ID || back.UserID != sessionTestUserA {
		t.Fatalf("session after user A returns = id %s user %s, want id %s user A", back.ID, back.UserID, first.ID)
	}
	if got := len(manager.Sessions(session.Query{})); got != 1 {
		t.Fatalf("sessions = %d, want one shared device session", got)
	}
}

// TestRecordAuthenticatedActivityAlternatingUsersIsRaceFree runs both users of
// one device against the registry at once, as the two Swiftfin profiles do
// after an app relaunch.
func TestRecordAuthenticatedActivityAlternatingUsersIsRaceFree(t *testing.T) {
	manager, _ := newManager(t)
	ctx := t.Context()
	var wg sync.WaitGroup
	for _, user := range []dto.UUID{sessionTestUserA, sessionTestUserB} {
		wg.Add(1)
		go func(user dto.UUID) {
			defer wg.Done()
			for range 200 {
				outcome := manager.RecordAuthenticatedActivity(session.Activity{Client: "Swiftfin tvOS", Version: "1.7.2", DeviceID: "apple-tv", UserID: user})
				if outcome == session.AuthenticatedActivityRejected {
					t.Errorf("activity of %s rejected", user)
					return
				}
				snapshot, found := manager.Session("Swiftfin tvOS", "apple-tv")
				if !found {
					t.Error("shared device session is missing")
					return
				}
				_ = manager.ReportCapabilities(ctx, session.CapabilityReport{CurrentID: snapshot.ID})
				_, _, _ = manager.ProgressPlaybackWithRevision(ctx, snapshot.Target, session.PlaybackState{ItemID: dto.UUID{0x94, 0x2}})
			}
		}(user)
	}
	wg.Wait()
	if got := len(manager.Sessions(session.Query{})); got != 1 {
		t.Fatalf("sessions = %d, want one shared device session", got)
	}
}
