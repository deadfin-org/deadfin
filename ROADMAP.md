# Roadmap

This page lists the work that comes next, in rough order. Plans change with
alpha feedback. To ask for something, open a feature request or start a
[discussion](https://github.com/deadfin-org/deadfin/discussions).

## Now: v0.4.0

v0.4.0 is the current release. It adds Live TV with M3U tuners and XMLTV
guides, remote transcode workers, playback that continues through a server
restart, the stream edge, and server replicas on PostgreSQL. The
[changelog](CHANGELOG.md) lists every change. Fixes for what alpha testers
and daily use find go into 0.4.x releases.

## Next: v0.5.0

- **Jellyfin 12.4.** Move the behavior reference from Jellyfin 12.0 to 12.4,
  so Deadfin serves the API that current Jellyfin apps expect.
- **Dolby Vision on Apple TV.** Convert Dolby Vision profile 7 to profile
  8.1 when Deadfin remuxes, so an Apple TV plays UHD Blu-ray rips in Dolby
  Vision.
- **Import from Emby Server.** Users, watch state, playlists, collections
  and libraries, as the Jellyfin importer does.
- **Artwork.** Artist images for music, and the embedded cover of an EPUB
  book as its primary image.
- **Replicas and PostgreSQL.** Each replica picks only the encoders its own
  GPU has. A PostgreSQL switchover gives a short retry and then a 503 with
  `Retry-After`, in place of errors.

## Planned

### Live TV

1. Xtream tuners: channels and guide from an Xtream-compatible source.
2. Logical channels with more than one source, and failover between them.
3. Parental ratings and adult-category controls per user.
4. Series artwork and genres for guide programmes.
5. DVR: timers and recordings.
6. A native HDHomeRun tuner type.

### SyncPlay

Group watching with SyncPlay, as in Jellyfin. The work starts with a design
spike.

### Transcoding

- **Hardware detection.** Find the GPU's decoders and encoders at startup
  and turn them on.
- **NVENC fallback.** Transcode in software when NVENC sessions or GPU
  memory run out.
- **Worker priority.** An ordered list of transcode workers, with spill to
  the next one under load.

### Playback

- **Playback decisions per client.** The server ranks the ways a client can
  play a file and picks the best one for that client.
- **Playback diagnostics.** A clear answer to "why did this transcode?" for
  each playback.

### Requests and media lifecycle

- **Request and catalog API.** A Deadfin-native API under `/deadfin/v1/`,
  with an OpenAPI description, for requests, the catalog and events.
- **Seerr integration.** Requests from Seerr flow through the native API.
- **Media lifecycle.** Rules that find watched or stale media and clean it
  up safely, with awareness of hard links on NFS.

### Imports

- **Import from Plex.** Home users and watch state, and an ongoing
  watch-state sync from Plex to Deadfin.

### Anime

- Franchise collections built from AniList relations.
- Dual Japanese and English subtitles with furigana.
- Anime episode metadata from TVDB and AniDB.

### Jellyfin parity

- OMDb and studio-image metadata providers.
- Remote image search and item lookup that match Jellyfin's listings and
  pagination.

### Hosts

- **arm64 NAS hosts.** Run and measure Deadfin on an arm64 NAS.
