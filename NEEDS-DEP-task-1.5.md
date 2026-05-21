# NEEDS-DEP — task-1.5 `console-web`

> 状态：**已主 agent 裁决归档（候选 a — Override）**（PR #3 review 后定档）。
> 主 agent 在 `docs/s2v-adapter.md` §Workflow Overrides 设置 `lockfile-protect: false`，
> 适用本项目 polyglot greenfield 首次建前端依赖基线 + 主/task agent 同人完全互信场景。
> 本 PR 的 `console-web/package.json` + `console-web/pnpm-lock.yaml` 合法随 task-1.5 一并 merge，无需拆分。
> §5.2 声明但未安装的 `zustand` / `tailwind-merge` / `clsx` 维持延后引入，待具体 feature 页（task-3.2/4.x/5.1/6.1）首次需要时按需补装。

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

## ③ 裁决 ✅ 候选 a — Override

主 agent 选择 **候选 a — Override**：在 `docs/s2v-adapter.md` §Workflow Overrides 增设
`lockfile-protect: false`（R7 §可 override 明文支持），本 PR 的
`console-web/package.json` + `console-web/pnpm-lock.yaml` 合法随 task-1.5 一并 merge，无需拆分。

理由：
- 项目 polyglot greenfield 首次建前端依赖基线（不是增量加依赖），R7 默认假设不适用；
- 主 agent 与 task agent 同人（kimi），完全互信场景；
- 拆分独立 chore PR 仅增加 rebase 开销，对依赖审计与代码安全无实质收益。

§5.2 声明但未安装的 `zustand` / `tailwind-merge` / `clsx` 保持延后引入策略，待具体
feature 页（task-3.2 / 4.x / 5.1 / 6.1）首次需要时由对应 task agent 经常规 R7 流程补装
（彼时 lockfile 已存在，回到 R7 默认增量加依赖路径）。

## ④ 已撤销 `[needs-dep]` 标记

裁决归档后，本 PR 不再需要 `[needs-dep]` 标记。
