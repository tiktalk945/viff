# 0054 SVG 差异预览

- 状态：已采用（2026-12）

## 背景

图片 diff 目前只覆盖标准库能解码的 PNG、JPEG 与 GIF。SVG 在仓库里是文本，Viff 已经能按 XML 做源码 diff，但看不到图形本身的变化。图标、插画和简单示意图改完之后，并排看渲染结果比只看 path 数据更直接。

标准库不能栅格化 SVG。Viva 的图标编译器只服务构建期图标，且明确不链进应用。因此需要一个可在进程内把 SVG 画成位图的实现。

## 替代项

- **只保留 SVG 源码 diff**。实现为零，但看不出颜色、形状和布局变化。
- **调用本机 `rsvg-convert`、Quick Look 或浏览器**。渲染更完整，但依赖外部程序，且和「一个 Go 进程、不捆绑浏览器」冲突。
- **自写完整 SVG 栅格化器**。维护成本高，路径、渐变和文本都容易做错。
- **用 oksvg/rasterx 在界面层栅格化，并保留源码切换**。不引入浏览器，SVG 仍是文本，源码 diff 不丢。采用。

## 决定

- 按内容识别 SVG：跳过 BOM、XML 声明、注释和 DOCTYPE 后，根元素必须是 `svg`。文件名不参与判断。
- `finishDiff` 在两侧都是图片（含 SVG）时设置 `Image`。PNG 等二进制图片仍不计算文本块；SVG 继续计算行 diff，供源码视图使用。
- 像素尺寸取 `width`/`height`，否则取 `viewBox`，再否则用 CSS 默认 300×150。百分比尺寸视为未给出。
- 栅格化只发生在 `internal/ui`：`decodePicture` 把 SVG 画成与现有图片 diff 相同的预乘 BGRA 位图，边长上限仍是 2048。`app` 不导入 oksvg 或 Viva。
- 工具栏在 SVG diff 上提供「Show SVG Source」/「Show SVG Preview」，只作用于当前页签。
- 不解析、不执行脚本，不拉取外部图片或字体。不支持的元素按 oksvg 的默认忽略策略跳过；整份文档无法解析时预览栏显示解码错误，源码视图仍可用。`<text>` 在未装字体时留空。

## 代价

- 新增直接依赖 `github.com/srwiley/oksvg` 与 `github.com/srwiley/rasterx`，以及它们带来的 `golang.org/x/image`、`golang.org/x/text`。
- oksvg 只实现 SVG 的子集：滤镜、部分 CSS、外部资源和复杂文本可能与浏览器不一致。
- 每个 SVG 页签会多缓存两侧位图，上限与现有图片 diff 相同。

## 复审条件

- 用户需要与浏览器一致的滤镜、CSS 或文本排版时，重新评估栅格化后端。
- Viva 提供运行时 SVG 绘制且能覆盖同一子集时，去掉 oksvg。
- 需要在 Project 单文件查看里预览 SVG 时，再扩展这次只覆盖 diff 的决定。
