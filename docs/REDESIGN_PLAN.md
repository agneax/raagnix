# Raagnix interface redesign

This plan uses the local `Raagnix — Sound, ignited.html` file as the visual
source of truth. It records product decisions and implementation checks so the
desktop app can be compared with the same reference after each pass.

## Visual system

- Dark canvas: `#0c0907`; warm text: `#f8f0e8`; muted text: `#a89c92`.
- Ember accent: hue 18, 95% saturation; secondary accent at hue 48.
- Surfaces use warm translucent fills and fine borders. Cards use 22px corners,
  track rows 18px, and settings groups 26px.
- Display text is bold and tightly tracked; body copy remains clear at 15px.
- Ambient radial light, orange gradient controls, subtle hover lift, and soft
  blur establish the Raagnix identity across pages and overlays.

## Component work

1. **Shell and navigation** — 232px desktop rail, Raagnix mark and wordmark,
   Home / Explore / Podcasts / Library / Saved navigation, fixed Settings item,
   pill search bar, and responsive compact navigation.
2. **Home and browse** — 300px ember welcome mix hero with ambient orb, real-feed
   playback actions, horizontal shelves, 176px glass cards, warm hover lighting,
   and compact track rows with clear play/queue/like actions.
3. **Playback** — 92px fixed three-column player, artwork and track identity,
   centered transport and scrubber, volume/queue/fullscreen actions, side queue,
   and compact mini player.
4. **Fullscreen listening** — artwork and live lyrics side by side, synced-line
   highlight, track identity, scrubber, transport and speed controls; stack the
   same components on narrow windows.
5. **Settings and overlays** — glass setting groups, eight accent swatches,
   equalizer controls, searchable categories, queue, command palette, dialogs,
   and toasts using the same warm surface, border and corner rules.
6. **Identity, icon, and packaging** — Raagnix names, rounded-square SVG icon
   (`assets/icon.svg`, `resources/icon.svg`), protocol IDs, commands, package
   files, workflows and Markdown docs; no previous product identifiers in
   active source or packaged output.
7. **Responsive mobile layout** — Below `700px` width, switch the desktop rail
   to a `64px` bottom navigation bar, compact `76px` player bar, and
   mobile-scaled hero and `148px` shelf cards.

## Verification

- Run the focused tests for every changed component, then the complete Go suite.
- Build the Linux amd64 `.deb` from the final source and inspect its metadata and
  installed paths.
- Launch with a clean profile; capture home, player and fullscreen lyrics views;
  save a short screen recording beside the screenshots.
- Search tracked source, docs and package contents for previous branding and
  check formatting before preparing the GitHub update.
