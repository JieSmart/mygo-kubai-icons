---
name: mygo-kubai-icons
description: 在 MyGo（github.com/egoist/mygo）原生 UI 项目里取用 Kubai 图标：三套风格共 5,453 个，悬停有动效，由 MyGo 自己绘制。用户需要界面图标、导航图标、按钮图标、工具栏或菜单图标，或问「这里该放个什么图标」时使用。规则是取用现成图标，不是画新图标。
metadata:
  version: "1.0.0"
  display_name: "Kubai Icons for MyGo"
  display_name_en: "Kubai Icons for MyGo"
  description_zh: "从三套现成图标里取一个放进 MyGo 界面：面性 3,168、双色面性 822、线性 1,463，悬停时按图标含义动起来。只取用，不绘制。"
  description_en: "Puts an existing Kubai icon into a MyGo native UI: 3,168 layered, 822 two-tone, 1,463 line icons, moving on hover. Pick one, do not draw one."
---

# Kubai Icons for MyGo

这个模块把 Kubai Icons 的三套风格搬进了 MyGo，图标在 Go 里画，不用 WebView。**你的工作是从里面挑一个放进去，不是画新的。**

图标集是 MIT 授权；本文件只是这个 Go 模块的取用规则，与上游绘制工具无关。

## 什么时候用

- 界面里要一个图标：侧边栏、工具栏、菜单、按钮、列表行、空状态
- 用户问「这里放个什么图标合适」
- 要换掉某处硬编码的内联 SVG 或 emoji

不适用：要自绘一套新图标（本模块不含绘制规则）；要位图、照片、插画。

## 装

```sh
go get github.com/JieSmart/mygo-kubai-icons@latest
```

要求 Go 1.27.3 和 MyGo v1.0.0-beta.15 以上，与 `go.mod` 一致。图标数据生成自 kubai-icons 0.32.0。

## 先查，再写

写代码前先确认这个图标存在、叫什么。名字是上游 id 的驼峰写法：`folder-plus` → `FolderPlus`，`wifi-off` → `WifiOff`，`scan-qr` → `ScanQR`。

```go
// 按名字跨三套风格查
for _, f := range all.Lookup("folder") { ... }

// 列出某一套的全部，含中文名、分类
for _, e := range all.Browse(all.LineStyle) {
    fmt.Println(e.Name, e.Zh, e.Category)
}
```

`all.Counts()` 给出各套数量；`kubai.Categories` / `all.Categories` 是 26 个分类，面性和线性两套都有分类，双色面性没有。

图标不必三套都有：三套同名的只有 633 个。面性套把基础图标和它的角标、斜杠版合成一组（`folder` / `folder-check` / `wifi-off`）；另两套没有这种分组，`duotone.FolderCheck`、`line.FolderCheck` 是各自单独画的图标，和它们的 `Folder` 没有从属关系。

## 选哪套

| 场景 | 用哪套 | 理由 |
|---|---|---|
| 营销页、引导页、大尺寸展示（24–96 DIP） | `kubai` 面性 | 有投影、有质感，悬停动作明显 |
| 导航、按钮、列表、标签页（16–48 DIP） | `duotone` 双色面性 | 16 网格实心，小尺寸下最清晰 |
| 和文字并排：工具栏、菜单、表单（16–32 DIP） | `line` 线性 | 描边粗细能跟着文字字重调 |

同一处界面只用一套，别混。说不清时问用户一句，或用上表说明区别。

## 放进去

三套的调用形状一样，只是包名和选项不同：

```go
import (
    s "github.com/egoist/mygo/style"
    "github.com/egoist/mygo/ui"
    "github.com/JieSmart/mygo-kubai-icons/kubai"
)

func sidebar() {
    ui.Row().Style(s.Gap(8)).Children(func() {
        kubai.Folder().View(kubai.Options{Size: 24})
        ui.Text("Documents")
    })
}
```

双色面性 `duotone.Folder().View(duotone.Options{Size: 24})`，线性 `line.Folder().View(line.Options{Size: 24})`。

## 硬性规则

1. **别自己画 SVG。** 找不到想要的图标时，先在这三套里换名字、换分类找；确实没有，再告诉用户，不要内联手绘图形的代码。

2. **颜色只走 `Options.Color`。** 三套的默认主色都是 `#5393FF`，所有颜色由它推导；不要改生成出来的 `*_gen.go`。

3. **尺寸只走 `Options.Size`，单位 DIP，默认 24。** 不要在外面套缩放。

4. **父控件驱动悬停用 `Hovered`。** 图标放在按钮里时，指针在按钮上而不是图标上：把一个信号交给按钮的 `OnHover` 设置，再把它传给图标：
   ```go
   hovered := ui.NewSignal(false)
   ui.Button("Save").OnHover(hovered.Set).Children(func() { ui.Text("Save") })
   icon.View(kubai.Options{Hovered: hovered})
   ```
   `Hovered` 接受任何可读的布尔（`*ui.Signal[bool]`、`*ui.Memo[bool]`、函数），为 nil 时跟随图标自身的指针。传 `Still: true` 则不理会指针（`Hovered` 仍然有效）。

5. **默认不导入 `all`。** 没用到的图标会被链接器裁掉；导入 `all` 会把 5,453 个全部保留，实测让最小程序从 6.7 MB 涨到 18.0 MB。只有真正需要按名字遍历（图库、选择器）才导入。

6. **可切换的图标才用 `Active`。** 面性套里只有 `bookmark` 这一组是点击切换的（`Icon.Tap()` 为真）：`bookmark`、`BookmarkPlus`、`BookmarkMinus`、`BookmarkCheck`、`BookmarkX`。`Active` 取一个 `*ui.Signal[bool]`，与 `ui.Toggle` 共用一个信号即可。其他图标忽略 `Active`；另两套没有可切换的图标。

7. **线性套的线宽**：`Stroke` 取任意大于 0 的值，默认 2，线条按你给的值绘制——1、1.25、1.75、2.25、3 都是各自的宽度，不会吸附到固定档位。上游的几何快照只有 1.5、2、2.5 三套，落在两档之间时用最近那套形状，线条仍按所给宽度画，肉眼几乎看不出差别。和正文并排时跟着字重走：细体 1.5，常规 2，中等 2.25，粗体 2.5。

8. **双色面性没有 look 变体（没有 `Variant` 字段），也没有分类。** 它的图标都是独立绘制的，没有"基础图标 + 组合版"的分组，所以 `duotone.FolderCheck` 是单独一个图标，不是 `Folder` 的变体。

9. **菜单、托盘这类只吃 SVG 的地方**用 `Icon.SVG(options, hovered)`，返回 `*ui.SVG`（不含投影）；`View` 是给界面用的。

10. **装饰图标不传 `Label`**（辅助技术会跳过它）；只有图标单独传达含义时才传，比如纯图标按钮。

11. 动效自动跟随 MyGo 的「减少动态效果」设置，不用自己判断。

## 选项速查

面性 `kubai.Options`：`Size`、`Color`、`Variant`（`Color` / `Soft`）、`BadgeColor`、`SemanticBadge`、`Hovered`、`Still`、`Active`、`NoShadow`、`Label`。

双色面性 `duotone.Options`：`Size`、`Color`、`Light`（浅色调）、`Hovered`、`Still`、`Label`。

线性 `line.Options`：`Size`、`Color`、`Variant`（`Outline` / `Duo` / `Fill` / `Tint`）、`Stroke`、`Light`、`Fill`、`Background`、`Hovered`、`Still`、`Label`。

完整说明见 README。

## 验证

改完至少跑：

```sh
go build ./...
go test ./...
```

想实际看效果：`go run github.com/JieSmart/mygo-kubai-icons/examples/gallery@latest`，可切三套风格、配色、尺寸、线宽和变体。

## 维护（改图标本身，不是取用）

图标是生成出来的，不要手改 `*_gen.go`：

```sh
node gen/generate.mjs --upstream ../kubai-icons   # 面性
node gen/duotone.mjs  --upstream ../kubai-icons   # 双色面性
node gen/line.mjs     --upstream ../kubai-icons   # 线性
```

注意：`--only` 只为排查单个图标，会把整份生成文件覆盖成那几个图标，不要用它做增量更新。改完跑 `./check.sh ../kubai-icons`。
