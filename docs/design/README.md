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
