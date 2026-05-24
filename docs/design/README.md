# Design References

ContextForge Console v1.0 高保真视觉 / 信息架构参考稿。

> ⚠️ **此处文件不是生产代码 — 是设计参考稿**。生产实现在 `console-web/`（目标栈：Next.js + React + TypeScript + Tailwind + shadcn/ui + Radix；**当前已装** Next.js 15 + Tailwind 4，shadcn/Radix 等组件库按实施需要再引入）。任何 `console-web/` 实现新页/新组件时应先参考此处对应视觉，确保 UX 一致。

## 文件清单

| 文件 | 来源 / 生成方式 | 用途 |
|---|---|---|
| `claude-design-v1-2026-05-24.html` | Claude Design (claude.ai/design) — prompt 见本仓库 chat history 2026-05-24 session | 8 个核心页 (Dashboard / Workspaces / Index Jobs / Search Lab / Memory Ops / Eval Reports / Observability / Settings) 视觉 + IA 参考稿 |

## 怎么看

**最快方式 — 双击 HTML 在浏览器打开**（推荐 Chrome / Edge）：
```powershell
Invoke-Item docs/design/claude-design-v1-2026-05-24.html
```
打开后点 sidebar 切 8 个页面。所有数据是 in-memory mock；交互（query 提交、状态切换、过滤）都 work。

**截图（不开浏览器）**：
```powershell
$out = "preview.png"
$url = "file:///$((Resolve-Path docs/design/claude-design-v1-2026-05-24.html).Path -replace '\\','/')"
& "$env:ProgramFiles\Google\Chrome\Application\chrome.exe" --headless=new --disable-gpu --window-size=1440,900 --virtual-time-budget=15000 --screenshot="$out" "$url"
```

**dump 渲染后 DOM 看实际 React 组件源码**（HTML 本体是 self-extracting bundle，line 177 是 1.7M base64-gzip manifest，静态 read 看不出）：
```powershell
& "$env:ProgramFiles\Google\Chrome\Application\chrome.exe" --headless=new --disable-gpu --virtual-time-budget=15000 --dump-dom $url > rendered.html
# 然后 grep "function Page" rendered.html 找各页 React 组件
```

## 设计 system 摘要（实现 console-web/ 时参考）

观察到的设计 token（CSS variables，data-theme="dark" 默认）：

| Token | 用途 | dark 模式实测值 |
|---|---|---|
| `--bg-0`/`--bg-1`/`--bg-2` | 三级背景 | OLED 黑系（#0d1117 类） |
| `--fg-1`/`--fg-2`/`--fg-3`/`--fg-4` | 文字 4 级降权 | 白 → 渐灰 |
| `--line-1` | 主分隔线 | 暗中性灰 |
| `--accent` | 主色 | 冷色蓝 / 青 |
| `--ok` / `--warn` / `--err` / `--idle` | 状态 | 绿 / 琥珀 / 红 / 中性灰 |

字体：**Inter**（sans-serif，Google Fonts preconnect）+ `mono` class 等宽（代码 / id / JSON / 日志专用）。

布局规范：
- Sidebar 240px（可折叠 64px icon-only — prototype 未实现折叠）
- Topbar 48px（breadcrumb + 全局搜索 + Open Search Lab CTA）
- 主内容区 grid 布局（如 Search Lab 用 360px sidebar + 1fr 结果区）

## 与 console-web/ 实施 gap

| Prompt 要求的栈 | Prototype 实际 | 重新实施时按 prompt 要求做 |
|---|---|---|
| Next.js 15 App Router | 单 useState 切 page | App Router + 每页 `page.tsx` |
| shadcn/ui + Radix | 自写 `<button class="btn">` 等 | `npx shadcn@latest add button card dialog ...` |
| Tailwind CSS 4 | 自写 CSS + CSS vars | Tailwind theme 配置吸收 design tokens |
| TanStack Query | 全 mock | 真接 `console-api` BFF |
| TanStack Virtual | `.map(...)` 1000 条 | `useVirtualizer` |
| React Hook Form + Zod | 普通 onChange | RHF + Zod schema |
| SSE | `setInterval` 模拟 | `EventSource` 接 `/observability/events` |
| Monaco Editor | `<pre class="mono">` | `@monaco-editor/react` |

实施顺序建议（按 PRD §Critical workflows 优先）：

1. **Layout shell**（Sidebar + Topbar + Theme provider） — 横切复用基础
2. **Search Lab** — PRD §Critical workflows #1，核心 happy path
3. **Index Jobs**（master-detail + 4 阶段进度）— PRD §Critical workflows #2
4. **Observability**（trace drill-down）— PRD §Critical workflows #3
5. **Memory Ops**（治理 + 二次确认）— PRD §Critical workflows #4
6. **Eval Reports**（5-run 对比）— PRD §Critical workflows #5
7. **Workspaces** + **Settings** + **Dashboard** — 收尾

## 后续 design 迭代

- 重新生成 design：在 claude.ai/design 用同 prompt + 调整后再 `Download HTML` 落到此处，文件名递增 `claude-design-v2-YYYY-MM-DD.html`
- 旧版本保留（设计迭代可追溯），README 列表添加新行
- 同 prompt 参见本仓 chat history (`/path/to/transcript`) 或将 prompt 落 `docs/design/prompts/` 子目录

---

## v1 实施完成记录（2026-05-24）

参考稿 `claude-design-v1-2026-05-24.html` 已按上方"实施顺序建议"完整重实施到 `console-web/` 生产栈（Next.js 15 + Tailwind 4 + Radix + 自写 shadcn-style 组件库），通过 PR #67 - #74 + 本 PR 系列推进：

| PR | 内容 | merged |
|---|---|---|
| [#67](https://github.com/tajiaoyezi/ContextForge-Console/pull/67) | Foundation — design tokens (oklch dark+light) + Inter/JetBrains Mono + ThemeProvider + 7 base UI 组件 (button/card/badge/input/label/separator/alert-dialog) | ✓ |
| [#68](https://github.com/tajiaoyezi/ContextForge-Console/pull/68) | Layout shell — Sidebar 240px (BrandMark + 8 nav active + CoreHealthCard + UserRow) + Topbar 48px (Breadcrumb + CmdK trigger + SSE pill + ThemeToggle) | ✓ |
| [#69](https://github.com/tajiaoyezi/ContextForge-Console/pull/69) | Search Lab — 360px config sidebar + 1fr result area + ⌘↩ 提交 + 4 状态区分 (error/empty/success/idle) | ✓ |
| [#70](https://github.com/tajiaoyezi/ContextForge-Console/pull/70) | Index Jobs — master-detail (420px table + 1.4fr detail) | ✓ |
| [#71](https://github.com/tajiaoyezi/ContextForge-Console/pull/71) | Memory Ops — 260px scope sidebar + 主列表 | ✓ |
| [#72](https://github.com/tajiaoyezi/ContextForge-Console/pull/72) | Eval Reports — 320px Trigger sidebar + runs list + Compare CTA | ✓ |
| [#73](https://github.com/tajiaoyezi/ContextForge-Console/pull/73) | Observability — 5-chain dashboard + error/warning stream | ✓ |
| [#74](https://github.com/tajiaoyezi/ContextForge-Console/pull/74) | Dashboard (从零完整布局) + Workspaces (reskin) + Settings (从零完整布局) 收尾 3 页 | ✓ |
| 本 PR | 收尾留痕 + 浏览器 walkthrough 8 页截图实证 | – |

### 浏览器端到端 walkthrough 实证

主 repo 上 `cd console-web && pnpm exec next build && node node_modules/next/dist/bin/next start -p 3777` 后 chrome --headless 截 8 页（127.0.0.1:3777 各路由）：

- 实证 8 张 PNG 落 `_dispatch/2026-05-24/redesign-final-walkthrough/`（不入 git；本机 dev artifact）
- Dashboard 实测匹配设计稿：暗色 + Sidebar 240px brand+8nav+Core·online pulse+local-user + Topbar+breadcrumb+⌘K+SSE pill + 5 KPI cards + Recent jobs/queries + recall trend SVG sparkline + Live events 含 info/warn/error 色编码
- Search Lab / Memory / Eval / Observability / Workspaces / Settings 同样命中设计稿外壳

### 与设计稿 gap（已知 + 留下游）

- **Memory Ops / Memory Detail / Ops History 内嵌子组件** 未 reskin（MemoryScopeFilter / MemoryListItem 仍 task-5.1 旧 light 样式）→ sidebar 内文本溢出（"Agent ID 必填" 截断）
- **Index Jobs children** (JobStatusBadge / JobStageProgress / FailedFilesList) 未 reskin
- **Search Lab children** (RerankRankBadge / SourceChunkPreview / CitationLink / ScoreBadge / VirtualResultList) 未 reskin
- **Workspaces / Memory Detail / OpsHistory / Eval Detail / Compare 等 二级页面** 未 reskin
- **CmdK dialog 完整组件**、**Compare methods toggle 真实现**、**Recent queries 历史 panel**、**Simulate state 4 状态切换**、**SSE pill / CoreHealthCard 真接 BFF SSE/getCoreHealth** — 全留下游 PR

### 实施约束

- 保所有 21 个 vitest test files / 88 cases 全过（每 PR baseline verify）
- 保所有 test 锁定的 data-testid / label / button text / aria-label 契约
- 不动 business logic / hooks / api 层 — 仅 visual reskin
- 8 个 PR 全独立 review + merge + cleanup，无 stacked / 跨 PR 依赖

### 主 repo 视觉验证一键

```powershell
cd console-web
pnpm install --frozen-lockfile
pnpm exec next build
node node_modules/next/dist/bin/next start -p 3777
# 另开终端：浏览器 127.0.0.1:3777 走 8 页
# 或 chrome --headless 截图自动化：见 _dispatch/2026-05-24/ 中实际命令
```

---

## v1 i18n 中文化完成记录（2026-05-24）

参考稿原 HTML 用混合中英文（label 多英）。`console-web/` 实施后追加一轮 i18n，全 UI 显示文本由英文 → 中文，**通过 [PR #76](https://github.com/tajiaoyezi/ContextForge-Console/pull/76) 一次性 merge**。

### 改动范围

48 个文件（42 source + 6 test），覆盖：

- **Layout shell** — Sidebar 8 nav label + BrandMark 副标 + CoreHealthCard + UserRow；Topbar Breadcrumb + CmdK trigger + SSE pill + 通知 + 主题切换
- **8 页核心 + 二级页** — PageHead 标题与副标 / 按钮 / placeholder / form label / 卡片说明 / 空态文案 / 错误诊断分类全 zh-CN
- **Enum value → 中文 label 映射**（保 API 原 enum value 不变，仅显示时映射）：
  - JobStatus: queued/running/succeeded/failed/cancelled → 排队中/运行中/已完成/已失败/已取消
  - JobStage: parse/chunk/embed/index → 解析/分块/嵌入/索引
  - LinkBadge: jobs/search/memory/eval/agent → 任务/搜索/记忆/评测/代理
  - MemoryStatus: active/deprecated/soft_deleted → 活跃/已弃用/已软删除
  - OpType: pin/deprecate/soft_delete → 置顶/弃用/软删除
  - EvalStatus: succeeded/running/failed/cancelled → 已完成/运行中/已失败/已取消
- **Metadata** — `<title>` "ContextForge 控制台" / `<meta description>` "ContextForge 管理控制台"

### Scope 边界

✅ 改：UI 显示文本（chrome 文本 / aria-label / placeholder / metadata）
❌ 不动：路由路径 / 组件名 / 变量 / data-testid / Tailwind class / 代码注释 / mock data ID / API enum value 本身 / 算法名 (lexical-bm25 等) / protocol value (scope=global 等)

### 测试同步

6 个 test 文件 assertion 同步改：sidebar.test (8 aria-label 直接中文) / page.test (Dashboard → 仪表盘) / index-jobs (parse → `/解析|parse/i` OR) / retrieval-trace (Final Context → 最终上下文 + "Core 未提供" → OR) / memory-list (active → `/活跃|active/i`) / memory-ops-history (3 op_type → OR 正则)。

### 实证

- 21 test files / 88 cases 全过（3 次中间 baseline + 1 次最终）
- next build 17 路由全过
- docker rebuild console-web → 8 页 chrome --headless 截图 PNG（`_dispatch/2026-05-24/i18n-walkthrough/` 不入 git）
- Dashboard 截图实测匹配设计稿：暗色 + 仪表盘标题 + 5 KPI（活跃任务/已索引块/记忆条目/平均召回率@10）+ 最近索引任务 + 最近搜索查询 + 核心召回趋势 + 实时事件（信息/警告/错误 sev badge 中文化）
