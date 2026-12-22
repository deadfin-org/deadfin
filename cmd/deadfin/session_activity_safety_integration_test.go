// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/deadfin-org/deadfin/internal/dto"
	"github.com/deadfin-org/deadfin/internal/session"
	"github.com/deadfin-org/deadfin/internal/store"

	"golang.org/x/net/websocket"
)

// A durable device token authenticates independently from the in-memory
// session registry. Its first playback report after a process restart must
// establish a live session for its token owner, so the normal start/progress/
// stop lifecycle needs no password login to recover.
func TestApplicationPersistentDeviceTokenRestoresSessionForPlaybackAfterRestart(t *testing.T) {
	const runtimeTicks int64 = 20 * 60 * 10_000_000

	programData := filepath.Join(t.TempDir(), "program-data")
	first := newCompositionApplication(t, programData)
	owner, err := first.UserService().Create(t.Context(), "persistent-device-owner", "correct password")
	if err != nil {
		t.Fatalf("create token owner: %v", err)
	}
	token := issueSessionActivitySafetyToken(t, first, owner.ID)
	movieID := seedPlaystateTracerMovie(t, first, runtimeTicks)

	if err := first.Close(context.Background()); err != nil {
		t.Fatalf("close first application: %v", err)
	}
	app := newCompositionApplication(t, programData)
	if sessions := app.sessions.Sessions(session.Query{}); len(sessions) != 0 {
		t.Fatalf("reopened session registry = %#v, want no in-memory sessions", sessions)
	}

	positionTicks := runtimeTicks / 2
	for _, report := range []struct {
		name string
		path string
		body string
	}{
		{
			name: "start",
			path: "/Sessions/Playing",
			body: fmt.Sprintf(`{"ItemId":%q,"CanSeek":true,"PlayMethod":"DirectPlay","PlaySessionId":"persistent-token-session"}`, movieID.Dashed()),
		},
		{
			name: "progress",
			path: "/Sessions/Playing/Progress",
			body: fmt.Sprintf(`{"ItemId":%q,"CanSeek":true,"PositionTicks":%d,"PlayMethod":"DirectPlay","PlaySessionId":"persistent-token-session"}`, movieID.Dashed(), positionTicks),
		},
		{
			name: "stop",
			path: "/Sessions/Playing/Stopped",
			body: fmt.Sprintf(`{"ItemId":%q,"PositionTicks":%d,"PlaySessionId":"persistent-token-session"}`, movieID.Dashed(), positionTicks),
		},
	} {
		t.Run(report.name, func(t *testing.T) {
			record := authenticatedCompositionRequest(app.Router(), http.MethodPost, report.path, []byte(report.body), token)
			if record.Code != http.StatusNoContent {
				t.Fatalf("%s with persisted token status = %d, want %d; body: %s", report.name, record.Code, http.StatusNoContent, record.Body.String())
			}

			snapshot, found := app.sessions.Session("Deadfin Test", "deadfin-test-device")
			if !found {
				t.Fatal("persisted token request did not recreate its live session")
			}
			if snapshot.UserID != owner.ID {
				t.Fatalf("recreated session owner = %s, want token owner %s", snapshot.UserID, owner.ID)
			}
			if snapshot.Target.Generation == 0 {
				t.Fatal("recreated session has zero target generation")
			}

			switch report.name {
			case "start", "progress":
				if snapshot.NowPlaying == nil || snapshot.NowPlaying.ItemID != movieID {
					t.Fatalf("%s session playback = %#v, want active item %s", report.name, snapshot.NowPlaying, movieID.Dashed())
				}
				if report.name == "progress" && (snapshot.NowPlaying.PositionTicks == nil || *snapshot.NowPlaying.PositionTicks != positionTicks) {
					t.Fatalf("progress session position = %v, want %d", snapshot.NowPlaying.PositionTicks, positionTicks)
				}
			case "stop":
				if snapshot.NowPlaying != nil {
					t.Fatalf("stopped session still has active playback %#v", snapshot.NowPlaying)
				}
			}
		})
	}
}

// Two users signed in on one Client+DeviceID (Swiftfin on a shared Apple TV,
// #942) each report capabilities, open the socket and report playback with no
// 404 or 409. As pinned SessionManager.GetSessionInfo, the session belongs to
// the user who called last, and GET /Sessions shows that user's Now Playing.
func TestApplicationTwoUsersOnOneDeviceShareTheDeviceSession(t *testing.T) {
	const runtimeTicks int64 = 20 * 60 * 10_000_000

	app := newCompositionApplication(t, filepath.Join(t.TempDir(), "program-data"))
	whiskey, err := app.UserService().Create(t.Context(), "whiskey", "correct password")
	if err != nil {
		t.Fatalf("create user whiskey: %v", err)
	}
	nana, err := app.UserService().Create(t.Context(), "nana", "correct password")
	if err != nil {
		t.Fatalf("create user nana: %v", err)
	}
	movieID := seedPlaystateTracerMovie(t, app, runtimeTicks)
	users := []struct {
		name  string
		id    dto.UUID
		token string
	}{
		{name: "whiskey", id: whiskey.ID, token: issueSessionActivitySafetyToken(t, app, whiskey.ID)},
		{name: "nana", id: nana.ID, token: issueSessionActivitySafetyToken(t, app, nana.ID)},
	}

	server := httptest.NewServer(app.Router())
	defer server.Close()
	var sockets []*websocket.Conn
	defer func() {
		for _, socket := range sockets {
			_ = socket.Close()
		}
	}()

	var sessionID string
	for round := 0; round < 2; round++ {
		for _, user := range users {
			step := fmt.Sprintf("round %d %s", round, user.name)
			for _, request := range []struct {
				method, path, body string
			}{
				{http.MethodPost, "/Sessions/Capabilities?PlayableMediaTypes=Video&SupportedCommands=Play&SupportsMediaControl=true", ""},
				{http.MethodPost, "/Sessions/Capabilities/Full", `{"PlayableMediaTypes":["Video"],"SupportedCommands":["Play"],"SupportsMediaControl":true}`},
			} {
				var body []byte
				if request.body != "" {
					body = []byte(request.body)
				}
				record := authenticatedCompositionRequest(app.Router(), request.method, request.path, body, user.token)
				if record.Code != http.StatusNoContent {
					t.Fatalf("%s: %s %s status = %d, want %d; body: %s", step, request.method, request.path, record.Code, http.StatusNoContent, record.Body.String())
				}
			}

			sockets = append(sockets, dialSharedDeviceSocket(t, server.URL, user.token, step))

			for _, report := range []struct {
				path string
				body string
			}{
				{"/Sessions/Playing", fmt.Sprintf(`{"ItemId":%q,"CanSeek":true,"PositionTicks":0,"PlayMethod":"DirectPlay","PlaySessionId":"shared-device"}`, movieID.Dashed())},
				{"/Sessions/Playing/Progress", fmt.Sprintf(`{"ItemId":%q,"CanSeek":true,"PositionTicks":%d,"PlayMethod":"DirectPlay","PlaySessionId":"shared-device"}`, movieID.Dashed(), int64(round+1)*10_000_000)},
			} {
				record := authenticatedCompositionRequest(app.Router(), http.MethodPost, report.path, []byte(report.body), user.token)
				if record.Code != http.StatusNoContent {
					t.Fatalf("%s: POST %s status = %d, want %d; body: %s", step, report.path, record.Code, http.StatusNoContent, record.Body.String())
				}
			}

			snapshot, found := app.sessions.Session("Deadfin Test", "deadfin-test-device")
			if !found {
				t.Fatalf("%s: device session is missing", step)
			}
			if sessionID == "" {
				sessionID = snapshot.ID
			}
			if snapshot.ID != sessionID {
				t.Fatalf("%s: device session ID = %s, want stable %s", step, snapshot.ID, sessionID)
			}
			if snapshot.UserID != user.id {
				t.Fatalf("%s: device session user = %s, want caller %s", step, snapshot.UserID, user.id)
			}
			if snapshot.NowPlaying == nil || snapshot.NowPlaying.ItemID != movieID {
				t.Fatalf("%s: device session playback = %#v, want item %s", step, snapshot.NowPlaying, movieID.Dashed())
			}

			listed := authenticatedCompositionRequest(app.Router(), http.MethodGet, "/Sessions", nil, user.token)
			if listed.Code != http.StatusOK {
				t.Fatalf("%s: GET /Sessions status = %d; body: %s", step, listed.Code, listed.Body.String())
			}
			var sessions []struct {
				UserID         dto.UUID        `json:"UserId"`
				UserName       string          `json:"UserName"`
				NowPlayingItem json.RawMessage `json:"NowPlayingItem"`
			}
			if err := json.Unmarshal(listed.Body.Bytes(), &sessions); err != nil {
				t.Fatalf("%s: decode GET /Sessions: %v", step, err)
			}
			if len(sessions) != 1 || sessions[0].UserID != user.id || sessions[0].UserName != user.name || len(sessions[0].NowPlayingItem) == 0 || string(sessions[0].NowPlayingItem) == "null" {
				t.Fatalf("%s: GET /Sessions = %s, want one session of %s with a Now Playing item", step, listed.Body.String(), user.name)
			}
		}
	}
}

func dialSharedDeviceSocket(t *testing.T, serverURL, token, step string) *websocket.Conn {
	t.Helper()

	config, err := websocket.NewConfig("ws"+strings.TrimPrefix(serverURL, "http")+"/socket", serverURL)
	if err != nil {
		t.Fatalf("%s: websocket config: %v", step, err)
	}
	config.Header.Set("Authorization", `MediaBrowser Client="Deadfin Test", Device="Deadfin Browser", DeviceId="deadfin-test-device", Version="1.0", Token="`+token+`"`)
	socket, err := websocket.DialConfig(config)
	if err != nil {
		t.Fatalf("%s: dial /socket: %v (a 409 here is #942)", step, err)
	}
	return socket
}

func issueSessionActivitySafetyToken(t *testing.T, app *application, userID dto.UUID) string {
	t.Helper()

	device, err := app.UserService().IssueToken(t.Context(), store.Device{
		UserID:     userID,
		AppName:    "Deadfin Test",
		AppVersion: "1.0",
		DeviceName: "Deadfin Browser",
		DeviceID:   "deadfin-test-device",
	})
	if err != nil {
		t.Fatalf("issue persistent device token: %v", err)
	}
	if device.AccessToken == "" {
		t.Fatal("issued persistent device token is empty")
	}
	return device.AccessToken
}
