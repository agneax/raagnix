# Changelog

All notable changes to **Raagnix** are documented in this file.

## [1.2.16] - 2026-12-24

### Changed & Fixed
- **New App Icon Across All Platforms**: Applied the obsidian-plum (`#170b12`) rounded-square music note icon with the warm gold-to-ember (`#ffc15a` → `#ff4a24`) gradient across `assets/icon.svg`, `resources/icon.svg`, `resources/icon.png`, `assets/AppIcon.icns`, and Android adaptive & mipmap launcher icons.
- **Mobile Lyrics Fix & YouTube Music Fallback**: Fixed artist extraction from `Song · Artist · Duration` subtitles, stripped `(From "...")` noise from track titles, added `"Loading lyrics..."` state, and added native YouTube Music `timedLyricsData` (`ANDROID_MUSIC`) + `musicDescriptionShelfRenderer` (`WEB_REMIX`) lyrics fallback alongside LRCLIB.

## [1.2.15] - 2026-12-23

### Fixed
- **Android Gradle Maven Mirror**: Added Google's official Maven Central mirror (`maven-central.storage-download.googleapis.com`) ahead of `mavenCentral()` in `packaging/android/settings.gradle.kts` to eliminate `429 Too Many Requests` errors on CI.

## [1.2.14] - 2026-12-23

### Fixed
- **macOS Universal DMG Build**: Added `--enable-cross-compile --arch=arm64 --target-os=darwin --extra-cflags="-arch arm64" --extra-ldflags="-arch arm64"` to `scripts/build-ffmpeg.sh` for `darwin-arm64` so `lipo` universal bundling succeeds on `macos-15-intel`, and included `scripts/build-ffmpeg.sh` in the macOS cache key.

## [1.2.13] - 2026-12-23

### Fixed & Added
- **Mobile Playback Reliability**: Fixed `onIsPlayingChanged` falsely flipping UI to paused while buffering, removed `Origin`/`Referer` headers from `googlevideo.com` media requests, added `IOS` client (`20.10.4`) + `hlsManifestUrl` fallback in `resolveAudioStream`, and updated `VISIONOS` User-Agent to match desktop.
- **Hero Card Music Albums**: Added a scrollable row of clickable music albums & mixes directly inside the Home **"Good evening/afternoon, Agni."** hero card.

## [1.2.12] - 2026-12-23

### Changed & Fixed
- **Echo-Inspired Mobile UI & Top Search Bar**: Replaced the flat sticky header box with a seamless floating liquid-glass search bar (`backdrop-filter: blur(28px)`), added a clear (`×`) button, fixed mini-player rounded-square artwork, and added an Apple/Echo-style 2-column gradient mood grid in **Explore**.
- **Live Search Suggestions & Smart Filters**: Added debounced `music/get_search_suggestions` dropdown + recent search history and `All` / `Songs` / `Albums` / `Artists` / `Playlists` filter chips.
- **Dynamic Recommendations & Radio**: Added `next` endpoint Up Next Radio (`fetchUpNext` & `startRadio`) for automatic queue continuation and a **Recommended for you** shelf on **Home**, plus a **Song DNA** tab in the fullscreen player.
- **Track Options Bottom Sheet with Icons**: Added a `⋮` options sheet (`Play now`, `Play next`, `Add to queue`, `Save to Liked`, `Download for offline`, `Start Radio`, `Share`) with crisp SVG icons, freeing horizontal space on track rows.
- **Live Android Media Notifications**: Added `MediaSession` + `Notification.MediaStyle` in `MainActivity.java` with live-updating track metadata, album art, playback progress, and Previous / Play-Pause / Next notification controls.

## [1.2.11] - 2026-12-23

### Fixed
- **macOS Release Runner**: Switched `build-macos` to `macos-15-intel` to avoid GitHub `arm64` macOS runner queue failures, and fixed `build-macos-fallback` `if: always() && ... != 'success'` condition so macOS Universal builds always complete and publish.

## [1.2.10] - 2026-12-23

### Fixed
- **Mobile Search**: Passed `visitorData` to all InnerTube `innerTube()` bridge calls, added an explicit submit button & Enter-key handler for Android soft keyboards, extracted `navigationEndpoint` from flex-column title runs, and added a Songs-filter search fallback.
- **Mobile Offline Downloads**: Added native `downloadTrack`, `deleteDownload`, and `getDownloadedIds` in `MainActivity.java` saving `.m4a` audio files into app storage for instant offline ExoPlayer playback, plus Download buttons on track rows & fullscreen player and an `Offline` tab in Library.

## [1.2.9] - 2026-12-23

### Fixed
- **Desktop Auto-Next & Range Reader**: Fixed `youtubeRangeReader` returning premature `io.EOF` when a full HTTP 200 stream ended early, and guarded `poll()` with `a.stream.busy()` so stale `Advanced()` handoff tags cannot auto-skip tracks.
- **Desktop Lyrics**: Cleared stale `l.err` on successful retry, stripped `(Lyrics)`/`(Live)`/`(Explicit)`/`(feat. ...)` noise from titles during prefetch and lookup, respected `StaticLyrics` in fullscreen mode, and applied `l.offset` in notch lyrics.
- **Android Mobile Playback & Bridge**: Matched `DefaultHttpDataSource` User-Agent and `Origin`/`Referer` headers to each resolved InnerTube client, added automatic fallback client retry on `PlaybackException`, buffering state events, sub-second `seekTo`, playback speed (`0.75x–2x`), and native hardware `Equalizer` controls.
- **Android Mobile UI & Parity**: Added `itemSectionRenderer` / `musicCardShelfRenderer` / `musicMultiRowListItemRenderer` / `musicImmersiveHeaderRenderer` parsing, Podcasts search fallback, live auto-scrolling synced lyrics with LRCLIB search fallback, Library tab (Saved, History, Listening Stats), Queue manager (add, reorder, remove, clear, autoplay), 5-band Equalizer presets, 3D tilt album art, shimmer skeletons, and `>= 44px` touch targets.
- **macOS & CI/CD Workflows**: Upgraded `build-macos` in `release.yml` to `macos-15` with `actions/cache@v4` to produce the full Universal `.dmg` (with `ubuntu-latest` fallback), and aligned `ci.yml` Linux matrix and Android `versionCode`.

## [1.2.8] - 2026-12-22

### Fixed
- **True Outer Rounded Corners on Linux PC**: Applied a pure-Go (`purego`) `gdk_window_shape_combine_region` `20px` rounded-corner mask on the outer GTK/GDK window (automatically un-clipped when maximized or fullscreen), eliminating the flat rectangular outer window on Linux.

## [1.2.7] - 2026-12-22

### Fixed
- **Android Playback Crash**: Added `WAKE_LOCK` and `ACCESS_WIFI_STATE` permissions, removed unsafe `requestAudioFocus(null, ...)` and `WAKE_MODE_NETWORK` calls, and guarded `ExoPlayer` startup against `Throwable`.
- **Faster Mobile Loading**: Pre-fetched `visitorData` on app launch, tightened InnerTube HTTP timeouts (`7s`/`10s`), and cached the Home feed in `localStorage` for instant startup.

## [1.2.6] - 2026-12-22

### Fixed
- **Mobile HD Cover Artwork**: Upgraded YouTube Music thumbnail URLs in the Android app to `640×640` (`w640-h640-l90-rj`) and `sddefault` so album art is crisp on high-DPI mobile displays.

## [1.2.5] - 2026-12-22

### Fixed
- **Android Build**: Removed unused `androidx.annotation.OptIn` import so `Media3 ExoPlayer` compiles cleanly.
- **PC Rounded Panels**: Made the desktop navigation rail (`24px` radius), main content sheet (`28px` radius), and floating player bar (`22px` radius) visibly rounded across Linux, Windows, and macOS.

## [1.2.4] - 2026-12-22

### Changed
- **New App Icon**: Redesigned the rounded-square SVG icon (`assets/icon.svg`, `resources/icon.svg`) with a dark obsidian-ember base, glowing ember ring, and white music note across Linux, Windows, macOS (`AppIcon.icns`), and Android adaptive/mipmap icons.
- **Android Playback (Media3 ExoPlayer)**: Switched Android audio playback to `androidx.media3:media3-exoplayer:1.5.0` to natively support YouTube's fragmented `ftypdash` (`audio/mp4`) and `audio/webm` streams.
- **Android Status Bar Fix**: Enabled `fitsSystemWindows` and `windowOptOutEdgeToEdgeEnforcement` so the mobile UI never overlaps the Android status bar.
- **PC Window Corners**: Fixed Linux X11 window corner rendering so GTK native rounded corners render cleanly without black corner artifacts.

## [1.2.3] - 2026-12-22

### Fixed
- **Android APK In-Place Updates**: Signed release APKs with a permanent keystore (`ANDROID_KEYSTORE_B64`) and incrementing `versionCode` so updates install cleanly without uninstalling first.
- **Android Music Playback**: Fetched `visitorData` via `/youtubei/v1/visitor_id` and resolved direct audio streams via `VISIONOS` / `ANDROID_VR` with matching `User-Agent` and `WakeLock` support.
- **Android Mobile UI**: Compacted the Home hero so music shelves appear above the fold, added clickable Explore mood chips, and upgraded the floating pill mini-player.
- **PC Rounded Corners**: Added `CornerRadius: 24`, Linux transparent window support, and `20px` outer shell & player-bar corner rounding.

## [1.2.2] - 2026-12-22

### Changed
- Split Linux release builds into native `linux-amd64` (`ubuntu-latest`) and `linux-arm64` (`ubuntu-24.04-arm`) runners.
- Cleaned `resources/darwin-*` before `mygo build -platform darwin/universal -skip-dmg` so macOS Universal `.app` builds cleanly on Linux runners.

## [1.2.1] - 2026-12-22

### Changed
- Fixed macOS Universal build to cross-compile reliably on Linux runners (`Raagnix.app` `.zip`) without macOS runner queue timeouts.
- Fixed Go formatting (`gofmt`) in `internal/app/playeraudio_test.go` so CI `1. Test & Verify` passes cleanly.
- Updated macOS `AppIcon.icns` and Android adaptive/mipmap launcher icons.

## [1.2.0] - 2026-12-22

### Changed
- Rebranded the desktop app as **Raagnix** and applied the warm ember dark theme from the Raagnix design concept.
- Aligned Home hero, navigation rail, and player bar with the Raagnix HTML design (glass eyebrow badge, gradient nav/play controls, top progress bar, circular player art).
- Added a rounded-square SVG app icon (`assets/icon.svg`, `resources/icon.svg`) and updated `resources/icon.png`.
- Added a responsive mobile layout (`< 700px`) with a fixed bottom navigation bar (`m3.BottomBar`), compact `76px` player bar, and mobile hero/card sizing.
- Added an Android `.apk` packaging project (`packaging/android`) and GitHub Actions `android` release job.
- Updated desktop and mobile screenshots, UI walkthrough video (`screenshots/raagnix-demo.mp4`), and Markdown documentation.
- Updated desktop bundle identifiers, launchers, Linux packages, launcher artwork, and user-facing documentation.

## [1.1.1] - 2026-12-16

### Features
- **Background `yt-dlp` Auto-Update & System Override** (#61, #80): Automatically checks for newer `yt-dlp` releases on startup and updates silently in the background; shows **Update yt-dlp** in **Settings → About & Support** when an update is available, adds a **Prefer system yt-dlp** toggle, and increases the tool version lookup timeout so macOS `yt-dlp` never reports `unknown`.
- **Lyrics Sync Offset & Video Title Cleanup**: Strips video tags (`(Official Video)`, `[4K]`, etc.) during lyrics lookup on video tracks and adds real-time `-0.5s` / `+0.5s` lyrics sync offset controls in the lyrics bar.
- **Brave Origin Cookie Import** (#71): Added **Brave Origin** browser discovery and cookie import paths on Linux, macOS, and Windows.
- **Arch Linux AUR Packaging** (#76): Added `packaging/aur/PKGBUILD` for `raagnix`.

### Fixes
- **Audio Buffering & Glitches** (#60, #73, #77): Set `oto.NewContextOptions.BufferSize` to `150ms` in `player.openOto` to prevent audio underruns and micro-stutters during CPU/UI spikes.
- **Keep Machine Awake While Playing** (#69, PR #84): Held a `KeepRunning` power request during active playback and released it on pause or queue completion.
- **Raagnix Connect Pairing, LAN Discovery & Synced Lyrics** (#72, PR #41): Improved mDNS interface selection and virtual/VPN adapter filtering, surfaced pairing reachability errors, and synced lyrics with the active remote peer's `PositionMs` and track changes.
- **Add-on Stream Hedged Piece Racing** (PR #62): Added hedged racing requests, a 30s first-byte allowance, 2 MB pieces, and 4 MB next-track prefetch in `internal/addonstream` to prevent mid-song stalls.
- **Detail Loading Skeleton**: Removed the duplicate hero placeholder block below the real hero header in `detailSkeleton`.
- **Settings UI Polish**: Removed the squarish icon container background in `settingsCard` and gave every Settings section a distinct icon (including the official Last.fm logo for **Last.fm** and robot icon for **AI Control**).
- **CI & Tests**: Updated Settings UI tests for categorized tabs (`go test ./...` passes) and optimized macOS `ffmpeg` setup in CI.

## [1.1.0] - 2026-12-06

### Features
- **Extensions & Lossless Audio Add-ons** (#55, #58): Added **Settings → Extensions** with Android-compatible audio add-on support, local stream downloading (`internal/addonstream`), and 30-second read-ahead buffering (#57) for smooth lossless/high-bitrate playback.
- **Audio Quality, Loudness Preset & Codec Badge** (#56): Added **Auto / Low / Medium / High / Lossless / Opus** quality selection, loudness presets, and an optional **Show codec on player** badge.
- **Android-Parity 10-Band Equalizer** (#54): Switched to 0 dB preamp with a soft limiter (`tanh` knee at -1 dBFS) and `Q = 1.41` to match the Android equalizer without volume drop.
- **Custom Last.fm API Credentials** (#32): Exposed Last.fm scrobbling under **Settings → Account** with encrypted custom API key/secret storage (`secretfile`).
- **GitHub Contributors Card**: Added a **Contributors** section at the top of **Settings → About & Support** displaying GitHub avatars, usernames, and commit counts.
- **Now Playing Search Bar**: Added an aligned search bar to the **Now playing** header with neutral `SurfaceContainerHigh` styling.
- **Audio Output Device Icons**: Distinguished AirPods/headphones/Bluetooth headsets, speakers, and computers in the audio output menu and pill button.

### Fixes
- **Windows Terminal Popup** (#7, #53): Added `CREATE_NO_WINDOW` (`0x08000000`) and routed `adb` commands through `proc.Command` so helper processes (`ffmpeg`, `yt-dlp`, `adb`, `taskkill`) never flash CMD/Windows Terminal windows.
- **macOS & Cross-Platform Icons** (#8, #29): Added `assets/AppIcon.icns` with macOS squircle padding while keeping full-bleed `resources/icon.png` for Windows/Linux.
- **Podcasts Browsing Fallback** (#30): Added Home Podcasts chip, library, and search fallbacks when `FEmusic_podcasts` returns HTTP 404.
- **Lyrics Sync & Mini Player** (#19): Reloaded full-screen lyrics on track change, isolated menu bar mini-player scroll/follow state from the main window, and refined compact mini-player typography/fade.
- **Add-on Stream Duration**: Propagated matched add-on track duration (with YouTube fallback) so timeline scrubbing works on `AAC · High` and add-on streams.
- **Settings Scroll Panic**: Sized `settingsScrolls` dynamically to `len(settingsCategories)` so selecting **About & Support** never panics.
- **UI Polish**: Centered empty page states (`No downloads yet`, etc.) vertically and horizontally; localized local device labels (`This Mac` / `This PC` / `This computer`, #28).
- **Linux Packaging** (#25): Fixed 64-bit RPM architecture mapping (`x86_64` / `aarch64`), RPM dependencies, AppImage permissions, and package verification.

## [1.0.1] - 2026-11-28

### Features
- **Raagnix Connect**: Added 6-digit LAN pairing, account/playlist sync, synced Spotify playlists, playback handoff, and remote control.
- **Redesigned Settings**: Added collapsible category rail, **AI Control (MCP)** section, and Continue Listening podcasts.

### Fixes
- Fixed Windows socket handle types in `internal/lansync`.

## [1.0.0] - 2026-11-25

- First official native Go desktop release for macOS, Windows, and Linux.
