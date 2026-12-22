# Client compatibility

How each Jellyfin client works against Deadfin, and how each result was
found. Every result names its test method, client version, date and limits
under [Evidence](#evidence).

To add a result, test a client with the steps below and open a
"Client compatibility report" issue.

## Legend

| Mark | Meaning |
|---|---|
| **pass (app)** | The real app ran against Deadfin and the step worked. The evidence entry names the device. |
| **fail (app)** | The real app ran and the step failed. The entry names the issue. |
| **QA matrix** | Covered by the Apple TV QA matrix: PlaybackInfo decision, server check and a macOS AVPlayer probe, with no Apple TV run. Per-cell results, open failures included, are in [atv-matrix.md](../qa/atv-matrix.md). |
| **pass (API)** | Only request-level evidence: the client's device profile and URLs, taken from its source or a captured profile, were sent to Deadfin, and the answers were checked. The real app was not run for this cell. |
| **not verified** | No result yet. Steps are under [How to test a client](#how-to-test-a-client). |
| **n/a** | The client or Deadfin does not have the feature. |

## Matrix

| Client | Login and QuickConnect | Browse | Direct play | Transcode | Subtitles | Resume sync |
|---|---|---|---|---|---|---|
| jellyfin-web 12.0 (Chromium) | pass (app): wizard [E1]; password sign-in, QuickConnect [E7, E8] | pass (app): home, latest, next up, libraries, search, favorites [E1, E7] | pass (app): MKV H.264/AAC, MP4 H.264/AAC [E7, E8] | pass (app): H.264 at 1.5 Mbit/s, seek [E7] | ASS: pass (app) [E7]. SRT, embedded and sidecar: fail (app), #934 [E7, E8] | pass (app): resume on a second client, Next Up, autoplay; guest policy [E7, E8]. Mark played and favorite: fail (app), #938 [E8] |
| deadfin-web 0.4.0-rc.1, bundled (Chromium) | pass (app): password sign-in [E7]. QuickConnect: not verified | pass (app): home, libraries [E7] | not verified (the test library has no MP4; MKV plays over HLS) [E7] | pass (app): H.264 with ASS burned in, seek [E7] | fail (app): a change from a burned-in ASS track keeps it, deadfin-web#116 [E7] | position saved: pass (app). Resume: fail (app), starts at 0, deadfin-web#117 [E7] |
| Swiftfin tvOS 1.4.1, native player (AVPlayer) | not verified (E4 used an existing sign-in) | pass (app) [E4] | pass (app): HDR10 HEVC [E4]. Dolby Vision profile 7 remux: fail (app) on rc.5, fix in rc.6 [E5]; QA matrix pass on v0.4.0-rc.4 [E9]; Apple TV pass with Swiftfin 1.7.2 [E10] | fail (app) on rc.5 at 20 Mbit/s, fix in rc.6 [E5]; QA matrix pass on v0.4.0-rc.4 [E9]; Apple TV pass with Swiftfin 1.7.2 [E10]. QA matrix [E3] | QA matrix [E3, E9] | pass (app) [E4] |
| Swiftfin tvOS 1.7.2, AVPlayer | pass (app): QuickConnect [E10] | pass (app) [E10] | pass (app): HEVC HDR10 MKV; Dolby Vision profile 7 remux as the HDR10 base layer or an H.264 SDR transcode, chosen by AVPlayer [E10] | pass (app): HEVC HDR10 at 20 Mbit/s to H.264 1440p SDR, seek [E10] | not verified | pass (app): resume at the saved position [E10]. Now Playing and stop with two users on one device: fail, #942 [E10] |
| Swiftfin tvOS 1.7.2, MPV player | not verified | not verified | not verified | not verified | not verified | not verified |
| Swiftfin tvOS 1.4.1 and iOS, VLC player | not verified | not verified | QA matrix [E3, E9]; pass (API), iOS profile: every test file [E2] | pass (API), iOS native profile: HEVC, AV1, ASS and PGS sources transcode [E2] | pass (API): SRT, ASS, PGS as External [E2] | not verified |
| SharkParty (tvOS) | not verified | not verified | QA matrix [E3, E9] | QA matrix [E3, E9] | QA matrix [E3, E9] | not verified |
| Infuse 8.5.7 for Mac (free tier) | pass (app) on v0.3.0-rc.3: password sign-in [E6]. Saved share on v0.4.0-rc.4 [E11] | pass (app): Home rows, libraries, search [E6, E11] | pass (app): direct stream, no transcode, seek [E6, E11]. 4K needs Infuse Pro [E11] | n/a (Infuse direct-plays) | ASS: pass (app) [E11]. Others: not verified | pass (app): resume at the server position, progress saved [E11] |
| Infuse (Apple TV) | not verified | not verified | pass (API), Infuse-shaped profile: every test file [E2] | n/a (Infuse direct-plays) | pass (API): SRT External, ASS and PGS embedded [E2] | not verified |
| Jellyfin Android (phone) | not verified | not verified | not verified | not verified | not verified | not verified |
| Jellyfin Android TV | not verified | not verified | pass (API), ExoPlayer profile: all but AV1 [E2] | pass (API): AV1 transcodes to H.264 [E2] | pass (API): SRT External; ASS and PGS burned in (Encode) [E2] | not verified |
| Jellyfin Media Player | not verified | not verified | not verified | not verified | not verified | not verified |
| Findroid | not verified | not verified | not verified | not verified | not verified | not verified |
| Streamyfin | not verified | not verified | not verified | not verified | not verified | not verified |
| Chromecast (from jellyfin-web or Android) | n/a | n/a | not verified | not verified | not verified | not verified |
| DLNA | n/a | n/a | n/a: Deadfin has no DLNA server | n/a | n/a | n/a |

## Evidence

**E1. Fresh-install pass, jellyfin-web in Chromium.** 2026-10-12. Deadfin
`master` 863451d (between v0.2.31 and v0.2.32), SQLite, default settings,
jellyfin-web 12.0 from `jellyfin/jellyfin:12.0-rc2` (by digest), generated
test media (H.264, HEVC 10-bit, AV1, multi-audio, sidecar SRT, embedded ASS
and PGS, FLAC and MP3). Limits: no TMDb key, so no remote metadata; the
playback columns were not run in the browser.

**E2. Request replay.** 2026-10-12, same server and media as E1.
PlaybackInfo with each client's real device profile (Swiftfin iOS VLC and
native from Swiftfin source, Jellyfin Android TV ExoPlayer, an Infuse-shaped
profile), then a fetch of every returned URL. Also checked this way:

- **Low-bandwidth transcode** (H.264/AAC HLS at 1.5 Mbit/s): every test file
  without a sidecar subtitle transcodes. The first segment of the HEVC 10-bit
  file came back in 0.86 s.
- **Music**: direct play of FLAC and MP3 through `/Audio/{id}/universal`
  works, with album art.

Limits: no app ran. A pass shows that Deadfin gives the answer the app
expects, not that the app plays it.

**E3. Apple TV playback QA matrix.** 2026-10-12 to 2026-10-13, Deadfin
v0.2.32 to v0.2.35, against a real library (about 50 cells: containers,
codecs, HDR, audio, subtitles, seeks). Three player profiles transcribed
from source: SharkParty AVPlayer, SharkParty VLC (also stock Swiftfin's
default player) and stock Swiftfin AVPlayer. For each cell: the PlaybackInfo
decision against the expected decision, a server-side check of every
fetched playlist and segment, and an AVFoundation playback probe on an
Apple silicon Mac (start time, seeks, decode errors). Method, cells and
results: [../qa/atv-matrix.md](../qa/atv-matrix.md). Limits: the probe is
macOS AVFoundation, not tvOS; the operator column (a person watching each
cell on an Apple TV) is open. SharkParty's own tvOS simulator evidence is its
CI install-and-launch check.

**E4. Household use, Swiftfin on Apple TV.** 2026-10-14 to 2026-10-15,
Deadfin v0.3.0-rc.3 to v0.3.0-rc.5, Swiftfin tvOS 1.4.1 with the native player on an
Apple TV 4K, against a real library (movies and series). Browse, play
and resume work in daily use. Guardians of the
Galaxy (HEVC Main 10, HDR10, 2160p) direct-plays. Limits: one household, one
device; the client was already signed in, so QuickConnect and a new sign-in
were not part of this run.

**E5. Swiftfin tvOS AVPlayer failures, #587.** 2026-10-15, Deadfin
v0.3.0-rc.5, Swiftfin tvOS 1.4.1 native player on Apple TV.

- Dolby Vision profile 7 (`DOVIWithEL`) MKV remuxes show "Unable to load
  this item". The init segment carried a profile 7 `dvcC` under an `hvc1`
  master playlist.
- An HEVC HDR10 2160p movie at a 20 Mbit/s limit, which forces an H.264 QSV
  transcode, stops. The master playlist advertised a lower H.264 level than
  the encoder wrote.

PR #588 fixes both (D-65, D-66) and is in v0.3.0-rc.6. On macOS
AVFoundation the fixed streams play. As of 2026-10-15, the Apple TV retest
on rc.6 is pending. The Apple TV check for #523 (AVPlayer -12318 on QSV
transcodes) is part of the same retest. On 2026-12-21 both fixed streams
pass the server check and the macOS AVPlayer probe on v0.4.0-rc.4 [E9]. The
Apple TV retest passes with Swiftfin tvOS 1.7.2 on v0.4.0-rc.4 [E10].

**E6. Infuse 8.5.7 for Mac.** 2026-10-14, Deadfin v0.3.0-rc.3, Infuse for
Mac (client `Infuse-Direct`, free tier) on an Apple silicon Mac, against a
real library. Password sign-in, library browse and playback of a movie
work; the server reported a direct stream with no transcode. Two defects
found and fixed in v0.3.0-rc.4: Home rows were empty because
`/Items/Latest` returned 400 (#571), and `GET /MediaSegments/{itemId}`
returned 404 (#572). Limits: the free tier blocks TrueHD, AC-3 and lossless
audio tracks, so Infuse picks the first track it can decode; audio
cells need Infuse Pro. Infuse for Mac is not Infuse on Apple TV.
The Infuse column of the QA matrix is #569. The v0.4.0 rerun is E11.

**E7. jellyfin-web 12.0.0 and bundled deadfin-web in Chromium.** 2026-12-21.
Deadfin v0.4.0-rc.4 (`deadfin-dev`, build `dev-1e070e7b9fce`, PostgreSQL)
with a real library (movies, series, anime). jellyfin-web 12.0.0 from
`jellyfin/jellyfin:12.0`
(`sha256:baba630419915985442f315f08b0cf46d9f4c8a0cc4bd38e94a6d35751dd5ef5`),
served on its own origin. deadfin-web 0.4.0-rc.1, the client in the image.
Chromium 156 on an Apple silicon Mac. Test item: an MKV episode, H.264 1080p,
AAC, an ASS default track and a SubRip track. The server Sessions API gave
the play method for each step.

- jellyfin-web: QuickConnect sign-in (the code approved through the API as
  the same user). The MKV direct-plays; a seek lands. At
  1.5 Mbit/s the server transcodes to H.264 1280x720 and play continues at
  the same position. ASS shows through jellyfin-web's libass renderer.
  SubRip does not show: jellyfin-web asks for
  `Subtitles/{index}/0/Stream.js` (JSON track events) and Deadfin answers
  400 (#934). Stop at 13:29, then Resume starts at 13:29.
- deadfin-web: password sign-in, home, libraries. The MKV plays over HLS with
  the ASS track burned in; a seek lands. A change to the SubRip track or to
  Off keeps the burned-in ASS (deadfin-web#116). Stop at 12:44 saves the
  position; Resume then starts at 0:00, and a stop after 20 s clears the
  saved position (deadfin-web#117).

Limits: one item for the playback steps; no MP4 in this library, so
deadfin-web direct play was not run. In this library each season folder of
some series is a library root, so browse shows one series per season: this
is the library layout, not a client defect.

**E8. jellyfin-web 12.0.0 on master 594b37ca.** 2026-12-21. A local build of
`master` 594b37ca (the v0.4.0 code), SQLite, on an Apple silicon Mac, with
generated media: an MP4 (H.264, AAC) with a sidecar SRT, and a series of
three HEVC 10-bit MKV episodes. Same jellyfin-web and Chromium as E7.
Startup wizard through the API, then in jellyfin-web: password sign-in;
direct play of the MP4; the sidecar SRT fails as in E7 (#934). Stop at 2:39
saves the position. Episode 1 played to the end is marked played, episode 2
starts by itself, and Next Up shows episode 2. Limits: generated media; no
transcode step on this server.

Guest policy (D-134, #920) on the same build: a second user with
`DisableWatchHistory: true` set by `POST /Users/{userId}/Policy` (read back
true). In jellyfin-web as that user: the MP4 plays in direct play and stops
at 2:39; episode 1 plays to the end and episode 2 starts by itself. The
session shows the user and position during playback. After each stop the
user has no resume position, `Played`, `PlayCount` or `LastPlayedDate` on
the movie and on episodes 1 and 2, and Continue Watching and Next Up stay
empty. Mark played and favorite in jellyfin-web do not save, for every user:
jellyfin-web 12.0.0 sends `POST /Users/{userId}/PlayedItems/{itemId}` and
`/Users/{userId}/FavoriteItems/{itemId}`, and Deadfin returns 404 (#938).
Through `POST /UserPlayedItems/{itemId}`, `/UserFavoriteItems/{itemId}` and
`/UserItems/{itemId}/UserData` the marks, favorite and likes save for the
guest, and Next Up then shows episode 2. A policy save without the field
keeps it true.

**E9. Apple TV QA matrix, targeted cells and decision replay.** 2026-12-21,
household server on v0.4.0-rc.4 (`0.4.0-rc.4`, QSV), method as in E3, macOS
AVPlayer probe on an Apple silicon Mac (macOS 15.8).

- **Dolby Vision profile 7 remux (ATV-V08, #587).** For the AVPlayer
  profiles the master playlist says `hvc1.2.4.L153.B0`, `VIDEO-RANGE=PQ`,
  and the init segment is `hvc1` with `hvcC` and no `dvcC`. Probe: Spaceballs
  (the #587 item), Crocodile Dundee and The Da Vinci Code pass. The first
  frame comes in 0.4-2.1 s, there are no stalls, every seek lands on target,
  and the first frame after a 5 min seek comes in 1.5-2.1 s.
- **20 Mbit/s from 4K HDR10 (#587, second case).** Guardians of the Galaxy
  with the stock Swiftfin AVPlayer profile at 20 Mbit/s: an H.264 QSV
  transcode at 2560x1440, tone-mapped to SDR. With the profile's
  `h264-level=80`, the master says `avc1.640033` and the init is High@5.1.
  With no level in the profile, the master says `avc1.640032` and the init
  is High@5.0. Probe, both variants: first frame in 2.0-2.1 s, no stalls,
  seeks land on target, and the first frame after a 5 min seek comes in
  3.4-4.8 s. The level-8.0 run logged one -12889 ("No response for media
  file in 3.003s") at a 5 min seek and played on; this is the transcode seek
  latency in the QA matrix notes.
- **Decision replay.** `qamatrix map` for all cells: 175 runs with three
  player profiles (SharkParty AVPlayer, SharkParty VLC, which is also stock
  Swiftfin's default, and stock Swiftfin AVPlayer). The 158 runs whose source
  is also in the checked-in matrix (v0.2.33, rc.8 for the Interaction cells)
  have the same decisions. Two runs differ from the cell's expected decision
  because of the mapped item, not the server: in ATV-V08 The Da Vinci Code
  has TrueHD, so SharkParty VLC remuxes the audio; in ATV-A07 the mapped item
  is AV1, so SharkParty VLC transcodes the video (as in ATV-V10).

Limits: macOS AVFoundation, not tvOS; no person watched the TV. E10 has
the Apple TV run of the two #587 cells.

**E10. Swiftfin tvOS 1.7.2 AVPlayer on Apple TV, #935.** 2026-12-21,
household server on v0.4.0-rc.4 (QSV), Swiftfin tvOS 1.7.2 from the App
Store (version from `/Sessions`), player AVPlayer, Apple TV 4K (3rd
generation), tvOS 27.2. Swiftfin 1.7.2 offers AVPlayer and MPV; it has no
VLC player. Sign-in with QuickConnect. A person at the TV ran each cell; the
server, the ingress access log and `/Sessions` give the times and decisions.
The person could not read the TV's picture mode, so the mode below comes from
the server decision.

- **Dolby Vision profile 7 remuxes (Auto bitrate).** The master playlist for
  both titles has the same two variants: `hvc1.2.4.L153.B0`, `VIDEO-RANGE=PQ`
  (HEVC copy, HDR10 base layer, D-65) and `avc1.640029`, `VIDEO-RANGE=SDR`
  (H.264 QSV transcode, tone-mapped), as in pinned
  `DynamicHlsHelper` ("H.264 SDR entrance for backward compatibility").
  AVPlayer picks the variant. Spaceballs (93 Mbit/s video): AVPlayer took
  the H.264 SDR variant; data 7 s after `PlaybackInfo`, start under 5 s by
  the person's report, and seeks resume "within a few seconds". Beverly Hills
  Cop (73 Mbit/s video): AVPlayer took the HEVC HDR10 variant, resumed at
  8:30, seeks quick. Both: pass.
- **HEVC HDR10 MKV, Auto bitrate.** Guardians of the Galaxy direct-plays
  (`/Videos/{id}/stream?static=true`); seeks very fast. Pass.
- **20 Mbit/s from 4K HDR10 (#587, second case).** Guardians of the Galaxy:
  H.264 QSV, High, level 5.1, 16.4 Mbit/s, 2560x1440, tone-mapped to
  BT.709 SDR, 3 s fMP4 segments. Init segment 2 s and first media segment 3 s
  after `PlaybackInfo`; 2 minutes with no stop. After the 5 min skip the
  first new segment came 4 s later; the person reports a resume within about
  8 s. Pass.
- **Sessions with two users on one device.** Swiftfin on this TV holds two
  Deadfin users with one `DeviceId`. After a restart, `POST
  /Sessions/Capabilities`, `/Sessions/Playing` and `/Sessions/Playing/Stopped`
  from the second user return 404 and `/socket` returns 409. Playback and
  progress (resume position) work; Now Playing and remote control do not,
  and a transcode runs until its idle timeout after stop (#942).

Log reading: the ingress logs a request when it ends, so a direct-play range
read appears only after the player closes it. HLS segments log one line per
segment.

Limits: one Apple TV; picture mode from the server decision; subtitle cells
not run.

**E11. Infuse 8.5.7 for Mac on v0.4.0-rc.4, #936.** 2026-12-21, household
server on v0.4.0-rc.4, Infuse for Mac (client `Infuse-Direct`, free tier) on
an Apple silicon Mac, the share from E6 with its saved sign-in. Home shows
Continue Watching, Next Up and Latest from Deadfin; libraries and search
("Guardians") work. A 1080p H.264 AAC episode with ASS and SRT tracks resumes
at the server position (11:25); `/Sessions` shows DirectStream with no
transcode; a 30 s seek works; ASS dialogue and positioned signs render. The
progress reports save the position on the server. Guardians of the Galaxy
(4K HDR10) opens the "Upgrade to Infuse PRO" dialog: the free tier plays up
to 1080p. Limits: no new password sign-in; the change to SRT and to Off was
not checked; PGS not run.

## How to test a client

Use one test server with your own media. Use a
movie with an external `.srt`, a movie with two audio tracks, an HEVC 10-bit
file, and a series with at least three episodes. For each client, record pass
or fail per column, the client version, and the server log for each
failure (`docker logs deadfin`).

### Every client: the six columns

1. **Login and QuickConnect.** Add the server by URL. Sign in with a password.
   Sign out. Choose QuickConnect in the client, then in jellyfin-web go to
   Profile → Quick Connect and enter the code. The client must sign in.
2. **Browse.** Open Home: Continue Watching, Next Up, Latest. Open each
   library. Search for a movie title. Open a series, a season, an episode.
3. **Direct play.** Play the H.264 movie. In Dashboard → Activity or the
   playback info overlay, the method must be Direct Play. Seek forward 30 s.
4. **Transcode.** Set the client's quality to the lowest bitrate (for example
   720p 1 Mbit/s). Play the HEVC file. The dashboard must show Transcoding.
   Seek forward.
5. **Subtitles.** Play the movie with the external `.srt`. Turn on English
   subtitles, then change to another track, then off. Change the audio
   track. Repeat once with a low bitrate (transcode).
6. **Resume sync.** Play an episode for 2 minutes and stop. On a second
   client (or jellyfin-web), the episode must be in Continue Watching at the
   same position. Resume it there. Play to the end; Next Up must show the
   next episode.

### Client notes

- **Swiftfin iOS and tvOS**: test both players (Settings → Video Player →
  Native and VLC in 1.4.1, AVPlayer and MPV in 1.7.2). The native player transcodes MKV, so also run step 5 with an
  MKV file and a sidecar SRT. On tvOS, also test QuickConnect
  for a user that is already signed in (known Swiftfin defect C-1 in
  [../swiftfin-client-defects.md](../swiftfin-client-defects.md)).
- **Jellyfin Android and Android TV**: test ExoPlayer (default) and, on the
  phone, the web player. Play the AV1 file: Android TV must transcode it.
- **Infuse**: add the server as Jellyfin. Infuse syncs state on its own
  schedule: in step 6, pull to refresh before you check.
- **Jellyfin Media Player**: it uses jellyfin-web from the server.
- **Findroid, Streamyfin**: test downloads too (offline play, then sync the
  played state when back online).
- **Chromecast**: cast from jellyfin-web and from Jellyfin Android. The cast
  receiver fetches the stream itself; record whether it plays and whether
  the position syncs back.
- **DLNA**: not available in Deadfin. Record only whether a DLNA client finds
  anything (it must not).
