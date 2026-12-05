# FHTAGN

潮水退去之前，钟会先响。

一个克苏鲁式终端生存调查游戏。三层程序化迷宫、有限灯光、理智崩坏、无法被杀死的追猎者，以及八种结局。

```
              ╭───────────╮
           ╭──╯           ╰──╮
          ╱       ◉         ╲
         │        ╱ ╲         │
          ╲      ╱   ╲       ╱
           ╰──╮ ╱     ╲ ╭──╯
              ╰╯       ╰╯

                  F H T A G N
```

## 快速开始

需要 Go 1.24 或更高版本。源码与发布：<https://github.com/defaultuser233/abyss-echo>

```sh
# Termux
pkg install golang make
make build
./bin/fhtagn

# Linux / macOS
make build
./bin/fhtagn

# Windows PowerShell
go run .
# 或者构建全平台产物
.\scripts\build.ps1
```

没有 `make` 时，以上平台都可以直接运行 `go run .`。也可以使用 `scripts` 目录中的脚本进行交叉编译。

固定种子可以复现同一张地图和同一局调查：

```sh
go run . -seed 42
```

默认会在系统配置目录写入存档；也可以指定路径或禁用：

```sh
go run . -save ./save.json
go run . -no-save
```

无头自检与界面快照（无需真实终端）：

```sh
go run . -self-test
go run . -snapshot 100x30
go run . -snapshot 46x16
```

## 操作

| 按键 | 作用 |
| --- | --- |
| `WASD` / 方向键 | 移动 |
| `空格` / `.` | 等待一回合 |
| `F` | 撒圣盐，生成 6 回合免伤盐圈 |
| `E` | 阅读一页残页，揭示阶梯方位 |
| `C` | 食用一块方糖，恢复 20 点理智 |
| `T` | 拧亮 / 熄灭提灯：熄灯后视野缩小，但更难被敌人发现 |
| `Enter` | 站在阶梯或祭坛上互动；标题菜单确认 |
| `↑↓` / `PgUp` `PgDn` | 标题菜单选择；卷宗、手册、结局滚动 / 翻页；潮汐之门前选择结局；游戏中不移动 |
| `Y` / `N` | 仅弹层内：等同 `Enter` / `Esc` |
| `?` / `H` | 调查手册 |
| `Q` | 放弃调查（游戏中会二次确认） |
| `R` | 结局画面重新调查 |
| `Esc` | 游戏中打开中断菜单（继续 / 保存并返回标题 / 放弃）、关闭弹层；标题界面直接退出 |
| `Ctrl+C` | 立即退出 |

界面采用深海青、黄铜金、旧印紫与血红的深色调；地图亮度会随灯光距离衰减，低理智时墙面浮现扭曲符号，受伤时地图边框泛红。

## 生存规则

- 初始生命上限为 100（祭坛会降低上限）。每层都藏着一枚刻印，它不会提前显形，走近才看得见；集齐三枚后，第三层的 `>` 会通向潮汐之门。阶梯的方位同样不会提前给出：只有读过残页或亲眼看见 `>` 之后，目标栏才会显示它在哪个方向。
- 灯油上限 100，初始 90。提灯点亮时每回合消耗灯油，一罐煤油恢复最多 30；灯油越少，视野越小。按 `T` 熄灯后视野只剩 2 格，但敌人更难发现你；黑暗会持续侵蚀理智。
- 移动、涉水、开门、撒盐都会发出不同半径的噪音；敌人会循声追踪，也会按视线锁定你。熄灯潜行能降低被发现的概率。
- 每层都有黑曜石祭坛：按 `Enter` 可以用 10 点最大生命换取 40 灯油，适合在灯油见底时续命。
- 敌人无法被杀死。被追上会损失生命与理智；按 `F` 撒盐会生成持续 6 回合的盐圈，期间不会受伤，也能直接穿过怪物。
- 追猎者攻击后会停顿两回合。深潜者与无面者追三步歇一步，趁它停下喘气的回合拉开距离；低语者每两回合才动一次。它们失去你的视线三回合后，也会放弃追踪。
- 地图上的方糖拾取后进入库存，不会自动食用。按 `C` 主动吃一块，恢复 20 点理智；满理智时不会消耗。
- 走投无路时，没有盐也可以强行撞过敌人，但会损失 20 生命和 8 理智。
- 残页拾取后不会自动使用。按 `E` 阅读，才会揭示阶梯方位，并损失 6 点理智。
- 低理智会让墙上出现不该存在的符号，也会让低语越来越频繁。
- 理智或生命归零都会结束调查。潮汐之门前的选择会受当前理智影响，同一个选项可能通向不同结局。

## 结局

| 结局 | 触发条件 |
| --- | --- |
| 黎 明 之 前 | 集齐三枚刻印，理智 > 50 时封门 |
| 裂 痕 之 晓 | 理智 26–50 时封门 |
| 空 壳 之 证 | 理智 ≤ 25 时封门 |
| 门 后 的 回 声 | 理智 > 50 时倾听门后 |
| 深 渊 之 嗣 | 理智 ≤ 50 时倾听门后 |
| 门 前 之 狂 | 理智归零时在潮汐之门附近（4 格内），且已集齐三枚刻印 |
| 低 语 成 句 | 理智归零（其他情况） |
| 退 潮 之 后 | 生命归零 |

理智不仅决定能否活着离开，也决定离开的是谁。结局页会显示本局种子，方便复现同一场调查。

## 存档

- 进入地下城、每次下潜时自动存档；在 `Esc` 菜单中也可以手动保存并返回标题。
- 标题界面会识别已有存档，显示“继续上次调查”。
- 默认路径：Windows `%AppData%\fhtagn-echo\save.json`，macOS `~/Library/Application Support/fhtagn-echo/save.json`，Linux/BSD `~/.config/fhtagn-echo/save.json`。
- 若默认目录不可写，会依次尝试 LocalAppData、用户目录、当前目录和临时目录；也可用 `-save` 手动指定。
- 存档为 gzip 压缩的 JSON，使用目标目录内唯一临时文件 + 原子替换写入；结局达成后自动清除。
- 读档会恢复地图与当前状态；后续随机事件会按 `seed + 回合` 重新定序，固定种子保证的是从开局连续游玩时的完全复现。

## 构建

```sh
make build          # 当前平台 -> bin/fhtagn
make test           # 逻辑与渲染测试
make vet            # go vet
make dist           # 全平台交叉编译 -> dist/
```

也可以直接运行脚本：

```sh
./scripts/build-all.sh          # Linux / macOS / Git Bash
```

Windows PowerShell 使用同一套七平台交叉编译：

```powershell
.\scripts\build.ps1
```

两个脚本默认读取仓库根目录的 `VERSION`，也可以用 `VERSION=1.0.1 ./scripts/build-all.sh` 或 `.\scripts\build.ps1 -Version 1.0.1` 临时覆盖。目标平台清单统一维护在 `scripts/targets.txt`。如果被执行策略拦截，可改用：

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\build.ps1
```

产物：

```
fhtagn_1.0.0_linux_amd64
fhtagn_1.0.0_linux_arm64
fhtagn_1.0.0_linux_arm
fhtagn_1.0.0_darwin_amd64
fhtagn_1.0.0_darwin_arm64
fhtagn_1.0.0_windows_amd64.exe
fhtagn_1.0.0_windows_arm64.exe
SHA256SUMS
```

构建使用 `CGO_ENABLED=0`，不需要目标平台的 C 工具链或系统库。Windows、macOS 和 Linux 的二进制均可在任意一台装有 Go 的机器上交叉编译。

- `linux_arm64` 产物可直接在 Termux 中运行。
- 从网络下载的 macOS 产物如果被 Gatekeeper 拦截，可对本机文件执行 `xattr -d com.apple.quarantine <文件>`。
- Windows 未签名产物可能触发 SmartScreen 提示；使用 Windows Terminal 运行。

## 发布

推送 `v*` 标签会触发 GitHub Actions 的 Release 工作流。发布前确保 `VERSION` 与标签去掉 `v` 后一致（例如 `VERSION` 为 `1.0.0`，标签为 `v1.0.0`）：

```sh
git tag v1.0.0
git push origin v1.0.0
```

工作流会校验版本、构建七平台产物、生成 `SHA256SUMS`，并创建 GitHub Release。

## 终端要求

- 最小尺寸 `46 × 16`，推荐 `100 × 30` 或更大。
- 需要 UTF-8 终端和一款包含中日韩字形的等宽字体。
- Windows 建议使用 Windows Terminal；经典 `cmd.exe` 的字体与颜色支持可能不完整。
- 三档布局：宽屏显示完整侧栏，中屏收窄侧栏，窄屏或矮屏隐藏侧栏并改用顶部紧凑状态栏；调整窗口后界面会立即重排。
- 底部低语记录随窗口高度显示最近 8 / 6 / 5 行；手册自动分页，卷宗与结局支持滚动。

## 项目结构

```
main.go                 入口、参数解析、界面快照与无头自检
internal/game/
  app.go                tcell 事件循环与按键分发
  model.go              回合、生存、敌人、结局状态机
  level.go              地图生成、视野、寻路、门/水/祭坛
  save.go               存档/读档（gzip + 原子写入）
  content.go            剧情、物品、结局文本
  layout.go             宽屏 / 中屏 / 紧凑三档布局
  render.go             渲染核心：配色、画布、文字工具
  render_title.go       标题与调查简报
  render_game.go        游戏界面、地图、侧栏、日志
  render_modal.go       弹层与调查手册
  render_ending.go      结局画面
  game_test.go          地图/机制/渲染快照测试
  save_test.go          存档回环与自动存档测试
  save_robust_test.go   存档边界与保存失败测试
scripts/build-all.sh    七平台交叉编译与校验和（Bash）
scripts/build.ps1       七平台交叉编译与校验和（PowerShell）
scripts/targets.txt     交叉编译目标平台清单
VERSION                 默认版本号
.gitattributes          统一文本文件 LF 行尾
.github/workflows/ci.yml     跨平台测试与构建检查
.github/workflows/release.yml 标签触发的发布工作流
Makefile                常用开发命令
```

## 依赖

- [tcell](https://github.com/gdamore/tcell) — 跨平台终端屏幕与输入
- [uniseg](https://github.com/rivo/uniseg) — Unicode 字素宽度处理

如果访问官方 Go module proxy 超时，可以使用：

```sh
GOPROXY=https://goproxy.cn,direct go mod download
```

## 许可

本项目采用 MIT License，详见 [LICENSE](LICENSE)。
