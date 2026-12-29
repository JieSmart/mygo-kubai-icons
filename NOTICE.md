# Notice

## 这个仓库为什么存在

这是 [**yldm-tech/mygo-kubai-icons**](https://github.com/yldm-tech/mygo-kubai-icons) 的一个分支（fork），
由 [JieSmart](https://github.com/JieSmart) 维护。

原仓库把 Kubai Icons 移植到了 MyGo，但只有**面性（layered）一套**，且停在 kubai-icons 0.4.1
（2,901 个图标）。本分支专门另建一份，是为了：

1. **补齐上游的三套风格**——面性、双色面性、线性，共 5,654 个图标；
2. **跟上上游版本**——重新生成到 kubai-icons 0.37.0（从原仓库的 0.4.1 补齐缺失的图标，并去掉上游已删除的）；
3. **把 MyGo 依赖升到 v1.0.0-beta.18**，与 MyGo 当前版本对齐。

因为模块路径变了（`github.com/JieSmart/mygo-kubai-icons`），下游用 `go get` 拿到的代码与本分支一致，
不会回落到原仓库的旧版本。

## 致谢

- **原仓库**：[yldm-tech/mygo-kubai-icons](https://github.com/yldm-tech/mygo-kubai-icons) ——
  本仓库的运行时架构（模板与关键帧轨道、`Painter.AnimationFrame` 逐帧绘制、按需解码的压缩数据块）
  与生成器思路都来自这里，原样保留其代码与历史。
- **上游图标**：[kubai087/kubai-icons](https://github.com/kubai087/kubai-icons) ——
  全部 5,654 个图标，由 Kubai087 设计，MIT 协议。
- **MyGo**：[egoist/mygo](https://github.com/egoist/mygo) —— 图标由它自己绘制，不用 WebView。

## 许可证归属

| 内容 | 许可 | 文件 |
|---|---|---|
| 本仓库的 Go 代码 | MIT | [LICENSE](LICENSE) |
| 图标（`icons/`、`icons-duotone/`、`icons-line/` 生成的数据） | MIT，© Kubai087 及 Kubai Icons 贡献者 | [licenses/kubai-icons.txt](licenses/kubai-icons.txt) |
| 字形轮廓（Go 字体） | BSD，© Bigelow & Holmes | [licenses/go-fonts.txt](licenses/go-fonts.txt) |

`Kubai` 与 `Lumno` 的名字和标志不在上述任何许可之内，归 Kubai087 所有。
本仓库是非官方移植，与 Kubai087 无隶属关系，也未获其背书。
