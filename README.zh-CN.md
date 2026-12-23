<p align="center"><img src=".github/assets/logo.png" width="128" alt="" /></p>

# Kubai Icons for MyGo

[![CI](https://github.com/JieSmart/mygo-kubai-icons/actions/workflows/ci.yml/badge.svg)](https://github.com/JieSmart/mygo-kubai-icons/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/JieSmart/mygo-kubai-icons/kubai.svg)](https://pkg.go.dev/github.com/JieSmart/mygo-kubai-icons/kubai)
[![Release](https://img.shields.io/github/v/release/JieSmart/mygo-kubai-icons)](https://github.com/JieSmart/mygo-kubai-icons/releases)
[![X](https://img.shields.io/badge/X-%40suzukaze__haduki-000000?logo=x&logoColor=white)](https://x.com/suzukaze_haduki)
[![GitHub Sponsors](https://img.shields.io/badge/GitHub%20Sponsors-ea4aaa?logo=githubsponsors&logoColor=white)](https://github.com/sponsors/houko)

[English](README.md) · 简体中文

把 [Kubai Icons](https://icons.kubai.design/) 搬到 [MyGo](https://github.com/egoist/mygo) 原生 UI，**上游三套风格全部收录**，悬停时和网页版一样动起来：文件夹打开，信封拆开，日历翻到第二天。全部由 MyGo 自己绘制，不用 WebView。

| 风格 | 包 | 数量 | 说明 |
|---|---|---|---|
| 面性 | `kubai` | 3,168 | 主色实心、白色标记、带投影，每个基础图标附角标组合版和加斜杠版。31 单位画布。 |
| 双色面性 | `duotone` | 822 | 16 单位网格上的实心图标，浅色主体配主色点缀。 |
| 线性 | `line` | 1,463 | 24 单位网格、SF Symbols 风格的描边图标，四种变体。线宽按所给的值绘制，大于 0 即可，不限档位。 |

合计 5,453 个图标，全部生成自 [kubai087/kubai-icons](https://github.com/kubai087/kubai-icons) 0.32.0。

![MyGo 绘制的图标在播放悬停动画](.github/assets/motion.gif)

这是非官方移植。Kubai Icons 由 Kubai087 设计，图标以 MIT 协议发布，Kubai 这个名字归原作者所有。

### 为什么另建一个

本仓库是 [yldm-tech/mygo-kubai-icons](https://github.com/yldm-tech/mygo-kubai-icons) 的分支，
运行时和生成器都来自原仓库。另建一份有三个原因：原仓库只做了面性一套，且停在 kubai-icons 0.4.1
（2,901 个图标）；这里补齐了双色面性和线性两套（合计 5,453 个），重新生成到 0.32.0，
并把模块对齐到 MyGo v1.0.0-beta.15。模块路径跟着分支走，`go get` 不会拿到旧的那份。
完整说明与致谢见 [NOTICE.md](NOTICE.md)。

## 安装

```sh
go get github.com/JieSmart/mygo-kubai-icons@latest
```

需要 Go 1.27.3 和 MyGo v1.0.0-beta.15 或更高版本。版本号遵循语义化版本，每个[发布版本](https://github.com/JieSmart/mygo-kubai-icons/releases)都列出了改动。

## 用法

每个图标是一个函数，返回共享的 `*Icon`；`View` 把它显示出来，指针悬停时播放动画。三套风格调用方式一致，可以直接互换：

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

函数名是上游 id 的驼峰写法：`folder-plus` 是 `FolderPlus`，`wifi-off` 是 `WifiOff`，`scan-qr` 是 `ScanQR`。

### 面性：`kubai.Options`

| 字段 | 作用 |
|---|---|
| `Size` | 图标画布的边长，单位 DIP，默认 24。阴影会略超出这个范围。 |
| `Color` | 主色，图标的所有颜色都由它推导，默认 `kubai.DefaultColor`（#5393FF）。 |
| `Variant` | `kubai.Color`，或清透风格 `kubai.Soft`。 |
| `BadgeColor`、`SemanticBadge` | 角标圆盘的颜色，或使用各角标自带的语义色：加是绿色，删是红色。 |
| `Hovered` | 由应用驱动悬停动画，好让父元素来播放：`Options{Hovered: hovered}`，`hovered` 是 `*ui.Signal[bool]`、memo 或函数；为 nil 时跟随指针。 |
| `Still` | 不响应指针。 |
| `Active` | 点击切换类图标（`Icon.Tap()`，比如书签）的已选中状态，取 `*ui.Signal[bool]`。 |
| `NoShadow` | 不画投影。 |
| `Label` | 给辅助技术的名称；不设置时视为装饰元素。 |

### 双色面性：`duotone.Options`

| 字段 | 作用 |
|---|---|
| `Size` | 画布边长，单位 DIP，默认 24。 |
| `Color` | 主色，默认 `duotone.DefaultColor`（#5393FF）。 |
| `Light` | 浅色调，上游是主色与白色 40% 混合；不设置时沿用。 |
| `Hovered`、`Still`、`Label` | 同面性。 |

### 线性：`line.Options`

| 字段 | 作用 |
|---|---|
| `Size` | 画布边长，单位 DIP，默认 24。 |
| `Color` | 线条颜色，默认 `line.DefaultColor`（#5393FF）。 |
| `Variant` | `line.Outline`（单色）、`line.Duo`（内部件浅色）、`line.Fill`（闭合图形填充）或 `line.Tint`（浅色块上叠深色线条）。 |
| `Stroke` | 线宽（画布单位），取任意大于 0 的值，默认 2。线条按所给宽度绘制：1、1.25、1.75、2.25、3 都是各自的宽度，不会吸附到固定档位。上游的几何快照只有 1.5、2、2.5 三套，落在两档之间时用最近的那套形状，线条仍按所给宽度画。 |
| `Light`、`Fill`、`Background` | 两种浅色调，以及它们向哪种底色混合（默认白色）。 |
| `Hovered`、`Still`、`Label` | 同面性。 |

三套风格的动画都遵循 MyGo 的「减少动态效果」设置。

菜单图标、托盘图标这类只接受 SVG、不接受元素的地方，用 `Icon.SVG(options, hovered)` 取图标自身颜色、静止状态或悬停结束状态的 `*ui.SVG`。

### 按名称查找

`all` 包列出三套风格的全部图标，适合图库和选择器。`Browse` 把一套风格的图标统一成同一种类型返回（图库就是靠它在风格间切换），`Lookup` 跨风格查找，`Names` 列出某一套的 id，`Counts` 报告各套的数量：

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
	e.Line().View(line.Options{Size: 24}) // 该风格自己的类型
}
```

同一个图标不一定三套都有：面性套有另外两套没有的角标和斜杠组合版，双色和线性套各自收录的范围也不同。导入 `all` 会把所有图标都保留进可执行文件。

### 二进制体积

没用到的图标不会进入可执行文件：程序没有点名的图标，链接器会整个丢掉。一个面性基础图标和它的组合版共用一块压缩数据，中位数 1.2 KB；一个双色图标约 1.3 KB，一个线性图标约 1.8 KB。第一次显示其中任意一个时才解码。

## 图库

```sh
go run github.com/JieSmart/mygo-kubai-icons/examples/gallery@latest
```

图库展示三套风格，在工具栏里切换：可以按分类浏览、按名称搜索（也支持中文名），选主色和尺寸，悬停播放动画。面性套另有清透风格，线性套另有四种形态和线宽。点击图标可以看自动循环演示的大图，以及按当前设置生成的 Go 代码。界面跟随系统或浏览器语言显示中文或英文；系统要求减少动态效果时不会自动播放。

![图库示例](.github/assets/gallery.png)

## 实现原理

上游图标是 JavaScript，而且三套风格的声明方式各不相同：面性图标声明图层、静止与悬停两组目标参数，以及一个重新计算几何形状的 `draw()`；双色图标用纯数据声明图层，另有一张 `moves` 表；线性图标在三种线宽下声明几何，再加一个弹簧引擎的效果。这里没有把其中任何一种翻译成 Go，而是由 `gen/` 沿每段动画在关键帧处调用上游自己的代码，把生成的标记存成带数字槽位的模板：

- `gen/generate.mjs`（面性）调用 `renderInner`，自适应切分标记，误差 0.04 画布单位。
- `gen/duotone.mjs` 调用 `duoMarkup`，把 `duoPose` 写进去，采样误差 0.004。
- `gen/line.mjs` 重放 `line-motion.js`：按部件合并各效果的姿态，用 `scalePath` 弯折被缩放的路径，为 scan 和 leaf 加裁剪，并按每种线宽和每种变体分别采样。

运行时，Go 端在关键帧之间插值、解析颜色、重写被弯折的路径，再交给 MyGo 的 SVG 渲染器绘制。动画进行中只请求重绘（`Painter.AnimationFrame`），所以图标播放时不会每帧重建整个视图。

## 与上游的差异

MyGo 的 SVG 渲染器不画滤镜，也不画文字，因此：

- 面性套的投影取自整个图标的剪影，按上游的偏移和不透明度，和图标一起画进同一张位图，每个姿态一张。效果接近，但不完全相同。
- 图形顶边那道很淡的内高光省略了。
- 少数面性图标（`calendar`、`circle-help`、`languages`、`list-ordered`、`parking`、`quiz`、`spell-check` 及其组合版）里的文字转成了 Go Bold 字体的字形轮廓；两个中文字「文」「字」按相同笔画粗细手绘。
- 键盘焦点不会自动触发动画；需要从获得焦点的控件传入 `Hovered`。

## 目录结构

| 路径 | 内容 |
|---|---|
| `kubai/` | 面性套：运行时和生成的图标。 |
| `duotone/` | 双色面性套。 |
| `line/` | 线性套，`bend.go` 处理被姿态缩放的路径。 |
| `all/` | 三套风格全部图标按名称索引，供图库和选择器使用。 |
| `internal/anim/` | 三套风格共用的关键帧与模板机制。 |
| `examples/gallery/` | 面性套的原生图库示例。 |
| `gen/` | 三个生成器、字形表和锁定的上游版本。 |
| `licenses/` | 图标和 Go 字体的许可证。 |
| `SKILL.md` | 给 AI 助手用的取用规则：选哪套风格、各套的选项、别自己画。不是绘制 skill。 |

## 重新生成

```sh
git clone https://github.com/kubai087/kubai-icons ../kubai-icons
git -C ../kubai-icons checkout kubai-icons@0.32.0   # 或更新的版本
node gen/generate.mjs --upstream ../kubai-icons     # 面性
node gen/duotone.mjs  --upstream ../kubai-icons     # 双色面性
node gen/line.mjs     --upstream ../kubai-icons     # 线性
go test ./...
```

把 `gen/upstream.json` 改成生成时所用的版本；CI 会用 `--check` 校验生成文件与它一致。`go run ./gen/glyphs > gen/glyphs.json` 重建字形表。

## 发布

合并到 `main` 且 CI 通过后自动发布（`.github/workflows/release.yml`，配置在 `.releaserc.json`）：semantic-release 读取上一个标签以来的[约定式提交](https://www.conventionalcommits.org/zh-hans/)，`fix` 和 `perf` 发补丁版本，`feat` 发次版本，破坏性改动发主版本，打上 `vX.Y.Z` 标签并把更新记录发布为 GitHub Release。`docs`、`ci`、`chore` 等其他类型不发布。

## 许可

本模块代码采用 MIT 协议。图标来自 Kubai Icons，由 Kubai087 及 Kubai Icons 贡献者以 MIT 协议发布（[licenses/kubai-icons.txt](licenses/kubai-icons.txt)）。字形轮廓来自 Bigelow & Holmes 设计的 Go 字体（[licenses/go-fonts.txt](licenses/go-fonts.txt)）。

## 友情链接

- [Kubai Icons](https://icons.kubai.design/)：原版图标，支持 React、Vue 和 SVG。
- [MyGo](https://mygo.run/)：用 Go 写桌面应用，可以用原生 UI，也可以用网页前端。
- [Awesome MyGo](https://awesomemygo.dev/)：收录用 MyGo 开发的应用、UI 组件、插件和文档。
