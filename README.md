<p align="center">
  <img src="./assets/banner.png" alt="Raagnix" />
</p>

<p align="center">
  Native desktop music player built in Go with hardware-accelerated rendering and zero Electron overhead.
</p>

<p align="center">
  <a href="https://desktop.raagnix.fun/">Website</a> ·
  <a href="https://github.com/agneax/raagnix/releases/latest">Latest Release</a> ·
  <a href="https://github.com/agneax/raagnix">the Raagnix mobile companion</a> ·
  <a href="https://support.iad1tya.cyou/">Support</a>
</p>

---

## Overview

**Raagnix** brings the ad-free YouTube Music experience from [YouTube Music](https://music.youtube.com/) natively to **macOS**, **Windows**, and **Linux**. Written in Go using `mygo`, it launches quickly, uses minimal memory, and integrates with desktop surfaces like the MacBook notch and menu bar / system tray.

### Screenshots

| Home (Desktop) | Responsive Mobile (`390×844`) |
| :---: | :---: |
| ![Raagnix Home](./screenshots/showcase/01-home.png) | ![Raagnix Mobile](./screenshots/mobile.png) |

| Explore | Now Playing |
| :---: | :---: |
| ![Explore](./screenshots/showcase/03-explore.png) | ![Now Playing](./screenshots/showcase/06-now-playing.png) |

| Full-Screen Synced Lyrics | Up Next Queue |
| :---: | :---: |
| ![Full-Screen Synced Lyrics](./screenshots/showcase/07-lyrics.png) | ![Up Next Queue](./screenshots/showcase/08-queue.png) |

| Settings & Appearance |
| :---: |
| ![Settings](./screenshots/showcase/02-settings.png) |

[Watch the UI walkthrough screen recording](./screenshots/raagnix-demo.mp4)

---

## Features

- **Native Go + Hardware UI**: Compiled native binary with GPU-accelerated rendering and fast cold starts across macOS, Windows, and Linux.
- **MacBook Notch & Menu Bar Players**: Compact dynamic notch island with a wavy progress scrubber and live lyric line, plus a menu bar / tray mini player with Up Next queue controls.
- **Full-Screen 3D Art & Synced Lyrics**: Switch between cursor-reactive 3D tilted album art with specular highlight and big left-aligned synced lyrics with click-to-seek navigation.
- **Podcasts & Saved Music**: Browse podcast shows and episodes, explore music, and keep a local Saved collection from a unified navigation rail and `⌘K` search bar.
- **10-Band Equalizer & Audio Controls**: Real-time 10-band EQ (`31 Hz – 16 kHz`) with presets, loudness normalization, configurable track crossfade, playback speed, and audio output switching.
- **Raagnix Ember Theme & Rounded-Square Icon**: Warm ember-orange dark defaults, eight named accent colors, Material You palettes, album artwork color extraction, Matugen support, and a rounded-square SVG app icon (`assets/icon.svg`).
- **Responsive Mobile & Compact Layout**: Adapts below `700px` width to a fixed bottom navigation bar, compact `76px` mini player bar, and mobile-sized hero and shelf cards.
- **Offline Cache, Downloads & Listening Stats**: Automatic song caching, offline track downloads, and on-device listening history.
- **Release Update Notifications**: Checks `agneax/raagnix` release tags and opens [`desktop.raagnix.fun/update`](https://desktop.raagnix.fun/update) when a newer version is available.

---

## Downloads

Prebuilt installers and packages are published directly on [GitHub Releases](https://github.com/agneax/raagnix/releases/latest) and on [desktop.raagnix.fun](https://desktop.raagnix.fun/):

| Platform | Architecture | Formats |
| --- | --- | --- |
| **macOS** | Apple Silicon (`arm64`) / Intel (`amd64`) | `.zip` (`Raagnix.app`) |
| **Windows** | `x64` (`amd64`) | `-setup-.exe`, `.zip` (Portable) |
| **Linux** | `x86_64` (`amd64`) / `arm64` | `.AppImage`, `.deb`, `.rpm`, `.tar.gz`, `.flatpak` |
| **Android** | Universal (`arm64-v8a` / `armeabi-v7a` / `x86_64`) | `.apk` |

---

## Keyboard Shortcuts

| Action | Shortcut |
| --- | --- |
| Search songs, albums, artists, podcasts | `⌘K` / `⌘F` (or `Ctrl+K` / `Ctrl+F`) |
| Home / Explore / Library | `⌘1` / `⌘2` / `⌘3` |
| Open Settings | `⌘,` |
| Refresh view | `⌘R` |
| Close player panel / Full screen | `Esc` |
| Zoom in / out / reset | `⌘=` / `⌘-` / `⌘0` |

---

## Building from Source

### Prerequisites

- **Go** `1.27+` (see [go.mod](./go.mod))
- `curl`, `tar`, and `unzip` for fetching bundled playback tools (`yt-dlp`, `ffmpeg`, `QuickJS`)

### Steps

1. **Clone the repository**
   ```bash
   git clone https://github.com/agneax/raagnix.git
   cd raagnix
   ```

2. **Fetch platform media tools** *(optional for minimal builds that rely on system `PATH`)*
   ```bash
   ./scripts/fetch-tools.sh linux-amd64
   # Supported: darwin-arm64, darwin-amd64, windows-amd64, linux-amd64, linux-arm64
   ```

3. **Run tests**
   ```bash
   go test ./...
   ```

4. **Build the desktop bundle**
   ```bash
   go tool mygo build -platform linux/amd64
   ```
   Output artifacts are written to `build/` (configured in [mygo.json](./mygo.json)).
   Install the Debian package with `sudo apt install ./build/linux-amd64/raagnix_1.2.0_amd64.deb`.

## Interface preview

![Raagnix home screen](screenshots/home.png)

[Watch the UI walkthrough screen recording](screenshots/raagnix-demo.mp4).

---

## Privacy & Security

- **Privacy**: See [docs/PRIVACY.md](./docs/PRIVACY.md) for details on what stays local on your device and how the optional anonymous install ping works.
- **Security**: See [SECURITY.md](./SECURITY.md) for vulnerability reporting instructions.
- **Contributing**: See [CONTRIBUTING.md](./CONTRIBUTING.md) for development setup and pull request guidelines.

---

## Support

- **Support development**: [support.iad1tya.cyou](https://support.iad1tya.cyou/) · [Buy Me a Coffee](https://buymeacoffee.com/iad1tya) · [GitHub Sponsors](https://github.com/sponsors/iad1tya)

---

## Credits & Upstream

**Raagnix** is forked from and built upon **[Meiro](https://github.com/elianiva/meiro)** by **[Dicha Zelianivan Arkana (`elianiva`)](https://github.com/elianiva)**. Special thanks to `@elianiva` for creating Meiro and the native Go + `mygo` desktop foundation that made this project possible.

- **Upstream Desktop Base**: [github.com/elianiva/meiro](https://github.com/elianiva/meiro)
- **Raagnix Mobile App**: [github.com/agneax/raagnix](https://github.com/agneax/raagnix)

---

## License & Legal

- **License**: This project is licensed under the **GNU General Public License v3.0 (GPL-3.0)** — see [LICENSE](./LICENSE). In accordance with GPL-3.0, upstream copyright and license notices are preserved, and any redistributed or modified versions must also be licensed under GPL-3.0.
- **No Affiliation / Trademark Notice**: Raagnix is an independent open-source project and is **not affiliated with, endorsed by, or sponsored by YouTube, YouTube Music, Google LLC, or Alphabet Inc.** "YouTube" and "YouTube Music" are trademarks of Google LLC; all album artwork, audio streams, and metadata belong to their respective copyright holders.
- **User Responsibility**: By using this software, you agree to comply with YouTube's Terms of Service and all applicable copyright laws in your jurisdiction.
- **Third-Party Tools**: Optional bundled media utilities include `yt-dlp` (Unlicense), `FFmpeg` (LGPL/GPL), and `QuickJS` (MIT).
