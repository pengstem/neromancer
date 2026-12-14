# AGENTS.md — 架构与开发规范

## 1. 产品原则

Neromancer 是面向 Android 和 iOS 的移动端 App。功能规划、交互设计和依赖升级评估只考虑移动端体验。桌面环境用于开发预览、调试和测试。

1. **少阻力记录（Zero-Friction Capture）**：让用户在 1~2 次点击内随手记下语音、图文或短句，先毫秒级存入本地，再由 AI 在后台自动归类整理。
2. **启发式陪伴（Beyond Mediocrity）**：保留用户原始闪念的锋芒与个性，默认提供像朋友聊天一样的口语化摘要与启发式追问，并在用户点击「AI 帮忙」时按需生成可执行方案。
3. **原始记录原样留存（Authentic Raw Evidence）**：`RawEvidence` 是只追加、不可改写的原始记录，永久保留 `RawText`、`AudioPath`、`ImagePath`、`Scene` 与 `CapturedAt`。AI 归并多条同源碎片时只通过重新关联 `RawEvidence.NodeID` 指向新的 `IdeaNode`（见 `store.ReassignEvidenceNode`），绝不覆盖或删除原始内容，保证灵感随时可回溯最初的原话、录音、图片与场景。

## 2. 包分层与职责边界

```text
main.go
  └── internal/ui            (mygo/ui/mobile 原生视图、状态派发、Painter 绘图)
        └── internal/service       (业务编排：捕捉、去重归并、孵化、PNG 分享卡、工作台)
              ├── internal/store       (纯 Go 原子持久化 JSON Vault 与种子数据)
              ├── internal/ai          (DeepSeek Chat 多模态 + /v1/tools/asr 客户端与 Prompt)
              ├── internal/media       (mygo/audio 回放与跨端录音管理)
              │     └── internal/voicerec  (安卓 AudioRecord 16kHz WAV 录音插件)
              └── internal/config      (.env 与沙盒路径配置)
                    └── internal/domain    (纯领域模型：IdeaNode / RawEvidence)
```

工作台链路：

- `internal/workbenchweb`：Vite 构建产物内嵌进 Go 二进制，经 `mygo.SetFrontend` 交给 WebView，承载可编辑图与草图的画布交互。
- `internal/animationvideo`：安卓 H.264 编码插件，`service.ManimService` 经 `mygo.Native("animationvideo")` 调用播放/导出动画视频。
- `internal/homewidget`：安卓「记一句」桌面小组件插件，由 `main.go` 空白导入注册。

1. `internal/domain` 保持零内部依赖，仅定义领域模型与纯方法。
2. 核心业务写操作（捕捉、归并、孵化、导入导出）统一收敛在 `internal/service`；`internal/ui` 专注视图渲染与状态派发，不直接操作本地文件或拼装 `net/http` 请求。
3. `internal/service` 保持对 `internal/ui` 的解耦（PNG 海报渲染通过 `ShareService.SetRasterizer` 回调注入）。
4. 复用公共实现：颜色主题用 `ui.ColorsForTheme`，记忆球绘制用 `ui.DrawMemoryOrb`，场景摘要用 `domain.SceneContext.SummaryLine`。
5. 工作台编排统一走 service：可编辑图、评审发布、动画渲染与素材库分别对应 `service.DiagramService`、`service.PlaneReviewService`、`service.ManimService`、`service.AnimationLibrary`；`internal/ui/workbench_*.go` 只做渲染、状态派发与服务错误的呈现，工作台前端改动在 `internal/workbenchweb` 内构建并把产物内嵌到 `bundled/`。

## 3. `mygo/ui` 与并发规范

1. **临时句柄单帧即用**：`ui.Element` 与 `*ui.Context` 仅在当前 `view(c)` 帧内构建使用，跨帧状态统一存放在 `App` 结构体字段中；改 UI 后运行 `go tool mygo vet` 校验。
2. **耗时任务后台执行**：网络请求与系统弹窗统一放入 `a.RunAsync` 后台执行，完成后通过 `app.Dispatch` 回到主线程刷新状态。
3. **动态列表固定 Key**：循环渲染的元素统一链式调用 `.Key("前缀_" + item.ID)`，保证滚动与点击状态稳定对应。
4. **视图文件职责单一**：新增独立区域拆分为 `internal/ui/` 下的小文件，并配合 `ui.NewTester` 补充无头 UI 测试（`internal/ui` 与 `main_test.go` 已有一批基于它的用例）。

## 4. DeepSeek API 与文案规范

1. **直连真实接口**：运行时直接请求真实 DeepSeek 接口；未配置 `DEEPSEEK_API_KEY` 时返回 `ai.ErrMissingAPIKey`，引导用户在「DeepSeek 设置」中填写。
2. **JSON Mode 带示例**：启用 `json_object` 时，System Prompt 包含 `"json"` 字样与字段示例，解析层保留代码围栏剥离与空值校验（见 `internal/ai/client.go`）。
3. **ASR 音频规格**：`/v1/tools/asr` 使用 16-bit PCM WAV 或 Ogg Opus、大小 `<= 8 MiB`、时长 `<= 120s`。
4. **全链路说人话**：无论是界面按钮、提示文案还是 AI 生成内容，一律用自然直白的口语表达，避免技术黑话与生造概念（Prompt 规范见 `internal/ai/prompts.go`）。

## 5. 验证与提交流程

处理 Issue 时，先从用户操作入口核对当前行为和相关测试。确认具体问题后直接修复，证据不足时再扩大排查范围。

1. **按改动验收**：开发与调试期间优先用 `go test -run <Pattern>` 定向运行受影响的包和用例，涉及并发的改动对相关包启用 `-race`，涉及打包的改动验证对应平台的构建，视觉截图审计在定稿时做一次即可；纯文档改动检查文档差异即可。提交前统一确保以下命令全部通过：

```bash
go vet ./...
go tool mygo vet
go test -race ./...
go build -o bin/neromancer .
```

2. **版本号自维护**：涉及应用代码、UI 交互或打包配置的改动，在提交或构建安装包前自行按 SemVer 评估并更新 `mygo.json` 中的 `"version"`（`mygo` 会按 `major*10000 + minor*100 + patch` 自动同步计算 Android `versionCode`）：日常修 bug、样式微调或性能优化升修订号（`patch`），新增功能或较大视图改版升次版本号（`minor`），重大架构升级升主版本号（`major`）；仅改文档或测试时无需升版。
3. **自动提交**：相关验证通过后，自行执行 `git commit` 提交对应变更。
