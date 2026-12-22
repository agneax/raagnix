package app

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/agneax/raagnix/internal/m3"
	"github.com/agneax/raagnix/internal/youtube"
	"github.com/egoist/mygo/ui"
)

// homeWelcome gives the first Home feed shelf the emberlit welcome surface
// from the Raagnix concept while keeping playback tied to real feed results.
func (a *app) homeWelcome(c *ui.Context) {
	sc := m3.Of(c).Scheme
	mix := a.homeMix()
	count := len(mix)
	trackLabel := "tracks"
	if count == 1 {
		trackLabel = "track"
	}
	mobile := isMobile(c)
	minH, padV, padH, rad := float32(300), float32(34), float32(38), float32(34)
	titleRole := m3.DisplayMedium
	if mobile {
		minH, padV, padH, rad = 240, 22, 22, 26
		titleRole = m3.DisplaySmall
	}
	ui.Column(c.Key("home-welcome-card")).FillWidth().MinHeight(minH).Padding(padV, padH, padV).Gap(12).Radius(rad).Clip().
		Border(1, sc.OutlineVariant.Alpha(0.28)).
		Gradient(sc.PrimaryContainer.Mix(sc.Surface, 0.12), sc.SurfaceContainerLow, 180).Children(func() {
		orb := ui.Box(c.Key("home-welcome-orb")).Absolute().Fill().PassThrough()
		orb.Draw(func(p *ui.Painter, r ui.Rect) {
			p.AnimationFrameRate(24)
			t := float64(p.Now().UnixNano()) / float64(time.Second)
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: float32(0.88 + 0.03*math.Sin(t*0.22)), Y: float32(0.18 + 0.04*math.Cos(t*0.19))},
				Radius: r.W * 0.42,
				Oklab:  true,
				Stops: []ui.GradientStop{
					{Color: ui.RGB(255, 246, 232).Alpha(0.78), At: 0},
					{Color: sc.Primary.Alpha(0.72), At: 0.24},
					{Color: (m3.Palette{Hue: 48, Chroma: 0.16}).Tone(56).Alpha(0.38), At: 0.58},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
		})
		eybBg, eybBorder, eybText := sc.SurfaceContainerHigh.Alpha(0.65), sc.OutlineVariant.Alpha(0.4), sc.OnSurface
		if sc.Dark {
			eybBg, eybBorder, eybText = ui.RGB(255, 240, 225).Alpha(0.08), ui.RGB(255, 230, 210).Alpha(0.16), ui.RGB(255, 255, 255)
		}
		ui.Row(c).FillWidth().Children(func() {
			ui.Row(c).Padding(6, 14).Gap(8).AlignItems(ui.Center).Radius(m3.Full).
				Background(eybBg).Border(1, eybBorder).Children(func() {
				ui.Icon(c, m3.IconFire).FontSize(14).TextColor(sc.Primary)
				m3.EmphasizedText(c, m3.LabelMedium, "NOW IGNITING").LetterSpacing(1.1).TextColor(eybText)
			})
		})
		m3.EmphasizedText(c, titleRole, greeting(time.Now())+", Agni.").MaxLines(1).TextColor(sc.OnSurface)
		copy := "Your daily mix is warming up from your Home feed."
		if count > 0 {
			copy = "Your daily mix is warmed up — " + strconv.Itoa(count) + " " + trackLabel + " from your Home feed."
		}
		m3.Text(c, m3.BodyLarge, copy).TextColor(sc.OnSurfaceVariant)
		playSpec := m3.ButtonSpec{Label: "Play mix", Icon: m3.IconPlay, Size: m3.Medium56, Disabled: count == 0, Key: "home-play-mix"}
		exploreSpec := m3.ButtonSpec{Label: "Explore", Icon: m3.IconExplore, Kind: m3.Tonal, Size: m3.Medium56, Key: "home-explore"}
		if sc.Dark {
			if count > 0 {
				playSpec.Container = ui.RGB(255, 255, 255)
				playSpec.Content = ui.Hex("#14101f")
			}
			exploreSpec.Container = ui.RGB(255, 255, 255).Alpha(0.13)
			exploreSpec.Content = ui.RGB(255, 255, 255)
			exploreSpec.Outline = ui.RGB(255, 255, 255).Alpha(0.20)
		}
		ui.Row(c).Gap(10).Wrap().Children(func() {
			if m3.Button(c, playSpec).Clicked() {
				options, source := a.queueContext(0)
				a.playFrom(mix[0], mix, 0, options, source)
			}
			if m3.Button(c, exploreSpec).Clicked() {
				a.navigate(routeExplore)
			}
		})
	})
}

func (a *app) homeMix() []youtube.MusicItem {
	tracks := make([]youtube.MusicItem, 0, 24)
	for _, section := range a.page.feed.sections {
		for _, item := range section.Items {
			if item.IsTrack() && !a.excludesItem(item) {
				tracks = append(tracks, item)
				if len(tracks) == 24 {
					return tracks
				}
			}
		}
	}
	return tracks
}

func (a *app) detailWash(sc m3.Scheme) ui.Color {
	wash := sc.PrimaryContainer.Mix(sc.Surface, 0.45)
	if a.page.detail.art != "" {
		if col, has, ready := a.thumbs.Colour(a.page.detail.art); ready && has {
			return col.Mix(sc.Surface, 0.45)
		}
	}
	return wash
}

func (a *app) hero(c *ui.Context) {
	sc := m3.Of(c).Scheme
	d := a.page.detail
	r, id := a.route()
	artRadius := float32(0)
	if r.target == youtube.TargetArtist {
		artRadius = m3.Full
	}
	wash := a.detailWash(sc)
	artSize, gap, titleRole := float32(220), float32(28), m3.DisplaySmall
	if a.narrowHero() {
		artSize, gap, titleRole = 150, 20, m3.HeadlineMedium
	}
	buttons := a.heroButtonSize()
	var art, catcher ui.Element
	var menuAnchor ui.Element
	hasAnchor := false
	artW, artH := artSize, artSize
	if r.target == youtube.TargetPodcast {
		if bm := a.artBitmap(d.art, 448); bm != nil {
			if bw, bh := bm.Size(); bw > bh && bh > 0 {
				artW = min(artSize*float32(bw)/float32(bh), artSize*16/9)
			}
		}
	}
	align := ui.End
	if r.target == youtube.TargetPodcast {
		align = ui.Center
	}
	ui.Row(c).Padding(8, pageGutter, 28).Gap(gap).AlignItems(align).Gradient(wash, sc.Surface, 180).Children(func() {
		art = a.artRect(c, d.art, 448, artW, artH, artRadius, func() {
			catcher = ui.ButtonBase(c.Key("hero-art")).Size(artW, artH).Attach(ui.AnchorTopLeft, ui.AnchorTopLeft).
				Radius(artRadius).Background(ui.Transparent).Label("More options for " + d.title)
			menuAnchor, hasAnchor = a.menu.pointerAnchor(c, "hero")
		})
		if a.cover.match.card != "" && a.cover.kind == r.target && a.cover.id == id {
			fly := m3.SpatialDefault.Motion()
			fly.Match, fly.Fly = a.cover.match, true
			art.Transition(fly)
		}
		m3.Elevation(c, art, 2)
		ui.Column(c).Grow(1).MinWidth(0).Gap(6).Children(func() {
			if label := heroLabel(r.target); label != "" {
				m3.EmphasizedText(c, m3.LabelLarge, strings.ToUpper(label)).LetterSpacing(1.2).TextColor(sc.Primary)
			}
			m3.EmphasizedText(c, titleRole, d.title).MaxLines(2).TextColor(sc.OnSurface)
			if d.subtitle != "" {
				m3.Text(c, m3.BodyLarge, d.subtitle).MaxLines(2).TextColor(sc.OnSurfaceVariant)
			}
			if d.description != "" {
				m3.Text(c, m3.BodyMedium, d.description).MaxLines(3).MaxWidth(720).TextColor(sc.OnSurfaceVariant)
			}
			ui.Box(c).Height(10)
			ui.Row(c).Gap(8).Wrap().Children(func() {
				none := len(a.page.playable) == 0
				if r.target != youtube.TargetPodcast && m3.Button(c, m3.ButtonSpec{Label: "Play", Icon: m3.IconPlay, Size: buttons, Disabled: none, Key: "hero-play"}).Clicked() {
					a.playAll()
				}
				if r.target != youtube.TargetPodcast && m3.Button(c, m3.ButtonSpec{Label: "Shuffle", Icon: m3.IconShuffle, Kind: m3.Tonal, Size: buttons, Disabled: none, Key: "hero-shuffle"}).Clicked() {
					a.shufflePage()
				}
				a.libraryButton(c)
				a.downloadButton(c)
				a.subscribeButton(c)
			})
		})
	})
	if catcher.RightClicked() {
		x, y, _ := catcher.PointerPosition()
		a.menu.show("hero", true, x, y)
	}
	if catcher.Clicked() || catcher.Shortcut(ui.Shift, ui.KeyF10) {
		a.menu.show("hero", false, 0, 0)
	}
	if a.menu.owns("hero") {
		a.heroMenu(c, a.menu.anchor(art, menuAnchor, hasAnchor))
	}
}

func (a *app) narrowHero() bool {
	return a.listWidthLastFrame > 0 && a.listWidthLastFrame < 720
}

func (a *app) heroButtonSize() m3.ButtonSize {
	if a.narrowHero() {
		return m3.Small40
	}
	return m3.Medium56
}

func (a *app) compactHeader(c *ui.Context, shown float32) {
	d := a.page.detail
	if d.title == "" {
		return
	}
	sc := m3.Of(c).Scheme
	r, _ := a.route()
	none := len(a.page.playable) == 0
	playLabel, shuffleLabel := "Play", "Shuffle"
	if r.target == youtube.TargetPlaylist {
		playLabel, shuffleLabel = "Play playlist", "Shuffle playlist"
	}
	part := func(from float32) float32 { return min(max((shown-from)/0.35, 0), 1) }
	artIn, titleIn, actionsIn := part(0), part(0.12), part(0.3)
	ui.Row(c).Gap(10).AlignItems(ui.Center).Shrink(1).MinWidth(0).Children(func() {
		if d.art != "" && r.target != youtube.TargetPodcast && r.target != youtube.TargetPlaylist {
			a.artRect(c, d.art, 96, 34, 34, 0).Opacity(artIn).Translate(0, (1-artIn)*6)
		}
		titleText := m3.EmphasizedText(c, m3.TitleMedium, d.title).SingleLine().Shrink(1).MinWidth(0).TextColor(sc.OnSurface).
			Opacity(titleIn).Translate(0, (1-titleIn)*6)
		if r.target != youtube.TargetPodcast {
			titleText.MaxWidth(140)
		}
		ui.Row(c).Gap(2).Shrink(0).Opacity(actionsIn).Translate(0, (1-actionsIn)*6).Children(func() {
			if r.target != youtube.TargetPodcast && m3.IconButton(c, m3.IconButtonSpec{Icon: m3.IconPlay, Label: playLabel, Kind: m3.FilledIcon, Size: m3.ExtraSmall32, Disabled: none, Key: "compact-play"}).Clicked() {
				a.playAll()
			}
			if r.target != youtube.TargetPodcast {
				if m3.IconButton(c, m3.IconButtonSpec{Icon: m3.IconShuffle, Label: shuffleLabel, Kind: m3.StandardIcon, Size: m3.ExtraSmall32, Disabled: none, Key: "compact-shuffle"}).Clicked() {
					a.shufflePage()
				}
			}
			if state, id, ok := a.pageDownload(); ok {
				if m3.IconButton(c, m3.IconButtonSpec{Icon: state.icon, Label: state.label, Kind: m3.StandardIcon, Size: m3.ExtraSmall32, Disabled: state.disabled, Key: "compact-download"}).Clicked() {
					a.togglePageDownload(id, state)
				}
			}
		})
	})
}

func (a *app) playlistSort(c *ui.Context) {
	ui.Row(c).Gap(2).AlignItems(ui.Center).Children(func() {
		a.playlistSortField(c)
		label, icon := "Sort descending", m3.IconArrowUp
		if a.detailSort.desc {
			label, icon = "Sort ascending", m3.IconArrowDown
		}
		if m3.IconButton(c, m3.IconButtonSpec{Icon: icon, Label: label, Kind: m3.StandardIcon, Size: m3.Small40, Key: "playlist-sort-direction"}).Clicked() {
			a.detailSort.flip()
		}
	})
}

func (a *app) playlistSortField(c *ui.Context) {
	rotation := float32(0)
	if a.detailSortOpen {
		rotation = 180
	}
	anchor := m3.Button(c, m3.ButtonSpec{Label: "Sort: " + a.detailSort.label(), Icon: m3.IconExpandMore, IconRotation: rotation, Kind: m3.TextOnly, Size: m3.Medium56, Padding: 8, Key: "playlist-sort"})
	if anchor.Clicked() {
		a.detailSortOpen = !a.detailSortOpen
	}
	if a.detailSortOpen {
		m3.Menu(c, anchor, &a.detailSortOpen, 220, func() {
			for _, field := range []playlistSortField{playlistSortOriginal, playlistSortTitle, playlistSortArtist, playlistSortDuration} {
				if m3.MenuItem(c, playlistSort{field: field}.label(), nil).Clicked() {
					a.detailSort.choose(field)
					a.detailSortOpen = false
				}
			}
		})
	}
}

func heroLabel(kind youtube.TargetKind) string {
	switch kind {
	case youtube.TargetAlbum:
		return "Album"
	case youtube.TargetPlaylist:
		return "Playlist"
	case youtube.TargetArtist:
		return "Artist"
	case youtube.TargetPodcast:
		return "Podcast"
	case youtube.TargetTrack, youtube.TargetNone:
	}
	return ""
}
