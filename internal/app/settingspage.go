package app

import (
	"math"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/agneax/raagnix/internal/audio"
	"github.com/agneax/raagnix/internal/keymap"
	"github.com/agneax/raagnix/internal/m3"
	"github.com/agneax/raagnix/internal/player"
	"github.com/agneax/raagnix/internal/settings"
)

var swatches = []struct{ name, hex string }{
	{"Ember", "#f45b22"},
	{"Rose", "#dc4b82"},
	{"Violet", "#8b6ce4"},
	{"Ocean", "#228ed0"},
	{"Mint", "#37a882"},
	{"Lime", "#8cbf3f"},
	{"Gold", "#e7a22e"},
	{"Mono", "#94918b"},
}

type settingsRow struct {
	key     string
	heading string
	search  string
	card    func(a *app, c *ui.Context)
}

type settingsSearchState struct {
	query string
	open  bool
	field ui.Handle
}

var settingsRows = []settingsRow{
	{key: "h-look", heading: "Appearance and sound"},
	{key: "appearance", search: "theme appearance system light dark colour color colours colors violet indigo blue sky teal green lime amber orange red rose orchid hue palette tonal spot vibrant expressive neutral monochrome artwork dynamic matugen source wavy progress wave flat bar codec show codec on player bitrate", card: (*app).appearanceCard},
	{key: "sound", search: "sound audio normalize loudness logarithmic equaliser equalizer bass treble preset volume", card: (*app).soundCard},

	{key: "h-playback", heading: "Playback"},
	{key: "playback", search: "auto skip disliked songs thumbs down", card: (*app).playbackCard},
	{key: "audio-quality", search: "audio quality streaming bitrate kbps low medium high lossless opus auto data saver loudness preset quiet normal loud aggressive", card: (*app).audioQualityCard},
	{key: "crossfade", search: "crossfade fade transition gap between tracks songs seconds", card: (*app).crossfadeCard},
	{key: "ai", search: "ai artificial intelligence generated exclude skip filter songs", card: (*app).aiFilterCard},

	{key: "h-system", heading: "System"},
	{key: "desktop", search: "desktop linux notifications discord rich presence activity status tray icon wordmark o mark low key subtle notch macbook lyrics", card: (*app).desktopCard},
	{key: "keyboard", search: "keyboard shortcuts keys", card: (*app).keyboardCard},

	{key: "h-data", heading: "Storage and privacy"},
	{key: "cache", search: "storage cache playback downloads", card: (*app).playbackCacheCard},
	{key: "privacy", search: "privacy telemetry analytics ping anonymous crash reports data sentry posthog", card: (*app).privacyCard},
	{key: "history", search: "privacy history listening plays", card: (*app).historyCard},

	{key: "h-about", heading: "About and support"},
	{key: "updates", search: "about updates version", card: (*app).updatesCard},
}

func settingsRowsFor(query string) []settingsRow {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return settingsRows
	}
	var filtered []settingsRow
	for start := 0; start < len(settingsRows); {
		heading := settingsRows[start]
		end := start + 1
		for end < len(settingsRows) && settingsRows[end].heading == "" {
			end++
		}
		sectionMatches := strings.Contains(strings.ToLower(heading.heading), query)
		var matchingCards []settingsRow
		for _, row := range settingsRows[start+1 : end] {
			if sectionMatches || strings.Contains(row.search, query) {
				matchingCards = append(matchingCards, row)
			}
		}
		if len(matchingCards) > 0 {
			filtered = append(filtered, heading)
			filtered = append(filtered, matchingCards...)
		}
		start = end
	}
	return filtered
}

func (a *app) settingsSearchBar(c *ui.Context) {
	const buttonWidth, maxWidth = float32(40), float32(520)
	control := ui.Row(c.Key("settings-search")).Width(maxWidth).MinWidth(0).Shrink(1)
	target := float32(0)
	if a.settingsSearch.open {
		target = 1
	}
	grown := m3.Animate(control, "open", target, m3.SpatialFast)
	if !a.settingsSearch.open && grown < 0.02 {
		control.MaxWidth(buttonWidth)
		control.Children(func() {
			button := m3.IconButton(c, m3.IconButtonSpec{
				Icon: m3.IconSearch, Label: "Search settings", Kind: m3.StandardIcon,
				Size: m3.Small40, Key: "settings-search-open", Container: searchTint(c),
			})
			if button.Clicked() {
				a.settingsSearch.open = true
				a.settingsSearch.field.Focus()
			}
		})
		return
	}
	control.MaxWidth(buttonWidth + (maxWidth-buttonWidth)*min(max(grown, 0), 1))
	control.Children(func() {
		result, _, _ := m3.SearchBar(c, m3.SearchSpec{
			Value:       &a.settingsSearch.query,
			Placeholder: "Search settings",
			Key:         "settings-search-bar",
			Focus:       &a.settingsSearch.field,
			MaxWidth:    maxWidth,
			Container:   searchTint(c),
			Dismiss:     true,
		})
		if result.Changed || result.Cleared {
			a.list.ScrollTo(0, ui.Start)
		}
		if result.Dismissed {
			a.closeSettingsSearch()
		}
	})
}

func (a *app) closeSettingsSearch() {
	a.settingsSearch = settingsSearchState{}
}

func (a *app) settingsPage(c *ui.Context) {
	sc := m3.Of(c).Scheme
	query := strings.TrimSpace(a.settingsSearch.query)
	if query == "" {
		a.referenceSettingsPage(c, sc)
		return
	}
	filtered := settingsRowsFor(query)
	if len(filtered) == 0 {
		ui.Column(c).Fill().Center().Gap(10).Children(func() {
			ui.Box(c).Size(56, 56).Radius(m3.Full).Background(sc.SurfaceContainerHigh).Center().Children(func() {
				ui.Icon(c, m3.IconSearch).FontSize(26).TextColor(sc.OnSurfaceVariant)
			})
			m3.EmphasizedText(c, m3.TitleMedium, "No settings found").TextColor(sc.OnSurface)
			m3.Text(c, m3.BodyMedium, "Try another search.").TextColor(sc.OnSurfaceVariant)
		})
		return
	}
	a.list.Key = func(i int) any {
		if i >= len(filtered) {
			return nil
		}
		return filtered[i].key
	}
	ui.List(c, a.list, len(filtered), func(i int) {
		row := filtered[i]
		if row.card == nil {
			top := float32(20)
			if i == 0 {
				top = 8
			}
			ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
				ui.Row(c).FillWidth().MaxWidth(720).Padding(top, pageGutter+4, 8).AlignItems(ui.Center).Children(func() {
					m3.EmphasizedText(c, m3.LabelLarge, strings.ToUpper(row.heading)).
						TextColor(sc.Primary).LetterSpacing(0.8).FontFeatures("case")
				})
			})
			return
		}
		ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
			ui.Column(c).FillWidth().MaxWidth(720).Padding(0, pageGutter, 12).Children(func() {
				row.card(a, c)
			})
		})
	}).Grow(1).Padding(0, 0, a.clearance()-16).TrackScroll(a.page.scroll)
}

func (a *app) referenceSettingsPage(c *ui.Context, sc m3.Scheme) {
	section := func(title string, cards ...func(*app, *ui.Context)) {
		m3.Text(c, m3.LabelLarge, strings.ToUpper(title)).TextColor(sc.Primary).
			LetterSpacing(1.1).Padding(20, 4, 8)
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			for _, card := range cards {
				card(a, c)
			}
		})
	}

	ui.Scroll(c.Key("settings-reference")).Grow(1).FillWidth().MinHeight(0).TrackScroll(a.page.scroll).Children(func() {
		ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(16, pageGutter, a.clearance()).Children(func() {
			ui.Column(c).FillWidth().MaxWidth(860).Gap(4).Children(func() {
				m3.EmphasizedText(c, m3.DisplaySmall, "Settings").TextColor(sc.OnSurface)
				m3.Text(c, m3.BodyLarge, "Make Raagnix sound and feel like yours.").TextColor(sc.OnSurfaceVariant).Padding(0, 4, 12)
				section("Appearance", (*app).appearanceCard)
				section("Sound", (*app).soundCard, (*app).audioQualityCard, (*app).crossfadeCard)
				section("Playback", (*app).playbackCard, (*app).aiFilterCard)
				section("System & privacy", (*app).desktopCard, (*app).keyboardCard, (*app).playbackCacheCard, (*app).privacyCard, (*app).historyCard)
				section("About", (*app).updatesCard)
			})
		})
	})
}

func (a *app) settingsCard(c *ui.Context, title string, icon *ui.SVG, build func()) {
	sc := m3.Of(c).Scheme
	ui.Column(c).Padding(18, 22).Gap(14).Radius(26).
		Background(sc.SurfaceContainerLow.Alpha(0.82)).
		Border(1, sc.OutlineVariant.Alpha(0.28)).
		Children(func() {
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(40, 40).Radius(14).Background(sc.PrimaryContainer.Alpha(0.74)).Center().Children(func() {
					ui.Icon(c, icon).FontSize(20).TextColor(sc.Primary)
				})
				m3.EmphasizedText(c, m3.TitleMedium, title).TextColor(sc.OnSurface)
			})
			build()
		})
}

func settingLabel(c *ui.Context, title, body string) ui.Element {
	sc := m3.Of(c).Scheme
	return ui.Column(c).Gap(3).MinWidth(0).Children(func() {
		m3.EmphasizedText(c, m3.BodyLarge, title).TextColor(sc.OnSurface)
		if body != "" {
			m3.Text(c, m3.BodySmall, body).TextColor(sc.OnSurfaceVariant).LineHeight(1.35)
		}
	})
}

func (a *app) appearanceCard(c *ui.Context) {
	sc := m3.Of(c).Scheme
	th := m3.Of(c)
	a.settingsCard(c, "Appearance", m3.IconPalette, func() {
		ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
			settingLabel(c, "Theme", "Follow the desktop, or stay light or dark.").Grow(1)
			mode := int(th.Mode)
			if m3.ButtonGroup(c, "mode", &mode, []string{"System", "Light", "Dark"}, nil) {
				a.settings.SetMode(m3.Modes()[mode])
				a.saveSettings()
			}
		})

		ui.Row(c).Gap(16).AlignItems(ui.Center).Wrap().Children(func() {
			settingLabel(c, "Colour source", "").Grow(1)
			source := 0
			if a.settings.Matugen {
				source = 2
			} else if a.settings.Dynamic {
				source = 1
			}
			if m3.ButtonGroup(c, "colour-source", &source, []string{"Fixed", "Artwork", "Matugen"}, nil) {
				a.settings.Dynamic, a.settings.Matugen = source == 1, source == 2
				a.saveSettings()
			}
		})
		if a.settings.Matugen && a.colors == nil {
			m3.Text(c, m3.BodyMedium, "Waiting for colors.json from matugen.").TextColor(sc.OnSurfaceVariant)
		}

		if !a.settings.Dynamic && !a.settings.Matugen {
			ui.Column(c).Gap(14).Children(func() {
				settingLabel(c, "Colour", "Every colour in the app grows from this one.")
				ui.Row(c).Gap(8).Wrap().Children(func() {
					for _, swatch := range swatches {
						if a.swatch(c, swatch.name, swatch.hex) {
							a.settings.Seed, a.settings.Dynamic, a.settings.Matugen = swatch.hex, false, false
							a.saveSettings()
						}
					}
				})
				ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
					m3.Text(c, m3.LabelLarge, "Hue").TextColor(sc.OnSurfaceVariant).Width(36).Shrink(0)
					hue, _ := m3.HueOf(th.Seed)
					value := hue
					slider := m3.Slider(c, &value, 0, 360, m3.SliderSpec{Label: "Hue", Thickness: 16, Hue: true, Key: "hue"})
					if slider.Changed() {
						a.settings.Seed, a.settings.Dynamic, a.settings.Matugen = settings.SeedHex(m3.FromHue(value)), false, false
						a.saveSettings()
					}
				})
			})
		}

		if !a.settings.Matugen {
			ui.Column(c).Gap(14).Children(func() {
				settingLabel(c, "Palette", "How boldly the colour is used.")
				ui.Row(c).Gap(12).Wrap().Children(func() {
					for _, style := range m3.Styles() {
						if a.styleTile(c, style) {
							a.settings.Style = int(style)
							a.saveSettings()
						}
					}
				})
			})
		}

		// The bar that shows the position in a track: a wave that travels, or
		// a flat line for those who would rather it kept still.
		ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
			settingLabel(c, "Wavy progress bar", "Draw the position slider as a wave that moves while music plays. Turn it off for a flat bar.").Grow(1)
			on := a.settings.WavyProgress
			if m3.Switch(c, &on, "Use wavy progress bar").Changed() {
				a.settings.WavyProgress = on
				a.saveSettings()
			}
		})
		a.showCodecSetting(c)

		ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
			settingLabel(c, "Zoom", "Make everything larger or smaller.").Grow(1)
			zoom := settings.ClampZoom(a.settings.Zoom)
			ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
				a.hinted(c, func() {
					if m3.IconButton(c, m3.IconButtonSpec{
						Icon: m3.IconRemove, Label: "Zoom out", Kind: m3.StandardIcon, Size: m3.Small40,
						Key: "zoom-out", Disabled: zoom <= settings.MinZoom,
					}).Clicked() {
						a.zoomBy(-1)
					}
				}, keymap.ZoomOut)
				m3.EmphasizedText(c, m3.TitleMedium, strconv.Itoa(zoom)+"%").Width(64).TextAlign(ui.Center).TextColor(sc.OnSurface)
				a.hinted(c, func() {
					if m3.IconButton(c, m3.IconButtonSpec{
						Icon: m3.IconAdd, Label: "Zoom in", Kind: m3.StandardIcon, Size: m3.Small40,
						Key: "zoom-in", Disabled: zoom >= settings.MaxZoom,
					}).Clicked() {
						a.zoomBy(1)
					}
				}, keymap.ZoomIn)
			})
		})
	})
}

func (a *app) playbackCacheCard(c *ui.Context) {
	sc := m3.Of(c).Scheme
	a.settingsCard(c, "Playback cache", m3.IconStorage, func() {
		ui.Column(c).Gap(12).Children(func() {
			settingLabel(c, "Keep recent songs", "Enter any non-negative whole number and press Enter to apply. Set 0 to turn the cache off. Older songs are removed first; each is kept in the format YouTube serves it, in a private Raagnix cache folder.")
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				input := ui.TextInputBase(c.Key("audio-cache-limit"), &a.cacheSongsText).
					Width(128).Height(48).Shrink(0).Padding(12).Radius(m3.Medium).Background(sc.SurfaceContainerHigh).
					TextColor(sc.OnSurface).FontSize(16).Label("Songs to cache").Placeholder("10")
				m3.Text(c, m3.BodyMedium, "songs").Width(48).Shrink(0).TextColor(sc.OnSurfaceVariant)
				if input.Submitted() {
					if limit, err := strconv.Atoi(strings.TrimSpace(a.cacheSongsText)); err == nil && limit >= 0 {
						a.setAudioCacheLimit(limit)
						a.cacheLimitError = ""
					} else {
						a.cacheLimitError = "Enter a whole number of 0 or more."
					}
				}
			})
			if a.cacheLimitError != "" {
				m3.Text(c, m3.BodyMedium, a.cacheLimitError).TextColor(sc.Error)
			}
			settingLabel(c, "Cache folder", "Raagnix creates a private ‘Raagnix Audio Cache’ folder inside this location. Changing folders removes the songs Raagnix cached in the old one.")
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				location := a.cacheDirectoryText
				if location == "" {
					location = "Default app cache folder"
				}
				m3.Text(c, m3.BodyMedium, location).TextColor(sc.OnSurfaceVariant).MinWidth(0).Grow(1).SingleLine()
				if m3.IconButton(c, m3.IconButtonSpec{Icon: m3.IconFolder, Label: "Choose cache folder", Kind: m3.OutlinedIcon, Size: m3.Small40, Key: "audio-cache-folder"}).Clicked() {
					a.chooseAudioCacheDirectory()
				}
			})
			if a.cacheDirError != "" {
				m3.Text(c, m3.BodyMedium, a.cacheDirError).TextColor(sc.Error)
			}
		})
	})
}

func (a *app) soundCard(c *ui.Context) {
	a.settingsCard(c, "Sound", m3.IconVolumeUp, func() {
		ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
			settingLabel(c, "Normalize loudness", "Adjust track gain to keep songs at a more consistent volume. Requires a signed-in YouTube session.").Grow(1)
			on := a.settings.NormalizeLoudness
			if m3.Switch(c, &on, "Normalize loudness").Changed() {
				a.setNormalizeLoudness(on)
			}
		})
		ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
			settingLabel(c, "Logarithmic volume", "Give the volume slider finer steps at low volumes.").Grow(1)
			on := a.settings.LogVolume
			if m3.Switch(c, &on, "Logarithmic volume").Changed() {
				a.settings.LogVolume = on
				a.saveSettings()
				a.applyLoudness()
			}
		})
		ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
			settingLabel(c, "Equaliser", "Shape the sound with Bass, Mid and Treble or ten bands, or pick a preset. Changes apply without restarting the stream.").Grow(1)
			on := a.settings.EQOn
			if m3.Switch(c, &on, "Equaliser on").Changed() {
				a.settings.EQOn = on
				a.applyEQ()
			}
		})
		a.normalizeEQBands()
		a.eqControls(c)
	})
}

// eqControls draws the equaliser the way the Android app lays it out: a
// Simple/Advanced switch, the Bass/Mid/Treble or ten-band sliders, then the
// preset groups.
func (a *app) eqControls(c *ui.Context) {
	sc := m3.Of(c).Scheme
	disabled := !a.settings.EQOn
	mode := min(max(a.settings.EQMode, eqModeSimple), eqModeAdvanced)
	ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
		m3.Text(c, m3.LabelLarge, "Mode").TextColor(sc.OnSurfaceVariant).Grow(1)
		if m3.ButtonGroup(c, "eq-mode", &mode, []string{"Simple", "Advanced"}, nil) {
			a.settings.EQMode = mode
			a.saveSettings()
		}
	})
	if mode == eqModeSimple {
		a.eqSimpleSliders(c, disabled)
	} else {
		a.eqBandSliders(c, disabled)
	}
	for _, group := range eqPresetGroups {
		ui.Column(c).Gap(8).Children(func() {
			m3.Text(c, m3.LabelLarge, group.title).TextColor(sc.OnSurfaceVariant)
			ui.Row(c).Gap(8).Wrap().Children(func() {
				for _, preset := range group.presets {
					selected := slices.Equal(a.settings.EQBands, preset.bands)
					if m3.Button(c, m3.ButtonSpec{
						Label: preset.name, Kind: m3.Tonal, Size: m3.ExtraSmall32,
						Toggle: true, Selected: selected, Disabled: disabled, Key: "eq-preset-" + preset.name,
					}).Clicked() {
						a.setEQBands(preset.bands, true)
					}
				}
			})
		})
	}
}

// setEQBands replaces all ten bands. now applies and saves at once (presets);
// otherwise the player follows live and saving waits for the drag to settle.
func (a *app) setEQBands(bands []float64, now bool) {
	copy(a.settings.EQBands, bands)
	copy(a.eqApplied[:], bands)
	if now {
		a.applyEQ()
		return
	}
	a.player.SetEQ(a.eqBands())
	a.scheduleEQ()
}

func (a *app) eqSimpleSliders(c *ui.Context, disabled bool) {
	sc := m3.Of(c).Scheme
	bass, mid, treble := eqSimpleLevels(a.settings.EQBands)
	levels := []struct {
		label string
		value *float64
	}{{"Bass", &bass}, {"Mid", &mid}, {"Treble", &treble}}
	changed := false
	ui.Column(c).FillWidth().MaxWidth(640).Gap(4).Children(func() {
		for _, level := range levels {
			// A preset or the ten-band view can go past the ±10 dB here; only
			// the drawn handle is clamped, so viewing never rewrites the bands.
			shown := min(max(*level.value, -eqSimpleRangeDB), eqSimpleRangeDB)
			before := shown
			ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
				m3.Text(c, m3.LabelLarge, level.label).TextColor(sc.OnSurfaceVariant).Width(56)
				m3.Slider(c, &shown, -eqSimpleRangeDB, eqSimpleRangeDB, m3.SliderSpec{
					Label: level.label, Key: "eq-simple-" + level.label, Thickness: 6, Disabled: disabled,
				}).Grow(1)
				m3.Text(c, m3.LabelLarge, formatDB(*level.value)).TextColor(sc.OnSurfaceVariant).Width(64)
			})
			if shown != before {
				*level.value = shown
				changed = true
			}
		}
	})
	if changed {
		a.setEQBands(eqSimpleBands(bass, mid, treble), false)
	}
}

func (a *app) eqBandSliders(c *ui.Context, disabled bool) {
	sc := m3.Of(c).Scheme
	ui.Row(c).FillWidth().MaxWidth(640).Gap(4).Justify(ui.SpaceBetween).Children(func() {
		for i := range player.EQBandCount {
			ui.Column(c).Gap(6).Width(m3.MinTarget).AlignItems(ui.Center).Children(func() {
				m3.Slider(c, &a.settings.EQBands[i], -eqBoostRangeDB, eqBoostRangeDB, m3.SliderSpec{
					Label: eqLabels[i] + " dB", Key: "eq-" + strconv.Itoa(i),
					Thickness: 6, Vertical: true, Disabled: disabled,
				}).Height(148).FillWidth()
				if a.eqApplied[i] != a.settings.EQBands[i] {
					a.setEQBands(a.settings.EQBands, false)
				}
				m3.Text(c, m3.LabelLarge, eqLabels[i]).TextColor(sc.OnSurfaceVariant)
			})
		}
	})
	if m3.Button(c, m3.ButtonSpec{
		Label: "Reset", Kind: m3.Outlined, Size: m3.ExtraSmall32, Disabled: disabled, Key: "eq-reset",
	}).Clicked() {
		a.setEQBands(make([]float64, player.EQBandCount), true)
	}
}

func formatDB(db float64) string {
	return strconv.FormatFloat(db, 'f', 1, 64) + " dB"
}

func (a *app) playbackCard(c *ui.Context) {
	a.settingsCard(c, "Playback", m3.IconPlay, func() {
		ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
			settingLabel(c, "Auto-skip disliked songs", "Only songs known to be disliked are skipped.").Grow(1)
			on := a.settings.AutoSkipDisliked
			if m3.Switch(c, &on, "Skip disliked songs").Changed() {
				a.settings.AutoSkipDisliked = on
				a.saveSettings()
			}
		})
	})
}

func (a *app) crossfadeCard(c *ui.Context) {
	sc := m3.Of(c).Scheme
	a.settingsCard(c, "Crossfade", m3.IconSwapHoriz, func() {
		ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
			settingLabel(c, "Fade between tracks", "").Grow(1)
			on := a.settings.Crossfade
			if m3.Switch(c, &on, "Crossfade on").Changed() {
				a.settings.Crossfade = on
				a.applyCrossfade()
				a.saveSettings()
			}
		})
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			m3.Text(c, m3.LabelLarge, "Duration").TextColor(sc.OnSurfaceVariant).Width(64).Shrink(0)
			value := float64(settings.ClampCrossfade(a.settings.CrossfadeSeconds))
			slider := m3.Slider(c, &value, settings.MinCrossfade, settings.MaxCrossfade, m3.SliderSpec{
				Label: "Crossfade duration", Thickness: 16, Key: "crossfade-seconds", Disabled: !a.settings.Crossfade,
			}).Grow(1)
			if slider.Changed() {
				a.settings.CrossfadeSeconds = int(math.Round(value))
				a.applyCrossfade()
				a.saveSettings()
			}
			m3.EmphasizedText(c, m3.TitleMedium, strconv.Itoa(settings.ClampCrossfade(a.settings.CrossfadeSeconds))+" s").
				Width(48).Shrink(0).TextAlign(ui.End).TextColor(sc.OnSurface)
		})
	})
}

func (a *app) aiFilterCard(c *ui.Context) {
	a.settingsCard(c, "AI-generated songs", m3.IconAutoAwesome, func() {
		ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
			settingLabel(c, "Skip AI-generated songs",
				"Skip songs YouTube marks as made with AI. Raagnix checks before each song plays; unlabelled AI music may still play.").Grow(1)
			on := a.settings.ExcludeAIGenerated
			if m3.Switch(c, &on, "Exclude AI-generated songs").Changed() {
				a.setExcludeAIGenerated(on)
			}
		})
	})
}

func (a *app) swatch(c *ui.Context, name, hex string) bool {
	th := m3.Of(c)
	sc := th.Scheme
	seed, _ := settings.ParseSeed(hex)
	fill, on := seed, ui.RGB(255, 255, 255)
	if m3.Contrast(fill, on) < 3 {
		on = ui.RGB(24, 24, 27)
	}
	selected := !a.settings.Dynamic && !a.settings.Matugen && hex == a.settings.Seed
	b := ui.ButtonBase(c.Key("swatch-" + hex))
	rest := float32(24)
	if selected {
		rest = 14
	}
	radius := m3.Animate(b, "r", rest, m3.SpatialFast)
	if b.Pressed() {
		radius = 10
	}
	b.Size(48, 48).Radius(max(radius, 0)).Background(fill).Center().Cursor(ui.CursorPointer).Label(name).Tooltip(name)
	border := sc.OutlineVariant.Alpha(0.2)
	if selected {
		border = sc.Surface
	} else if b.Hovered() {
		border = sc.OnSurface.Alpha(0.25)
	}
	b.Border(2.5, border)
	if selected {
		m3.Elevation(c, b, 1)
	}
	b.Children(func() {
		if selected {
			ui.Icon(c, m3.IconCheck).FontSize(24).TextColor(on)
		}
	})
	return b.Clicked()
}

func (a *app) stylePreview(seed ui.Color, dark bool, style m3.Style) m3.Scheme {
	t := &a.theme
	if t.previews == nil || seed != t.previewSeed || dark != t.previewDark {
		t.previews, t.previewSeed, t.previewDark = make(map[m3.Style]m3.Scheme, len(m3.Styles())), seed, dark
	}
	if preview, ok := t.previews[style]; ok {
		return preview
	}
	preview := m3.NewScheme(m3.NewPalettes(seed, style), dark)
	t.previews[style] = preview
	return preview
}

func (a *app) styleTile(c *ui.Context, style m3.Style) bool {
	th := m3.Of(c)
	sc := th.Scheme
	preview := a.stylePreview(th.Seed, th.Dark, style)
	selected := th.Style == style
	b := ui.ButtonBase(c.Key("style-" + style.String()))
	b.Column().AlignItems(ui.Stretch).Width(132).MinHeight(105).Padding(12).Gap(8).Radius(m3.Large - 2).Cursor(ui.CursorPointer).
		Label(style.String())
	if style == m3.Gradient {
		vibrant := a.stylePreview(th.Seed, th.Dark, m3.Vibrant)
		b.LinearGradient(ui.LinearGradient{From: preview.PrimaryContainer, To: vibrant.PrimaryContainer, Angle: 135, Oklab: true})
	} else {
		b.Background(preview.PrimaryContainer)
	}
	border := sc.OutlineVariant.Alpha(0.18)
	if selected {
		border = sc.Primary
	} else if b.Hovered() {
		border = sc.OnSurface.Alpha(0.25)
	}
	b.Border(2.5, border)
	b.Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			for _, dot := range []ui.Color{preview.Primary, preview.Secondary, preview.Tertiary} {
				ui.Box(c).Size(20, 20).Radius(m3.Full).Background(dot)
			}
			ui.Spacer(c)
			if selected {
				ui.Icon(c, m3.IconCheck).FontSize(18).TextColor(preview.OnPrimaryContainer)
			}
		})
		ui.Column(c).Gap(2).Children(func() {
			m3.EmphasizedText(c, m3.TitleSmall, style.String()).TextColor(preview.OnPrimaryContainer)
			m3.Text(c, m3.BodySmall, style.Blurb()).TextColor(preview.OnPrimaryContainer.Alpha(0.8)).MaxLines(2)
		})
	})
	return b.Clicked()
}

func (a *app) chooseAudioCacheDirectory() {
	defaultRoot, _ := mygo.App.Path(mygo.PathCache)
	current := a.cacheDirectoryText
	if current == "" {
		current = defaultRoot
	}
	limit, parent := a.settings.CacheSongs, a.desktop.window()
	type chosen struct {
		root  string
		cache *audio.Cache
		err   string
	}
	spawn(a, func() chosen {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: parent, Title: "Choose audio cache folder", DefaultPath: current,
			Directory: true, CreateDirectories: true,
		})
		if err != nil {
			return chosen{err: "Could not open the folder picker: " + err.Error()}
		}
		if len(paths) == 0 {
			return chosen{}
		}
		root, err := filepath.Abs(paths[0])
		if err != nil {
			return chosen{err: "Could not use that folder: " + err.Error()}
		}
		if filepath.Clean(root) == filepath.Clean(current) {
			return chosen{root: root}
		}
		cache, root, err := audio.Open(root, limit)
		if err != nil {
			return chosen{err: "Could not use that folder: " + err.Error()}
		}
		return chosen{root: root, cache: cache}
	}, func(c chosen) {
		if c.err != "" {
			a.cacheDirError = c.err
			return
		}
		if c.root == "" {
			return
		}
		if c.cache != nil {
			c.cache.SetLimit(a.settings.CacheSongs)
			if previous := a.replaceAudioCache(c.cache); previous != nil {
				a.run(func() {
					previous.Close()
					if previous.Dir() != c.cache.Dir() {
						previous.Purge()
					}
				})
			}
		}
		a.settings.CacheDirectory = c.root
		if filepath.Clean(c.root) == filepath.Clean(defaultRoot) {
			a.settings.CacheDirectory = ""
		}
		a.cacheDirectoryText, a.cacheDirError = c.root, ""
		a.saveSettings()
	})
}

func (a *app) desktopCard(c *ui.Context) {
	a.settingsCard(c, "Desktop", m3.IconComputer, func() {
		ui.Column(c).Gap(4).Children(func() {
			if runtime.GOOS == "darwin" {
				a.notchSetting(c)
				ui.Row(c.Key("keep-running")).Gap(16).AlignItems(ui.Center).Padding(8, 0).Children(func() {
					settingLabel(c, "Keep running when closed", "Hide the window and keep Raagnix running. Reopen it from the Dock, notch or menu bar.").Grow(1)
					choice := a.closeToBackgroundChoice()
					on := choice != nil && *choice
					if m3.Switch(c, &on, "Keep running in background").Changed() {
						a.answerClose(on, true)
					}
				})
			} else {
				a.desktopSwitch(c, "Track notifications", "Announce each new track. Clicking one brings Raagnix back.",
					a.settings.NotifyTrack, func(on bool) {
						a.settings.NotifyTrack = on
						if !on {
							a.notificationArtwork.stop()
						}
					})
				a.desktopSwitch(c, "Menu bar icon", "Keep Raagnix in the menu bar with play, next and quit.",
					a.settings.ShowTray, func(on bool) {
						a.settings.ShowTray = on
						a.syncDesktop()
					})
				if trayMarkSupported(runtime.GOOS) {
					ui.Row(c).Gap(16).AlignItems(ui.Center).Padding(8, 0).Children(func() {
						settingLabel(c, "Tray icon", "Choose which icon appears in the system tray; the O mark is more subtle.").Grow(1)
						mark := 0
						if a.settings.TrayMark == settings.TrayMarkOMark {
							mark = 1
						}
						if m3.ButtonGroup(c, "tray-mark", &mark, []string{"Wordmark", "O mark"}, nil) {
							if mark == 1 {
								a.settings.TrayMark = settings.TrayMarkOMark
							} else {
								a.settings.TrayMark = settings.TrayMarkWordmark
							}
							a.syncDesktop()
							a.saveSettings()
						}
					})
				}
				a.desktopSwitch(c, "Close to tray", "Closing the window keeps Raagnix running in the tray instead of quitting.",
					a.settings.CloseToTray != nil && *a.settings.CloseToTray, func(on bool) {
						a.answerClose(on, true)
					})
			}
			a.desktopSwitch(c, "Global shortcut", "Play or pause from anywhere with "+toggleShortcut+".",
				a.settings.GlobalShortcut, func(on bool) {
					a.settings.GlobalShortcut = on
					a.syncShortcut()
				})
			a.desktopSwitch(c, "Discord Rich Presence", "Share the track, artist, cover and elapsed time while music plays. The status clears when playback pauses or stops.",
				a.settings.DiscordPresence, func(on bool) {
					a.settings.DiscordPresence = on
					a.syncSystemMedia()
				})
			a.desktopSwitch(c, "Open at login", "Start Raagnix when you log in.",
				a.settings.OpenAtLogin, func(on bool) {
					a.settings.OpenAtLogin = on
					a.desktop.setOpenAtLogin(on)
				})
		})
	})
}

func (a *app) desktopSwitch(c *ui.Context, title, body string, on bool, apply func(bool)) {
	ui.Row(c).Gap(16).AlignItems(ui.Center).Padding(6, 0).Children(func() {
		settingLabel(c, title, body).Grow(1)
		if m3.Switch(c, &on, title).Changed() {
			apply(on)
			a.saveSettings()
		}
	})
}
