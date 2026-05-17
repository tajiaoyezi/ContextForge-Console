# NEEDS-DEP — task-1.5 `console-web`

> 状态：**待主 agent 裁决**。task agent 不自决依赖处置（R7 处置权在主 agent）。
> PR #3 已留 `[needs-dep]` 痕迹（见本文件 commit message 体）。

## ① 背景

task-1.5 是 `console-web` Next.js 骨架 task：S2V greenfield，前端模块目录此前不存在，
本 task 天然必须**新建** `console-web/package.json` + `console-web/pnpm-lock.yaml`（否则
Next.js / Vitest / TanStack 等无法安装，AC1/AC2/AC3/AC5 全部无法实现，本 task 直接废掉）。

但 team 档 R7 规定：依赖管理（lockfile 创建/修改）仅由**主 agent 在专门 PR** 中执行，
task agent 不得自行改 `package.json` / lockfile。本 task 的 polyglot greenfield 性质与
R7 默认假设（lockfile 已存在、task agent 只是想"加一个新依赖"）冲突 —— 这是
**首次建立前端依赖基线**，不是增量加依赖。

⚠️ **本 PR 不删除** `console-web/package.json` / `console-web/pnpm-lock.yaml`
（删了会使 task-1.5 全部 AC 不可达）；二者去留与收编方式的处置权交主 agent，见 ③④。

## ② 依赖清单（摘自 console-web/package.json，本 task 引入）

### dependencies（运行时）

| 包 | 版本范围 | 用途（一句话） |
|---|---|---|
| `next` | `^15.3.0` | Next.js app router 框架（前端外壳骨架，AC1/AC5） |
| `react` | `^19.1.0` | React 运行时（页面/布局组件） |
| `react-dom` | `^19.1.0` | React DOM 渲染器 |
| `@tanstack/react-query` | `^5.75.0` | 数据请求层 / 最小读路径调 console-api（AC2/AC4） |

### devDependencies（构建/测试）

| 包 | 版本范围 | 用途（一句话） |
|---|---|---|
| `typescript` | `^5.8.0` | TS 编译 / typecheck（§9 typecheck 槽位） |
| `@types/node` | `^20.0.0` | Node 类型（Runtime target Node ≥20） |
| `@types/react` | `^19.0.0` | React 类型 |
| `@types/react-dom` | `^19.0.0` | React DOM 类型 |
| `tailwindcss` | `^4.1.0` | Tailwind CSS（D2 决策前端栈，AC3） |
| `@tailwindcss/postcss` | `^4.1.0` | Tailwind v4 PostCSS 插件 |
| `postcss` | `^8.5.0` | PostCSS（Tailwind 依赖） |
| `vitest` | `^3.2.0` | 单元测试 runner（§9 unit-test，RED→GREEN→REFACTOR） |
| `@vitejs/plugin-react` | `^4.4.0` | Vitest 下 React JSX 转换 |
| `@testing-library/react` | `^16.3.0` | 组件渲染测试（TEST-1.5.1/1.5.2/1.5.4） |
| `@testing-library/jest-dom` | `^6.6.0` | DOM 断言 matcher |
| `jsdom` | `^26.1.0` | Vitest 浏览器环境模拟 |

### §5.2 Imports 声明但**当前未安装**（声明↔安装漂移，亦交主 agent，见 SPEC-DRIFT-task-1.5.md）

| 包 | §5.2 声明 | 现状 | 说明 |
|---|---|---|---|
| `zustand` | §5.2「状态管理骨架」 | **未在 package.json** | 骨架期无跨组件状态共享需求，待 feature 页（task-3.2/4.x/5.1/6.1）首次需要时引入 |
| `tailwind-merge` | §5.2 列出 | **未在 package.json** | 骨架期无 cn() 类名合并需求，同上延后 |
| `clsx` | §5.2 列出 | **未在 package.json** | 同 tailwind-merge，延后 |

> 注：是否补装 zustand/tailwind-merge/clsx 属业务契约（§5.2）层面，task agent 不自决；
> 与 (B)/(C) 同一批交主 agent / 用户裁决。

## ③ 两个候选处置（由主 agent 选）

- **候选 a — Override**：主 agent 在 `docs/s2v-adapter.md` §Workflow > Overrides 增设
  `lockfile-protect: false`（R7 §可 override 明文支持；适用 polyglot greenfield 首次建依赖基线、
  且主 agent 与 task agent 同人/完全互信场景）。设定后本 PR 的 `package.json`/`pnpm-lock.yaml`
  合法随 task-1.5 一并 merge，无需拆分。
- **候选 b — 收编 PR**：主 agent 走完整 R6 流程，新开 `chore/dep-console-web` 分支，
  在该分支收编 `console-web/package.json` + `console-web/pnpm-lock.yaml`（+ 视裁决决定是否
  补 zustand/tailwind-merge/clsx），自 PR 自 merge 入 master，然后通知本 task agent
  按 §4.1 对 `feat/task-1.5-console-web` 做 rebase，rebase 后本 PR 仅保留源码/spec 改动。

## ④ 裁决归属

**交主 agent 裁决，task agent 不自决**。在主 agent 明确选 a 或 b 之前：
- task agent **不**删除 / 修改 `console-web/package.json` / `console-web/pnpm-lock.yaml`
- task agent **不**自行补装 zustand/tailwind-merge/clsx
- 本 PR 保持开放并带 `[needs-dep]` 标记
