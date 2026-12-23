<p align="center"><img src=".github/assets/logo.png" width="128" alt="" /></p>

# Kubai Icons for MyGo

[![CI](https://github.com/JieSmart/mygo-kubai-icons/actions/workflows/ci.yml/badge.svg)](https://github.com/JieSmart/mygo-kubai-icons/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/JieSmart/mygo-kubai-icons/kubai.svg)](https://pkg.go.dev/github.com/JieSmart/mygo-kubai-icons/kubai)
[![Release](https://img.shields.io/github/v/release/JieSmart/mygo-kubai-icons)](https://github.com/JieSmart/mygo-kubai-icons/releases)
[![X](https://img.shields.io/badge/X-%40suzukaze__haduki-000000?logo=x&logoColor=white)](https://x.com/suzukaze_haduki)
[![GitHub Sponsors](https://img.shields.io/badge/GitHub%20Sponsors-ea4aaa?logo=githubsponsors&logoColor=white)](https://github.com/sponsors/houko)

English · [简体中文](README.zh-CN.md)

[Kubai Icons](https://icons.kubai.design/) for [MyGo](https://github.com/egoist/mygo) native UI, in all three styles the set is drawn in, moving on hover as they do on the web: a folder opens, an envelope unseals, a calendar turns to the next day. MyGo draws them itself, with no web view.

| Style | Package | Count | What it is |
|---|---|---|---|
| Layered | `kubai` | 3,168 | The colour set: the accent at full strength, white marks, a drop shadow, and each base icon's badged and slashed composites. A 31-unit canvas. |
| Two-tone | `duotone` | 822 | Solid icons on a 16-unit grid: a light body with accents in the primary colour. |
| Line | `line` | 1,463 | Strokes on a 24-unit grid after SF Symbols, in four variants. The line width is drawn as asked, any value above 0. |

Together that is 5,453 icons, all generated from [kubai087/kubai-icons](https://github.com/kubai087/kubai-icons) 0.32.0.

![Icons playing their hover motion, drawn by MyGo](.github/assets/motion.gif)

This is an unofficial port. Kubai Icons is designed by Kubai087; the icons are MIT licensed, and the Kubai name is theirs.

### Why this fork exists

This repository is a fork of [yldm-tech/mygo-kubai-icons](https://github.com/yldm-tech/mygo-kubai-icons),
which is where the runtime and the generators came from. The fork exists for three reasons: the
original covered only the layered style and stopped at kubai-icons 0.4.1 (2,901 icons), this one
adds the two-tone and line styles (5,453 icons in all), regenerates them from 0.32.0, and moves the
module to MyGo v1.0.0-beta.15. The module path follows the fork, so `go get` never resolves to the older
copy. See [NOTICE.md](NOTICE.md) for the full account and the credits.

## Install

```sh
go get github.com/JieSmart/mygo-kubai-icons@latest
```

Requires Go 1.27.3 and MyGo v1.0.0-beta.15 or later. Versions follow semantic versioning, and each [release](https://github.com/JieSmart/mygo-kubai-icons/releases) lists what changed.

## Use

Each icon is a function returning a shared `*Icon`; `View` shows it and plays its motion while the pointer is over it. The three styles take the same shape of call, so a program can swap one for another:

```go
import (
	"github.com/egoist/mygo/ui"
	s "github.com/egoist/mygo/style"
	"github.com/JieSmart/mygo-kubai-icons/duotone"
	"github.com/JieSmart/mygo-kubai-icons/kubai"
	"github.com/JieSmart/mygo-kubai-icons/line"
)

func sidebar() {
	ui.Row().Style(s.Gap(8)).Children(func() {
		kubai.Folder().View(kubai.Options{Size: 24})
		duotone.Folder().View(duotone.Options{Size: 24})
		line.Folder().View(line.Options{Size: 24})
		ui.Text("Documents")
	})
}
```

Names follow upstream's ids in MixedCaps: `folder-plus` is `FolderPlus`, `wifi-off` is `WifiOff`, `scan-qr` is `ScanQR`.

### Layered: `kubai.Options`

| Field | Effect |
|---|---|
| `Size` | Side of the icon's canvas in DIPs, 24 by default. The shadow reaches a little past it. |
| `Color` | The accent every colour of the icon derives from, `kubai.DefaultColor` (#5393FF) by default. |
| `Variant` | `kubai.Color`, or `kubai.Soft` for the clear look. |
| `BadgeColor`, `SemanticBadge` | Ink of a corner badge's disc, or each badge's own colour: green for add, red for remove. |
| `Hovered` | Plays the motion from the app, so a parent can drive it: `Options{Hovered: hovered}`, where `hovered` is a `*ui.Signal[bool]`, a memo or a function. Nil follows the pointer. |
| `Still` | Ignores the pointer. |
| `Active` | The toggled state of an icon a click toggles (`Icon.Tap()`), such as a saved bookmark, as a `*ui.Signal[bool]`. |
| `NoShadow` | Leaves out the drop shadow. |
| `Label` | Names the icon for assistive technology; without one it is a decoration. |

### Two-tone: `duotone.Options`

| Field | Effect |
|---|---|
| `Size` | Side of the canvas in DIPs, 24 by default. |
| `Color` | The primary colour, `duotone.DefaultColor` (#5393FF) by default. |
| `Light` | The light tone, the primary at 40% over white upstream; unset keeps that. |
| `Hovered`, `Still`, `Label` | As in the layered set. |

### Line: `line.Options`

| Field | Effect |
|---|---|
| `Size` | Side of the canvas in DIPs, 24 by default. |
| `Color` | The lines' colour, `line.DefaultColor` (#5393FF) by default. |
| `Variant` | `line.Outline` (one colour), `line.Duo` (inner parts in a light tone), `line.Fill` (closed shapes filled) or `line.Tint` (dark lines over light areas). |
| `Stroke` | Line width in canvas units, any value above 0, 2 by default. The line is drawn at the width asked for: 1, 1.25, 1.75, 2.25 and 3 are each their own width, not snapped to steps. Upstream keeps the shapes at 1.5, 2 and 2.5, so a width between them uses the nearest of those shapes with the stroke at the width given. |
| `Light`, `Fill`, `Background` | The two tones and what they are mixed toward (white by default). |
| `Hovered`, `Still`, `Label` | As in the layered set. |

Motion follows MyGo's reduced-motion preference in every style.

For places that take an SVG rather than an element, such as a menu or tray icon, `Icon.SVG(options, hovered)` returns a `*ui.SVG` in the icon's own colours, at rest or at the end of its hover.

### Finding icons by name

Package `all` lists every icon of all three styles, for galleries and pickers. `Browse` returns one style's icons as one type whatever the style, which is how the gallery switches between them; `Lookup` searches across all three; `Names` lists one style's ids; `Counts` reports each style's size:

```go
for _, f := range all.Lookup("folder") {
	switch f.Style {
	case all.Layered:
		f.Layered.View(kubai.Options{Size: 24})
	case all.TwoTone:
		f.TwoToneIcon.View(duotone.Options{Size: 24})
	case all.LineStyle:
		f.LineIcon.View(line.Options{Size: 24})
	}
}
```

```go
for _, e := range all.Browse(all.LineStyle) {
	e.Line().View(line.Options{Size: 24}) // the style's own type
}
```

An icon need not exist in all three styles: the layered set has the badged and slashed composites the other two do not, and the two-tone and line sets each draw their own selection. Importing `all` keeps every icon in the executable.

### Binary size

Unused icons are left out of the executable: the linker drops every icon no function of the program names. A layered base icon and its composites share one compressed blob, 1.2 KB at the median; a two-tone icon is about 1.3 KB, a line icon about 1.8 KB. Each is decoded the first time one of its icons is shown.

## Gallery

```sh
go run github.com/JieSmart/mygo-kubai-icons/examples/gallery@latest
```

The gallery shows all three styles, switched from the toolbar: browse by category, search by name (Chinese names too), pick an accent and a size, and hover an icon to play it. The layered set adds its soft look; the line set adds its four variants and its stroke width. Click one for a large preview that plays its motion on its own and its Go code with those settings. It speaks Chinese or English after the system or browser, and holds still where the system asks for less motion.

![The gallery example](.github/assets/gallery.png)

## How it works

Upstream icons are JavaScript, and how they are declared differs by style: a layered icon declares its layers, a rest and a hover target, and a `draw()` that recomputes its geometry; a two-tone icon declares layers as plain data with a `moves` table; a line icon declares its geometry at three strokes and one effect of a spring engine. Rather than translate any of those to Go, `gen/` renders each icon with upstream's own code at keyframes along its motion and stores the markup as a template with numeric slots:

- `gen/generate.mjs` (layered) runs `renderInner` and splits the markup adaptively, within 0.04 canvas units.
- `gen/duotone.mjs` runs `duoMarkup` and plays `duoPose` into it, sampling within 0.004.
- `gen/line.mjs` replays `line-motion.js` — merging its effects' poses per part, bending scaled paths with `scalePath`, clipping for scan and leaf — and samples every width and variant.

At run time the Go side interpolates between keyframes, resolves the colours, rewrites any path a pose bends, and hands the markup to MyGo's SVG renderer. It asks only to be painted again while a motion moves (`Painter.AnimationFrame`), so an icon playing does not build the view again for each frame.

## Differences from upstream

MyGo's SVG renderer draws no filters and no text, so:

- The layered set's drop shadow is cast from the whole icon's silhouette, at upstream's offset and opacity, drawn with the icon into one bitmap per pose. It is close, not identical.
- The faint inner highlight along the top edge of bodies is left out.
- The text in a few layered icons (`calendar`, `circle-help`, `languages`, `list-ordered`, `parking`, `quiz`, `spell-check` and their composites) is drawn as glyph outlines from Go Bold; the two CJK glyphs, 文 and 字, are drawn by hand in strokes of the same weight.
- Keyboard focus does not play the motion by itself; pass `Hovered` from the focused control.

## Layout

| Path | What it holds |
|---|---|
| `kubai/` | The layered style: the runtime and the generated icons. |
| `duotone/` | The two-tone style. |
| `line/` | The line style, with `bend.go` for the paths a pose scales. |
| `all/` | Every icon of every style by name, for galleries and pickers. |
| `internal/anim/` | The keyframe and template machinery the three styles share. |
| `examples/gallery/` | The native gallery for the layered set. |
| `gen/` | The three generators, the glyph table and the pinned upstream release. |
| `licenses/` | Licences of the icons and the Go fonts. |
| `SKILL.md` | The rules for putting an icon into a MyGo view, for an AI assistant: which style to pick, the option each style takes, and what not to do. Not a drawing skill. |

## Regenerate

```sh
git clone https://github.com/kubai087/kubai-icons ../kubai-icons
git -C ../kubai-icons checkout kubai-icons@0.32.0   # or a newer release
node gen/generate.mjs --upstream ../kubai-icons     # layered
node gen/duotone.mjs  --upstream ../kubai-icons     # two-tone
node gen/line.mjs     --upstream ../kubai-icons     # line
go test ./...
```

Update `gen/upstream.json` to the release generated from; CI checks the generated files against it with `--check`. `go run ./gen/glyphs > gen/glyphs.json` rebuilds the glyph table.

## License

MIT for this module's code. The icons are from Kubai Icons, MIT licensed by Kubai087 and the Kubai Icons contributors ([licenses/kubai-icons.txt](licenses/kubai-icons.txt)). The glyph outlines come from the Go fonts by Bigelow & Holmes ([licenses/go-fonts.txt](licenses/go-fonts.txt)).

## Related

- [Kubai Icons](https://icons.kubai.design/): the original icons, for React, Vue and SVG.
- [MyGo](https://mygo.run/): desktop apps in Go, with native UI or a web frontend.
- [Awesome MyGo](https://awesomemygo.dev/): apps, UI components, plugins and docs for MyGo.
