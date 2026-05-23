# AGENTS.md — 协作约定（Tier: solo-autonomous）

> 本项目 Collaboration Tier = `solo-autonomous`（2026-05-23 由 `team` 切换 — PR #50）。**单一主 Agent 自治模式**：主 Agent 全权实施 + spawn subagent（reviewer / Explore / 调研）+ autonomous 跨 turn 自动模式（如 Claude Code `/goal`、其他平台等价机制）。**不存在**外部 worker session（claude-work-1 / codex / agy / droid / opencode 等已废，2026-05-23 前历史档案保留）。
> git 协作严格度：worktree 隔离 + feature branch + PR + R6 PR-only **全部保留**（与 worker 模型无关，是代码安全机制）。
> 项目可在 `<adapter-path>` §Workflow Overrides 微调单一字段以适配。
>
> **任何 Agent 进入本仓库时第一件事：读完本文件 + `<adapter-path>`**。
>
> 命名约定：**分支** `feat/<phase>-<name>` / `feat/task-<X.Y>-<name>` / `chore/<scope>`。**worktree 目录**：`<repo>-wt-<scope-name>/`（主 Agent 手动建；scope 可 = task X.Y / chore 主题 / phase 名等）。

---

## 章节速查

> 本文件渲染为项目 `AGENTS.md`（数百行长文件）；任何 agent 入仓先按此索引定位。仅列章名不列行号（编辑会漂移 —— 行号锚点仅 `full-standard.md` §0 因 grep 查阅需要而保留）。

- **必守清单** — 所有 tier 必守的 S2V 核心
- **S2V 命令派发** — `/s2v-*` → 执行对应子流程
- **§0** Adapter 命令读取规则（所有 verification 走 helper）
- **§1** Worktree 拓扑
- **§2** 铁律 R1（含 R1.1 主 repo HEAD lock）/ R2–R7（违反致代码丢失 / 污染主线 / 协调中心错位）
- **§2.5** Commit 节律
- **§3** Phase / Task 工作流
- **§4** PR 合入流程（PR-only + phase smoke gate） ／ **§4.1** Rebase 同步通知协议
- **§5** 异常处理
- **§7** 拓扑健康检查
- **§8** 卡住与豁免协议 ／ **§8.5** SPEC-DRIFT 升交协议
- **§9** 主 Agent + subagent 协作 + 多维评审诊断规范（角色 / autonomous 模式 / subagent spawn 模板 / reviewer 8 维度 / 修复 loop）
- **参考（项目内自包含）**

> 历史小节 `§6 给具体外部 agent 的提示` 在 2026-05-23 tier 切换时整段删除；`降级到 solo` 段移除（本项目已是 solo-autonomous，无更低降档目标）。

---

## 必守清单（所有 tier 必守的 S2V 核心）

S2V 核心方法论（SDD / BDD / TDD Iron Law / §2.5 三段 commit / ADR / Verification / §7 追踪表 / §8 卡住协议）任何 tier 必守。详见 `docs/s2v/standard.md` §4.5.2（项目内快照，由 `/s2v-init` 时复制）。

> `solo-autonomous` 档：单一主 Agent + subagent + PR-only merge gate 完整保留（git 协作严格度同 team；仅 worker 角色从"外部 session"改为"主 Agent 自身 / subagent"）。

---

## S2V 命令派发（任何进入本项目的 agent 必读）

本项目已初始化 S2V。当用户输入 `/s2v-implement` / `/s2v-add` / `/s2v-tier`
（或用自然语言要求该子流程）：即便你的工具未注册此 `/` 命令、它只是一条普通消息 ——
你已加载本 `AGENTS.md`，据此执行（命令后的文本即其参数）：

- `/s2v-implement <task-spec 路径>` → 严格执行本文件 **§3 Phase / Task 工作流**
  （项目自包含，无需解析 skill 目录）
- `/s2v-add <类型> <名称>` / `/s2v-tier <目标档>` → 解析 s2v skill 目录
  （`$S2V_SKILL_DIR` 或 `full-standard.md` §22.2 已知默认路径）→ 读并严格执行
  `<skill>/add.md` ｜ `<skill>/tier.md`
- `/s2v-prd` / `/s2v-init` 为建项 / 重建项命令，通常不在已初始化项目内运行；确需时走 skill 目录对应文档

Aider 等无 slash 命令系统的工具：以 `--read AGENTS.md` 加载本文件后本规则同样适用。

---

## 0. Adapter 命令读取规则（所有 verification 命令必须走此 helper）

下面 §3/§4 多处提到的 `s2v_run install` / `s2v_run unit-test` 等都依赖以下 helper。
任何 agent（含外部 Codex/Cursor/CI 脚本）跑 baseline / verification 前，**先 source 一次本块**。

> ⚠️ **必须在 bash 下 source**。helper 顶部有 shell guard：非 bash（zsh 等，macOS Catalina+ 默认 shell 即 zsh）下直接 `source` 会命中 guard 干净退出（提示改用 bash）。agent / CI 须显式 `bash -c '...'` 包裹本块及后续 helper 调用，不要在 zsh 里直接 source。

```bash
# 项目内自包含 helper（由 /s2v-init 步 5.5 / /s2v-tier 步 2.5 同步刷新）
# ⚠️ 须 bash 执行：bash -c 'source docs/s2v/scripts/lib/preflight.sh; source docs/s2v/scripts/lib/verify.sh; ...'
source docs/s2v/scripts/lib/preflight.sh
source docs/s2v/scripts/lib/verify.sh
```

提供的函数：

| 函数 | 用途 |
|---|---|
| `s2v_load_cmd <字段>` | 取 adapter §Commands 字段值（Install / Lint / Typecheck / Unit Test / Integration tests / E2E tests / Coverage / Build / Runtime smoke）|
| `s2v_run <key> [required]` | 执行 verification key；占位 hard-fail / N/A 跳过 / unit-test 自动 required |
| `s2v_extract_verify_keys <task-spec>` | 从 task spec §9 抽取 key（按固定安全执行序）|
| `s2v_verify_full "<keys>"` | 跑全套；空列表 / 缺 unit-test 自动 hard-fail |
| `s2v_read_status <task-spec>` | 读 task spec 顶部 `**Status**:` 字段（多词如 "In Progress" 不被截断）|
| `s2v_preflight_input <path>` | 输入路径形态校验（绝对路径 / ./ 前缀 / 非 docs/specs/tasks/ 拒绝）|
| `s2v_preflight_ready <task-spec>` | Ready Gate 全套；rc=0 OK / rc=1 Draft（本档 §4.5：STOP，通知主 Agent/用户审后改 Ready）/ rc=2 硬 STOP |

完整说明 + self-test：见 `docs/s2v/scripts/README.md`。

> **不要硬编码"4 项验证"**：task spec §9 实际列了哪些字段，`s2v_verify_full` 就跑哪些；adapter 字段为 N/A 自动跳过。
>
> **修改 helper 行为**：改全局 skill 的 `scripts/lib/`（路径见 `docs/s2v/standard.md` §22；Claude Code 默认 `~/.claude/skills/s2v/scripts/lib/`，其他 agent 见 §22），跑 `bash scripts/lib/_self-test.sh` 验证，再用 `/s2v-tier` 把项目内快照刷新到最新。**不要直接编辑 `docs/s2v/scripts/`**（会被覆盖）。

---

## 1. Worktree 拓扑

> 本项目主干分支为 `master`。repo 目录名 `ContextForge-Console`。

`solo-autonomous` tier 单一主 Agent 模型 — **不需要**多 agent 并发隔离的预建 worktree 池。主 Agent 按需 per-task 建 worktree：

| 目录 | 分支 | 角色 |
|---|---|---|
| `ContextForge-Console/` (主 repo) | `master` | 协调中心 — 仅 merge PR / 看状态 / 拉 worktree；**禁止任何写操作**（R1.1 HEAD lock）|
| `ContextForge-Console-wt-<scope>/` | `feat/task-<X.Y>-<name>` / `chore/<scope>` | 主 Agent 当前实施 task / chore 的工作区（按需建按需删） |

**典型生命周期**（按需建）：

```bash
git worktree add ../ContextForge-Console-wt-<scope> -b <branch> master
cd ../ContextForge-Console-wt-<scope>
# 主 Agent 在此 edit / commit / push / 开 PR
# merge 后:
cd ../ContextForge-Console
git merge --no-ff <branch>   # 仅主 repo + 仅 §4 Gate 5 期间
git worktree remove ../ContextForge-Console-wt-<scope>
git branch -d <branch>
```

**Phase 依赖顺序**（与 worktree 拓扑无关，反映业务依赖；按 PRD 实施序）：

```text
Phase 1 (foundation) → Phase 2 (platform-baseline) → { Phase 3 workspace-index
                                                        ∥ Phase 4 search-lab
                                                        ∥ Phase 5 memory-ops
                                                        ∥ Phase 6 eval-reports } → Phase 7 (integration)
```

> 历史多 worktree 拓扑（phase 级 + task 级并发隔离表）适用于已废 `team` tier 多外部 worker 场景；当前 tier 下主 Agent 一次只跑一个 task / chore，无需并发隔离。

---

## 2. 铁律（违反会导致代码丢失或污染主线）

> **⚠️ 分支命名约定（统辖本文全部 git 命令）**：下文所有 `main` 均为**你项目主干分支的占位名**，非字面要求。若主干不是 `main`（stock `git init` 默认 `master`，或团队用 `trunk`/`develop`），请把下文每条 git 命令里的 `main`/`origin/main` 整体替换为你的真实主干名 —— 涉及处包括 R6.1 退化表、R7 依赖 PR、§3 工作流 rebase/fetch、Gate 5「切回主干 + merge」、phase smoke rebase。S2V 不强加分支命名。**主干名判定**：`/s2v-init` 落盘后、创建任何 `feat/*`·`chore/*` 分支前所在分支即主干（彼时 `git branch --show-current` 的输出）；有 remote 时亦可取远端默认分支。

### R1 · 主 repo (main) 上禁止业务 commit

主 repo 是协调中心，仅允许：
- 只读：`git status` / `git log` / `git diff` / `git fetch`
- merge：`git merge --no-ff <feat-branch>`（合 PR）
- worktree 管理：`git worktree add/remove`、`git branch <name>`
- tag / release（v1.0 完成后）

### R1.1 · 主 repo HEAD lock 在 master（implementation 必须走 worktree）

**主 repo `git branch --show-current` 必须恒等于主干名**（本项目 `master`）。任何 implementation / chore / spec / AGENTS / adapter / docs / ADR / 测试编辑等**写操作**，**主 Agent 不得在主 repo 上 checkout feat/chore 分支后直接做**，必须先拉 worktree：

```bash
# 主 Agent 改 spec / chore / AGENTS.md / docs 等任何写操作（不区分大小）：
git worktree add ../<repo>-wt-<scope-name> -b <branch-name>   # 例 -b chore/<X>
cd ../<repo>-wt-<scope-name>                                  # 进入新 worktree（物理隔离）
# 在这里 edit / commit / push / 开 PR
# 主 Agent 回到主 repo 做 merge --no-ff
cd ../<repo>
git merge --no-ff <branch-name> ...
git worktree remove ../<repo>-wt-<scope-name>
```

❌ **禁操作**（即便 R6 ✅ 表面允许，§1 设计意图 + R1.1 优先）：
- 主 repo `git checkout feat/<X>` / `chore/<X>` 后做 `commit` / `rebase` / `push` 等任何写
- 主 repo 上直接 implementation（写代码 / 改 spec / 改 AGENTS.md / chore 清理 / docs 编辑）

✅ **唯一例外**：§4 Gate 5 `git merge --no-ff <feat>` 期间 HEAD 是 merge 子动作的一部分，不算违反（merge 完成 HEAD 自动回 master）。

**为什么这样设计**：
- 主 repo HEAD 始终在 master 才能保持协调中心角色（merge 其他 PR / 跑 phase smoke / 跨 task 监督）
- 同时存在多个 PR 待 merge 时，主 repo HEAD 错位会卡住后续 merge
- 强制 worktree 让"实施工作"与"协调工作"在物理上分离，避免角色混淆
- 配合 R4（同一 worktree 只能 1 agent 写）+ R6（PR-only）形成完整隔离

> ⚠️ **历史警示**：2026-05-21 task-1.5 PR #3 收尾 rebase + chore PR #6 Zone.Identifier 清理期间，主 Agent 曾在主 repo 直接 checkout 分支 + commit + push（R6 字面允许但违 §1 设计），导致主 repo HEAD 一度漂离 master。R1.1 即为此事件后立的强化条款。

### R2 · 启动其他 agent 前，自己 worktree 必须 clean

`git status` 必须 `nothing to commit, working tree clean`。否则先 `git stash -u` 或 `git commit`。

### R3 · 每次 commit 后立即验证 `[branch]`

```bash
EXPECTED=$(git branch --show-current)
git commit -m "..." | tee /tmp/c.txt
grep -qE "^\[${EXPECTED} " /tmp/c.txt || {
  echo "BRANCH MISMATCH: 期望 [$EXPECTED] 实际 $(grep -oE '^\[[^ ]+' /tmp/c.txt)"
  echo "→ 不要 push, 走 §5 场景 A 安全修复"
  exit 1
}
```

### R4 · 同一 worktree 同时只能有 1 个写者

`solo-autonomous` tier 下天然成立（主 Agent 一次只在一个 worktree 工作）。R4 保留作为机制约束防意外 — 即便未来切多 worker tier 也需遵守。

### R5 · agent 不得自创 task spec

实施前必须在 `<task-spec-pattern>` 中找到对应 task spec。
- **找到** → 严格按 spec 的 AC / Behavior Contract / Traceability / Verification Plan 执行
- **找不到** → 立刻停下，找主 Agent 用 `/s2v-add task <name>` 生成。**禁止自创 task spec**

### R6 · 主 Agent 只能通过 PR 合入 master

❌ **禁止操作**：
- 在 master 上 `git commit`（含 amend / squash 业务提交）
- 在 master 上 `git rebase` / `cherry-pick` / `reset --hard`
- `git push --force` 到任何已发布分支

✅ **允许操作**（主 Agent，所有动作均在合规位置）：

| 类别 | 命令 | 位置 |
|---|---|---|
| 合 PR | `git merge --no-ff <feat-branch>` | 仅主 repo |
| Tag / Release | `git tag` / `git push origin <tag>` | 主 repo |
| 创建 branch | `git branch <X>` / `git checkout -b <X>` | 主 repo（仅建，不切 HEAD） / worktree（建并切）|
| Worktree 管理 | `git worktree add/remove/list` | 主 repo |
| 只读 | `git status` / `git log` / `git diff` / `git show` / `git fetch` | 任何位置 |
| 切换 HEAD（不写）| `git checkout <existing-branch>` | 主 repo **仅 §4 Gate 5 merge 子动作**（R1.1）/ worktree 自由 |
| Feature branch 写 | `commit` / `rebase <feat>` / `squash` | **必须在 worktree 内**（R1.1）|

#### R6.1 · 无 GitHub remote 时的退化协议

无 `origin` remote 时（判定：`git remote -v | grep -q "^origin"` 为假 — 与 `references/r6-pr-protocol.md` 单一事实源同口径；fork 仓库有 `upstream` 无 `origin` 亦走此分支）退化为纯本地 PR 模拟：

| 步骤 | 有 remote | 无 remote |
|---|---|---|
| 主 Agent 在 worktree 同步 master | `git fetch origin && git rebase origin/master` | `git rebase master`（worktree 共享 .git）|
| 主 Agent 完成产出 | `git push -u origin <branch>` + `gh pr create` | 写 `READY-FOR-MERGE-task-X.Y.md` + commit + 主 Agent 自审 |
| 主 Agent 拉 PR branch | 已在本地 worktree（无需 fetch PR head） | 本地分支已存在 |
| 主 Agent merge | `git merge --no-ff feat/X` + `git push origin main` | `git merge --no-ff feat/X`（无 push）|
| 通知 worktree rebase | comment + GitHub UI | §4.1 STATUS-MAIN.md + 用户转达 |

#### R6.2 · 生效起点

- R6 / R7 自本 AGENTS.md merge 入 main 之后对所有未来 commit 生效
- main 上 R6 加入前的历史 commit 视为 baseline，不需回溯重做

### R7 · 不在 task / feat PR 内直接改 lockfile（`package.json` / `pnpm-lock.yaml` / `go.sum` / 等）

主 Agent 实施一个 task / feat PR 时**不应**在同一 PR 内改 lockfile — lockfile 改动应走独立 `chore/dep-*` PR（理由：clean PR review boundary + 依赖变更与业务变更分离审计）。**两选项**：

**选项 A（推荐 — 简单 task / dep 改动小）**：主 Agent 切独立 `chore/dep-*` worktree → 改 lockfile → 自 PR 自 merge → 回 task worktree rebase。

```bash
# 在 task worktree 发现需新 dep → 切独立 chore worktree:
cd ../<repo>                                  # 回主 repo
git worktree add ../<repo>-wt-chore-dep -b chore/dep-<package-name> master
cd ../<repo>-wt-chore-dep
<add-dep-command>                             # 改 lockfile
git commit -m "chore(dep): add <package>"
git push -u origin chore/dep-<package-name>
gh pr create ...                              # 简单 chore PR，spawn reviewer 后 merge
# merge 后回 task worktree:
cd ../<repo>-wt-task-<X.Y>
git fetch origin && git rebase origin/master
```

**选项 B（留痕复杂 / 跨 task 依赖 / 暂不切上下文）**：主 Agent 在 task worktree 写 `NEEDS-DEP-task-<X.Y>.md`（包名 / 版本 / 用途 / 替代方案）+ commit；之后切独立 worktree 处理时按选项 A；处理完回 task worktree `git rm NEEDS-DEP-task-<X.Y>.md` + commit 闭环（与 §8 BLOCKED / §8.5 SPEC-DRIFT 同款 lifecycle）。

> **override**：小项目接受 lockfile 与业务变更同 PR → adapter §Workflow Overrides 设 `lockfile-protect: false`（本项目曾在 polyglot greenfield 期使用此 override，已撤）。

---

## 2.5 Commit 节律

主 Agent 在每个 feature branch 上至少产出：

| 阶段 | type | 示例 |
|---|---|---|
| RED | `test` | `test(parser): 加 SCEN-2.1.1 ~ 2.1.9 的 9 个 RED 测试` |
| GREEN | `feat` | `feat(parser): 实现 extractHeadings 通过全部 9 个测试` |
| REFACTOR（如有）| `refactor` | `refactor(parser): 提取 walkTokens helper` |
| 文档回填 | `docs` | `docs(spec): 回填 task-2.1 §10 Completion Notes` |

Scope 取值统一为模块名（`<module-1>` / `<module-2>` / `spec` / `agents` / `adapter` / `adr`）。

每次 commit 后立即跑 R3 grep 校验。

---

## 3. Phase / Task 工作流

```bash
# 0. 验证不在主 repo
test "$(basename "$PWD")" != "<repo>" || { echo "ERROR: 不要在主 repo"; exit 1; }

# 1. 验证当前在预期 worktree
EXPECTED_BRANCH=$(git branch --show-current)

# 2. 同步 main（按 R6.1 区分有/无 remote）
if git remote -v | grep -q "^origin"; then
  git fetch origin main
  git rebase origin/main || { echo "rebase 冲突 → 写 BLOCKED-rebase.md"; exit 1; }
else
  git rebase main || { echo "rebase 冲突 → 写 BLOCKED-rebase.md"; exit 1; }
fi

# 3. 基线绿（单一实现 = scripts/lib/verify.sh s2v_baseline_green；冷启动判定先于门禁：
#    greenfield（prune 依赖/docs 后无非脚手架文件）自动跳过 install+typecheck+unit-test，
#    否则三者全跑；排除式+安全偏置非白名单，不靠 runner 退出码。<UNIT_TEST_AREAS>：读
#    adapter §Source And Test Areas > Unit test areas bullet list，空格分隔多 pathspec，无外层引号）
s2v_baseline_green "<UNIT_TEST_AREAS>" || { echo "❌ 基线非绿 - 先解决遗留"; exit 1; }

# 4. 读规格（按顺序）
#    a. AGENTS.md
#    b. <adapter-path>
#    c. <task-spec-path>
#    d. 该 spec §5.1 Required Reading 列出的所有上游 spec
#    e. 对应 .feature 文件
#    f. 相关 ADR

# 4.5. PREFLIGHT — Ready Gate（不通过禁止进 RED）
#      复用 §0 已 source 的 preflight.sh（与 /s2v-implement 步 2 同一 Ready Gate —
#      含 Status 多词解析 / <TBD-by-user> / §6 AC 非空 / §7 SCEN-TEST 非空 全套检查；
#      手写 inline 会漏 §6/§7 空检查，已统一改用 helper）
TASK_SPEC="<task-spec-path>"   # agent 替换为 docs/specs/tasks/task-X.Y-<name>.md 真实路径
s2v_preflight_ready "$TASK_SPEC"
case $? in
  0) : ;;                        # Ready / In Progress，可进 RED
  1) echo "🛑 STOP: $TASK_SPEC Status=Draft — 通知主 Agent / 用户审 §3 Scope / §5 Behavior Contract / §6 AC，把 Status 改成 Ready 再来"
     exit 1 ;;
  *) exit 2 ;;                   # 硬性 STOP（§6 AC 空 / §7 无 SCEN-TEST / 非法 Status / 残留 <TBD-by-user> — 详因已写 stderr）
esac

# 5. RED → GREEN → REFACTOR 三段 commit（按 §2.5）
#    每次 commit 后跑 R3 grep 校验

# 5.5. task done 前跑 §9 Verification → 回填 §10 → 推进 Status
#      §10 schema 见 standard.md §8.3 6 项；推进规则见 §10.5.1 状态机。
#      不依赖 /s2v-implement skill — 主 Agent / 手动实施都必须执行此步。
#      用 §0 helper 自动从 task spec §9 抽取实际列出的 verification key（不要手动维护清单）
VERIFY_KEYS="$(s2v_extract_verify_keys "$TASK_SPEC")"
s2v_verify_full "$VERIFY_KEYS" || exit 1
# C4：覆盖率阈值契约门（声明阈值但 Coverage 命令不自我强制 → STOP）
s2v_coverage_threshold_guard "$TASK_SPEC" || exit 1
#      回填 §10 Completion Notes 6 项中文 schema（agent 自行编辑 task spec）
#      字段名速查（权威以 docs/s2v/standard.md §8.3 为准；本注释仅供 agent 减少跳查）：
#        1. **完成日期**：YYYY-MM-DD
#        2. **改动文件**：- src/<file>（新增/修改）...
#        3. **commit 列表**：- <short-hash> <message>
#        4. **§9 Verification 结果**：按本 task §9 实际列出的 key 逐行展开
#             - install: ✅ / skipped: <reason> / N/A
#             - lint: ✅ / skipped / N/A
#             - typecheck: ✅
#             - unit-test: N passed / 0 failed   <!-- 强制：不允许 skipped -->
#             - integration / e2e / build: ✅ / skipped / N/A
#             - coverage: NN.N% / 阈值 NN%
#             - runtime-smoke: ✅ <evidence: 端口/截图/日志>
#             - manual: ✅ <证据/截图/确认者>
#        5. **剩余风险 / 未做项**：一句话或「无」
#        6. **下游 task 影响**：受影响 task ID 列表或「无」
#      （Waived AC 时另加第 7 项 "Waiver 登记"，按 §12.3 五项填，详见 standard §10）
# 推进 Spec Status: Ready / In Progress → Done（portable perl，BSD/macOS + GNU/Linux 通用）
# ⚠️ 不要用 `sed -i ''`（BSD-only，CI/Linux 容器会失败）
perl -i -pe 's/^\*\*Status\*\*: (Ready|In Progress)$/\*\*Status\*\*: Done/' "$TASK_SPEC"
grep -qE "^\*\*Status\*\*: Done$" "$TASK_SPEC" \
  || { echo "🛑 Status 推进失败 — 检查 $TASK_SPEC 顶部"; exit 1; }
git add "docs/specs/tasks/task-<X.Y>-"*.md   # 双引号让 <X.Y> 不被 bash 当输入重定向
git commit -m "docs(spec): 回填 task-<X.Y> §10 Completion Notes + Status → Done"

# 6. task done → push branch（无 remote 时跳过）
if git remote -v | grep -q "^origin"; then
  git push -u origin "$EXPECTED_BRANCH"
fi

# 7. 通知主 Agent
#    有 remote：开 PR（与 references/r6-pr-protocol.md 同款）
#      gh pr create --base main --title "task-<X.Y>: <一句话>" \
#        --body "实现 task-<X.Y>，详见 docs/specs/tasks/task-<X.Y>-*.md"
#      （若 gh 未安装：在 GitHub/GitLab Web 上从 $EXPECTED_BRANCH 发起 PR 到 main）
#    无 remote：写 READY-FOR-MERGE-task-<X.Y>.md + commit + 用户转达
```

---

## 4. PR 合入流程（PR-only，主 Agent 跑 phase smoke gate）

合并 PR 由仅主 Agent 在主 repo 执行。任何 PR 合入 main 前必须通过以下 5 步 gate：

```bash
cd "<main-repo-path>"   # agent 替换为主 repo 真实路径

# Gate 0：先回收该 task 的 worktree —— 其 commit 已在 feature branch 上（worktree
#         与主 repo 共享 .git），移除 worktree **不丢任何提交**；不先移除则下面 Gate 1
#         的 `git checkout feat/...` 会撞 `fatal: '...' is already checked out at
#         '../<repo>-wt-task-<X.Y>'`（步 4.B 建的 worktree 仍占用该分支）。
git worktree remove "../<repo>-wt-task-<X.Y>" 2>/dev/null \
  || { [ -e "../<repo>-wt-task-<X.Y>" ] && echo "⚠️ Gate 0: worktree 仍存在但 remove 失败（可能有未提交改动）— 处理后 git worktree remove --force 再重跑 gate" >&2; true; }

# Gate 1：切到 PR branch（有 remote 时先 fetch；无 remote 直接 checkout 本地分支）
if git remote -v | grep -q "^origin"; then
  git fetch origin
fi
git checkout "feat/<task-X.Y-name>"

# Gate 2：跑 task §9 Verification Plan 全套
#   §0 helper 自动从 task §9 抽取 key（不要硬编码清单 — 否则需要人工删减，会漏/误执行）
TASK_SPEC="docs/specs/tasks/task-<X.Y>-<name>.md"
VERIFY_KEYS="$(s2v_extract_verify_keys "$TASK_SPEC")"
s2v_verify_full "$VERIFY_KEYS" || exit 1
# C4：覆盖率阈值契约门（声明阈值但 Coverage 命令不自我强制 → BLOCK）
s2v_coverage_threshold_guard "$TASK_SPEC" || { echo "BLOCKED: 覆盖率阈值声明了但 Coverage 命令未自我强制（C4）"; exit 1; }

# Gate 3：Phase 兜底门禁 + 端到端 smoke（按当前 task 在 phase 内位置判定）
#   - phase 内最后一个 task / 跨 phase 集成 task → 必须过 phase 门禁 + 跑 §6 smoke 且全过
#   - phase 内非最后 task → 跳过此 Gate；merge commit 注明 deferred
#   ⚠️ C1：§6 smoke 前先过 s2v_preflight_phase（§6 仍 <TBD>/空 或 phase Status
#      非法 → BLOCK）。"是否最后 task" **机械判定**自 adapter Task 总索引（C1 复审：
#      旧 ${IS_LAST_TASK_IN_PHASE:-1} 默认会把非最后 task 误当最后→§6 仍 <TBD>→
#      误 BLOCK，与下方判定矩阵冲突）。判定不能 → STOP 交人工，不静默放行也不全 BLOCK。
ADAPTER="<adapter-path>"        # agent 替换为实际 adapter（如 docs/s2v-adapter.md）
THIS_TASK="<X.Y>"              # agent 替换为本 task id（如 2.3）
PHASE_NO="${THIS_TASK%%.*}"
# 本 phase 内、非本 task、Status≠Done 的 task 行数（adapter §Task 总索引：| Task | 模块 | Spec | Status | … |）
PENDING="$(awk -F'|' -v p="${PHASE_NO}." -v self="$THIS_TASK" '
  # 限定到 §Task 总索引 子段 — 防 §BDD Feature 索引 / 其他 H2 段的 | N.N | 行被误算 pending
  # （BDD 索引行只有 2 列，$5 空 != "Done" 会被错算入；本守卫确保只读 6 列的 Task 总索引表）
  /^## Task 总索引/ { in_section=1; next }
  /^## /            { if (in_section) in_section=0 }
  in_section && /^\| *[0-9]+\.[0-9]+ *\|/ {
    id=$2; gsub(/[[:space:]]/,"",id);
    st=$5; gsub(/^[[:space:]]+|[[:space:]]+$/,"",st);
    if (index(id,p)==1 && id!=self && st!="Done") c++
  }
  END { print c+0 }
' "$ADAPTER" 2>/dev/null)"
if [ -z "$PENDING" ]; then
  echo "BLOCKED: 无法读 adapter §Task 总索引判定本 task 是否 phase 内最后（$ADAPTER）"
  echo "  按下方判定矩阵人工确认后，显式设 IS_LAST_TASK_IN_PHASE=0|1 + IS_CROSS_PHASE_INTEGRATION=0|1 重跑本 gate"
  exit 1
fi
IS_LAST_TASK_IN_PHASE=0; [ "$PENDING" = "0" ] && IS_LAST_TASK_IN_PHASE=1
IS_CROSS_PHASE_INTEGRATION="${IS_CROSS_PHASE_INTEGRATION:-0}"   # 跨 phase 集成 task 无法从索引推断，agent 按矩阵显式设 1
if [ "$IS_LAST_TASK_IN_PHASE" = "1" ] || [ "$IS_CROSS_PHASE_INTEGRATION" = "1" ]; then
  PHASE_SPEC="docs/specs/phases/phase-${PHASE_NO}-<name>.md"   # agent 替换 <name> 为本 phase 名
  s2v_preflight_phase "$PHASE_SPEC" || { echo "BLOCKED: phase §6 未填实 / Status 非法 — 最后 task 不得合并，先补 phase spec §6（C1 集成兜底）"; exit 1; }
  # 通过后按 PHASE_SPEC §6 列出的端到端 smoke 命令执行，必须全过（失败 → block，不 merge）
fi

# Gate 4：检查 §10 Completion Notes 已按统一 6 项 schema 回填
#         schema 见 standard.md §8.3 / s2v-implement 步 10
#
#         注意：不能用 awk '/^## 10\./,/^## /' — 起始行也匹配结束模式，只输出标题行。
#         必须用状态机：起始行后开始捕获，遇到下一个 ## heading 才停。
NOTES=$(awk '
  /^## 10\. Completion Notes/ { in_section=1; next }
  in_section && /^## /        { in_section=0 }
  in_section                  { print }
' "$TASK_SPEC")

# 第 1 道：6 项 outline 字段全检（与 docs/s2v/standard.md §8.3 / s2v-implement 步 10 一致）
echo "$NOTES" | grep -qE "完成日期.*20[0-9]{2}-[0-9]{2}-[0-9]{2}" || { echo "BLOCKED: §10 缺『完成日期』（YYYY-MM-DD）"; echo "  ↳ 若本 task 是 Waive 未实施：§10 仍须规范化 6 项（完成日期填 Waive 当天）+ 清占位 — 见本文件『Waive 后的留痕要求』/ references/blocked-protocol.md"; exit 1; }
echo "$NOTES" | grep -qE "改动文件"                                  || { echo "BLOCKED: §10 缺『改动文件』"; exit 1; }
echo "$NOTES" | grep -qE "commit 列表"                               || { echo "BLOCKED: §10 缺『commit 列表』"; exit 1; }
echo "$NOTES" | grep -qE "Verification 结果|verification 结果"       || { echo "BLOCKED: §10 缺『§9 Verification 结果』"; exit 1; }
echo "$NOTES" | grep -qE "剩余风险"                                  || { echo "BLOCKED: §10 缺『剩余风险』"; exit 1; }
echo "$NOTES" | grep -qE "下游 task 影响|下游影响"                    || { echo "BLOCKED: §10 缺『下游 task 影响』"; exit 1; }

# 第 1.5 道：§10 Verification 段必须按 §9 实际 key 集合 1:1 记录（防 agent 用别 key 凑数过 count gate）
#         §9 keys 复用 Gate 2 已赋值的 $VERIFY_KEYS（s2v_extract_verify_keys 输出，固定执行序 + 去重）
#         §10 keys 从 VERIF_SECTION 用同一标准 key 集合 grep 抽取
#         missing = §9 - §10 → BLOCK；extra = §10 - §9 → warn 不阻断（允许 §10 写额外说明，但提示 §9 漏写风险）
#
# Guard：若 Gate 2 被改流程绕过 → $VERIFY_KEYS 空 → for 循环不进 → 集合校验静默失效。
#        本 guard 强制要求 Gate 2 已赋值（生产路径上 Gate 1→2→3→4 顺序固定，不会触发；防御性兜底）。
[ -z "$VERIFY_KEYS" ] && { echo "BLOCKED: VERIFY_KEYS 未赋值 — Gate 2 应先跑（s2v_extract_verify_keys + s2v_verify_full）"; exit 1; }

VERIF_SECTION=$(echo "$NOTES" | awk '
  /Verification 结果|verification 结果/ { in_verif=1; next }
  in_verif && /^[*-] \*\*(剩余风险|下游)/ { in_verif=0 }
  # 跳过 markdown 围栏内的内容 — 防 agent 把 verification 结果藏在 ``` 块里绕过 grep（P1 修复）
  in_verif && /^[[:space:]]*```/ { in_fence = !in_fence; next }
  in_verif && !in_fence { print }
')
NOTES_KEYS=$(echo "$VERIF_SECTION" \
  | grep -oE "^[[:space:]]+-[[:space:]]+(install|lint|typecheck|unit-test|integration|e2e|build|coverage|runtime-smoke|manual):" \
  | sed -E 's/^[[:space:]]+-[[:space:]]+([a-z-]+):.*$/\1/' \
  | sort -u)

MISSING=""
for k in $VERIFY_KEYS; do
  echo "$NOTES_KEYS" | grep -qx "$k" || MISSING="$MISSING $k"
done
if [ -n "$MISSING" ]; then
  echo "BLOCKED: §10『§9 Verification 结果』段缺少 §9 列出的 key（按 implement.md 步 10 / standard §10 模板必须 1:1 对应）："
  echo "$MISSING" | tr ' ' '\n' | sed '/^$/d; s/^/  - /'
  echo ""
  echo "  §9 列出（按固定执行序）：$VERIFY_KEYS"
  echo "  §10 实际记录       ：$(echo $NOTES_KEYS | tr '\n' ' ')"
  echo "  示例补法：'- unit-test: 12 passed' / '- coverage: 87.3%' / '- build: ✅'"
  exit 1
fi

EXTRA=""
for k in $NOTES_KEYS; do
  case " $VERIFY_KEYS " in *" $k "*) ;; *) EXTRA="$EXTRA $k" ;; esac
done
if [ -n "$EXTRA" ]; then
  echo "⚠️  §10 记录了 §9 没列的 key（不阻断，但请确认是否 §9 漏写）："
  echo "$EXTRA" | tr ' ' '\n' | sed '/^$/d; s/^/  - /'
fi

# 第 2 道：占位拒绝 — §10 内不允许任何 <XXX> 形式的模板 token（防止"字段在但值仍是占位"过 gate）
#   先过 _s2v_strip_retained（§0 已 source preflight.sh，单一源剥除函数）剥掉
#   §8.3 / §10 模板保留的 <!-- --> 注释 / ^> blockquote：§10 schema 指引 blockquote
#   合法含字面 <TBD-after-impl>，不剥则**正确完工**的 task 也被本门误 BLOCK
#   （DEFECT-P3-C，与 DEFECT-1 同根；禁止改回裸 grep，剥除逻辑须单一源 —— 防两处
#   盲点漂移，见 preflight.sh _S2V_STRIP_PREAMBLE）。
#   regex 解释：匹配 <字母_数字_-> 形式的纯标识符 token，能抓 <source-file-1> / <hash1> / <RISK_OR_NONE> / <DOWNSTREAM_OR_NONE> 等真实未替换占位
#   不会误伤 markdown autolink（如 <https://...>，因为 :// 不在字符集内，整个串匹配不上）
PLACEHOLDERS=$(echo "$NOTES" | _s2v_strip_retained | grep -oE "<[A-Za-z_][A-Za-z0-9_-]*>" | sort -u || true)
if [ -n "$PLACEHOLDERS" ]; then
  echo "BLOCKED: §10 仍含未替换的模板占位（应填真实值再 commit）："
  echo "  ↳ 若本 task 是 Waive 未实施：未实施字段填字面量『无（已 Waive，未实施）』并清占位，见本文件『Waive 后的留痕要求』"
  echo "$PLACEHOLDERS" | sed 's/^/  - /'
  echo ""
  echo "   常见示例 → 应替换为："
  echo "   <source-file-1>      → src/parser.ts"
  echo "   <hash1>              → 真实 git short hash（如 abc1234）"
  echo "   <RISK_OR_NONE>       → 一句话风险描述，或字面量「无」"
  echo "   <DOWNSTREAM_OR_NONE> → 受影响下游 task ID 列表，或字面量「无」"
  echo "   <TBD-after-impl>     → 任何 init 时的占位都必须在完工时替换"
  echo ""
  echo "   §10 中**禁止**使用 <...> 形式的尖括号占位 — 即使在反引号内（grep 是纯文本，"
  echo "   不解析 markdown code span，仍会匹配 BLOCK）。如需描述泛型变量名，"
  echo "   改为 'type parameter T' / 'the param value' / 'foo（泛型）' 等无尖括号写法。"
  exit 1
fi

echo "✅ §10 Completion Notes 已按 6 项 schema 完整回填，且无未替换占位"

# 第 3 道：Status 状态机校验（仅检查顶部 Status 合法性 + Blocked 拦截）
SPEC_STATUS=$(grep -E "^\*\*Status\*\*:" "$TASK_SPEC" | head -1 \
  | sed -E 's/^\*\*Status\*\*:[[:space:]]*//; s/[[:space:]]+$//')
case "$SPEC_STATUS" in
  Done|Waived)
    : # 合法终态；Waiver 检查统一在第 4 道触发
    ;;
  Blocked)
    echo "🛑 STOP: Spec Status=Blocked — 不允许合 PR，先解决 BLOCKED-task-*.md"
    exit 1
    ;;
  *)
    echo "🛑 STOP: Spec Status='$SPEC_STATUS'（合 PR 前应为 Done / Waived）"
    exit 1
    ;;
esac

# 第 3.5 道（13 轮 P2-2 修复）：§7 行级状态门 — 顶部 Done 时所有行只能 Done|Waived；
# 防止"顶部状态推进了 / 行级仍 Not Started/Test Red 等" → 假完成 + 破坏 SDD/BDD/TDD 审计链
if [ "$SPEC_STATUS" = "Done" ]; then
  # markdown bold 兼容：`**Not Started**` / `**Test Red**` 等加粗变体也要识别为非终态
  # （task-1.4 实战发现 §7 Status 列若写 `**Done**` / `**Waived**`，旧 regex 漏报）
  NON_TERMINAL_ROWS=$(awk '/^## 7\. /,/^## 8\./' "$TASK_SPEC" \
    | grep -E "^\|.*\|[[:space:]]*\*{0,2}(Not Started|Draft|Ready|Spec Ready|Scenario Ready|Test Red|In Progress|Verified|Blocked)\*{0,2}[[:space:]]*\|?[[:space:]]*$" \
    || true)
  if [ -n "$NON_TERMINAL_ROWS" ]; then
    echo "BLOCKED: 顶部 Status=Done 但 §7 追踪表仍有非终态行（破坏 SDD/BDD/TDD 审计链）："
    echo "$NON_TERMINAL_ROWS" | sed 's/^/  /'
    echo ""
    echo "  规则：顶部 Status=Done 时，§7 所有行 Status 只能是 Done 或 Waived。"
    echo "  实施 agent 应在 implement.md 步 10 把通过的行推进为 Done；Waived 行保留原状态。"
    echo "  Verified 视为中间态（已通过测试但未最终完工），合 PR 前应推进到 Done。"
    exit 1
  fi
fi

# 第 4 道：任意 Waived 必须按 §12.3 五项登记 + 每个 Waived 标识独立 block
# P1-5：严格正则 — 只匹配 Status 列单独一格 = "Waived"（前后 | 包围 + 可选空格），避免备注列含字样误触发
# markdown bold 兼容：`**Waived**` 加粗变体也识别（task-1.4 PR #12 实战发现，旧 regex 漏报 → Door 4 假阴性 → Waiver block 校验被静默跳过）
WAIVED_ROWS=$(awk '/^## 7\. /,/^## 8\./' "$TASK_SPEC" | grep -E "^\|.*\|[[:space:]]*\*{0,2}Waived\*{0,2}[[:space:]]*\|?[[:space:]]*$" || true)
WAIVED_ROW_COUNT=0
[ -n "$WAIVED_ROWS" ] && WAIVED_ROW_COUNT=$(echo "$WAIVED_ROWS" | grep -c .)

# 13 轮 P2-1：每个 Waived 行抽标识 — 优先 AC，缺则退化到 SCEN / TEST（兼容 §7 第一列是自然语言 criterion 的项目）
WAIVED_IDS=""
while IFS= read -r row; do
  [ -z "$row" ] && continue
  id=$(echo "$row" | grep -oE "AC-?[0-9.]+" | head -1)
  [ -z "$id" ] && id=$(echo "$row" | grep -oE "SCEN-?[0-9.]+" | head -1)
  [ -z "$id" ] && id=$(echo "$row" | grep -oE "TEST-?[0-9.]+" | head -1)
  [ -n "$id" ] && WAIVED_IDS="$WAIVED_IDS $id"
done <<< "$WAIVED_ROWS"
WAIVED_IDS=$(echo "$WAIVED_IDS" | tr ' ' '\n' | sort -u | grep -v '^$' | tr '\n' ' ')

if [ "$SPEC_STATUS" = "Waived" ] || [ "$WAIVED_ROW_COUNT" -gt 0 ]; then
  ctx=""
  [ "$SPEC_STATUS" = "Waived" ] && ctx="顶部 Status=Waived"
  if [ "$WAIVED_ROW_COUNT" -gt 0 ]; then
    if [ -n "$ctx" ]; then
      ctx="$ctx + §7 行级 Waived $WAIVED_ROW_COUNT 行"
    else
      ctx="§7 行级 Waived $WAIVED_ROW_COUNT 行"
    fi
  fi

  # 13 轮 P2-1：把 §10 切成 Waiver block — 每个"豁免对象：<ID>"行作为 block 起点，每个 block 独立检查五项
  # 旧版只在整段 §10 grep，"AC1 五项齐全 + AC2 只有豁免对象" 的混合场景能绕过
  # 用行级状态机（不用 RS 多字符 — BSD awk 不支持，跨 awk 兼容）
  WAIVER_BLOCKS=$(echo "$NOTES" | awk '
    function emit_block(   m) {
      m = ""
      if (!index(block, "原因"))     m = m " 原因"
      if (!index(block, "替代验证")) m = m " 替代验证"
      if (!index(block, "补齐条件")) m = m " 补齐条件"
      if (!index(block, "负责人"))   m = m " 负责人"
      if (m == "") print "OK:" id
      else print "INCOMPLETE:" id ":" m
    }
    BEGIN { in_block = 0; block = ""; id = "" }
    # P2-B 修复：用列表项锚点，避免"原因：此处对豁免对象要求过严"等散文中含字面量误触发 phantom block
    /^[[:space:]]*-[[:space:]]*\*?\*?豁免对象[\*]*[：:]/ {
      if (in_block) emit_block()
      in_block = 1
      block = $0 "\n"
      id = "未识别"
      if (match($0, /(AC|SCEN|TEST)-?[0-9.]+/)) {
        id = substr($0, RSTART, RLENGTH)
      }
      next
    }
    in_block && /^[[:space:]]*-[[:space:]]*\*\*(剩余风险|下游)/ {
      emit_block(); in_block = 0; next
    }
    in_block && /^## / {
      emit_block(); in_block = 0; next
    }
    in_block { block = block $0 "\n" }
    END { if (in_block) emit_block() }
  ')

  if [ -z "$WAIVER_BLOCKS" ]; then
    echo "BLOCKED: $ctx，但 §10 缺『Waiver 登记』段（standard §10 必填，每个 Waived 标识一个独立 block）"
    exit 1
  fi

  REGISTERED_IDS=$(echo "$WAIVER_BLOCKS" | sed -E 's/^(OK|INCOMPLETE):([^:]+).*$/\2/' | sort -u | tr '\n' ' ')
  INCOMPLETE_BLOCKS=$(echo "$WAIVER_BLOCKS" | grep "^INCOMPLETE:" || true)

  # 1) 每个 §7 Waived ID 都要在 §10 有对应 block
  if [ -n "$WAIVED_IDS" ]; then
    UNREGISTERED=""
    for id in $WAIVED_IDS; do
      case " $REGISTERED_IDS " in *" $id "*) ;; *) UNREGISTERED="$UNREGISTERED $id" ;; esac
    done
    if [ -n "$UNREGISTERED" ]; then
      echo "BLOCKED: §7 Waived 标识在 §10 没有对应 Waiver block："
      echo "  §7 Waived IDs       : $WAIVED_IDS"
      echo "  §10 已登记 IDs      : $REGISTERED_IDS"
      echo "  缺 block 的 IDs     :$UNREGISTERED"
      echo "  每个 Waived 标识一个独立块『- **Waiver 登记 <ID>**:』+ 豁免对象/原因/替代验证/补齐条件/负责人 五项"
      exit 1
    fi
  fi

  # 2) 每个 §10 Waiver block 都必须五项齐全（即使 §7 没列 ID 也要每个 block 自检）
  if [ -n "$INCOMPLETE_BLOCKS" ]; then
    echo "BLOCKED: §10 Waiver block 五项不齐（standard §12.3 — 每个块独立检查）："
    echo "$INCOMPLETE_BLOCKS" | sed -E 's/^INCOMPLETE:([^:]+):(.*)$/  - \1 缺：\2/'
    exit 1
  fi

  echo "✅ Waiver（$ctx）— $(echo $REGISTERED_IDS | wc -w | tr -d ' ') 个 block 全部五项齐全"
fi

# Gate 5：切回 main + merge PR（--no-ff 保留 PR 边界）
git checkout main
git merge "feat/<task-X.Y-name>" --no-ff -m "merge: <task-X.Y> <一句话>"
# ⚠️ 这是 main 上唯一允许的写操作（R6 例外：merge --no-ff）
```

**Phase smoke gate 判定矩阵**：

| 场景 | Phase smoke 命令 | merge 决定 |
|---|---|---|
| Phase 内最后一个 task | 必须全过 | 通过 → merge；失败 → block |
| Phase 内非最后 task | 跳过 | merge 注明 "phase smoke deferred to <last-task>" |
| 跨 phase 集成 task | 必须全过 | 同最后 task |

merge 后清理 feature branch（worktree 已在 Gate 0 回收，不再重复 remove）：

```bash
git branch -d "feat/<task-X.Y-name>"
git push origin --delete "feat/<task-X.Y-name>"   # 远程也删（如有）
```

---

## 4.1 Rebase 同步（自处理）

`solo-autonomous` tier 下主 Agent 一次只在一个 worktree 工作 — 不存在"通知其他 worktree" 场景。每次 merge PR 后，主 Agent 在当前活跃 worktree（如有）自跑 rebase：

```bash
# 在活跃 worktree 内（merge 完一个 PR 后切换到下一个 task）：
git fetch origin && git rebase origin/master
# 冲突 → 写 BLOCKED-rebase.md 留痕 → 自己解 / 求用户 / 写 SPEC-DRIFT
# 无冲突 → 继续
```

> 如同时维护多个 long-lived worktree（罕见 — 通常 task 完即清），rebase 全主 Agent 自跑，无需 STATUS-MAIN.md 协调文件（该机制属已废多 worker 场景）。

---

## 5. 异常处理

### 场景 A · commit 落错分支（R6 + R3 双保险后理论上不应发生）

> ⚠️ **铁律**：发现 branch mismatch 后**立即停手**。**禁止**任何 agent 自动跑下面的命令——必须先**备份 + 给用户看清**才能动手。

#### A.1 发现：先停 + 备份（agent 自动）

```bash
# R3 校验失败时（[branch] 与 EXPECTED 不一致）：
EXPECTED="<期望分支>"            # 你本以为在哪个分支
WRONG=$(git branch --show-current)   # 实际落在哪个分支
WRONG_HASH=$(git rev-parse HEAD)     # 错 commit 的 hash

# 1. 立刻 push 错分支到远程做 1 份备份（防止本地 reset 丢 commit）
git push origin "${WRONG}":"backup/${WRONG}-mismatch-$(date +%s)" || \
  echo "⚠️ push 备份失败，请手动 git tag backup-${WRONG_HASH:0:7} 后再继续"

# 2. tag 一份本地备份（不依赖 remote）
git tag "backup/${WRONG}-mismatch-${WRONG_HASH:0:7}" "${WRONG_HASH}"

# 3. 写 BLOCKED-branch-mismatch.md 给主 Agent / 用户看
cat > BLOCKED-branch-mismatch.md << EOF
# 分支错位事故

- 期望分支：${EXPECTED}
- 实际落于：${WRONG}
- 错 commit：${WRONG_HASH}
- 备份 tag：backup/${WRONG}-mismatch-${WRONG_HASH:0:7}
- 备份 branch（远程）：backup/${WRONG}-mismatch-...

请 **用户审核后** 再决定如何修复（见下方 A.2 选项）。
EOF
git add BLOCKED-branch-mismatch.md && git commit -m "blocked(branch): ${WRONG_HASH:0:7} 落错到 ${WRONG}，已备份"

echo "🛑 STOP。已备份。等用户决定修复方案后再继续。"
exit 1
```

#### A.2 修复（**仅在用户明确确认后** 才执行）

> 用户读完 `BLOCKED-branch-mismatch.md` 后，从下面三个选项里选一个回复 agent。

**选项 1 — 把 commit 移到正确分支，错分支回退到 origin**（最常见）

```bash
# 前置：用户已读 BLOCKED 并明确说"按选项 1 修"
git checkout "${EXPECTED}"             # 切到期望分支（如 feat/<correct>）
git merge --ff-only "${WRONG}"         # fast-forward 把 commit 拉过来
                                       # 如果这步报"non-fast-forward"，停手再问用户

# 此时已不在 ${WRONG} 分支上，可以安全 branch -f
git branch -f "${WRONG}" origin/"${WRONG}"   # 错分支指针回退到远程状态
                                              # 注意：必须确认 origin/${WRONG} 存在且健康
git push -u origin "${EXPECTED}"
```

**选项 2 — 保留错分支历史，把 commit cherry-pick 到正确分支**

```bash
git checkout "${EXPECTED}"
git cherry-pick "${WRONG_HASH}"
# 错分支保持原样（用户后续自行决定是否 revert / 删除）
git push -u origin "${EXPECTED}"
```

**选项 3 — 用户决定保留错落位置**（罕见，例如错分支其实可接受）

由用户手动操作或明确指令 agent，不在此模板内。

#### 红线（永不触碰）

- 🚫 `git reset --hard` —— 全局 dangerous-ops 禁用
- 🚫 `git push --force` 到 main / 共享分支
- 🚫 删除 tag 或 backup branch（直到用户确认修复成功）
- 🚫 任何"agent 自己判断对就上"的修复路径——必须用户在 BLOCKED 文件后明确回复

### 场景 B · rebase 冲突

主 Agent 自处理：

1. 写 `BLOCKED-rebase.md`（含冲突文件 + 解决方向 / 选项） + commit + push branch（留审计痕迹）
2. 在 worktree 内手动解冲突（或 AskUserQuestion 求决策）
3. 解决后 `git rm BLOCKED-rebase.md` + commit + 接力

### 场景 C · 新增 worktree（仅主 Agent）

```bash
# phase 级（主 Agent 手动建）：
git branch "feat/<phase-name>"
git worktree add "../<repo>-wt-<phase-name>" "feat/<phase-name>"
# task 级 worktree 由 /s2v-implement 步 4.B 自动建（../<repo>-wt-task-<X.Y> + feat/task-<X.Y>-<name>）— 主 Agent 通常无需手动建
```

### 场景 D · 卡住 / AC 持续红 → 见 §8

---

## 7. 拓扑健康检查

```bash
git worktree list
# 主 repo HEAD 必须在 master（R1.1 lock）
# 活跃 worktree HEAD 可在任意 feat/chore 分支，但应 ≥ master 的某个 commit
# master 自身应只有 merge commit（R6.2 生效起点之后）
```

---

## 8. 卡住与豁免协议

### 触发条件

任一 主 Agent 满足以下**全部**条件即视为"卡住"：

1. 同一 AC 连续失败 ≥3 次
2. 已尝试 systematic-debugging 4 阶段（根因 → 模式 → 假设 → 实施）
3. 已检查上游 task spec / ADR 是否有遗漏的契约信息

### 卡住后的标准动作

1. 不要硬猜 / 塞 mock / 改 spec
2. 写 `BLOCKED-task-<X.Y>.md`：

   ```markdown
   # BLOCKED — task-<X.Y>

   ## 卡住的 AC
   - AC<N>: <原文>

   ## 已尝试方案
   1. <尝试 1> → 失败原因
   2. <尝试 2> → 失败原因
   3. <尝试 3> → 失败原因

   ## 当前假设
   - 我认为根因可能是 X，证据是 Y

   ## 主 Agent 决策需求
   - 选项 A: 修改 spec（具体改哪行）
   - 选项 B: 给一个提示让我继续
   - 选项 C: Waive 该 AC（按 s2v §12.3 五项填写）

   ## 当前测试 / 代码状态
   - 红测试在 <test-file>:<line>
   - 实施代码在 <src-file>:<line>
   ```

3. `git add BLOCKED-task-<X.Y>.md && git commit -m "blocked(<scope>): task-<X.Y> AC<N> 求助"`
4. push branch + 在 PR 标 `[BLOCKED]`（或在 PR title 加前缀）
5. 退出 worktree，等主 Agent 决策

### 主 Agent 自决策路径

| 决策 | 主 Agent 动作 |
|---|---|
| 选项 A 改 spec | 切独立 `chore/spec-fix-task-X.Y` worktree（R1.1）→ 改 task spec → 自 PR 自 merge → 回 task worktree rebase → `git rm BLOCKED-*.md` + 接力 |
| 选项 B 自决 | 在 task worktree 决定一种实施变通 → `git rm BLOCKED-*.md` + 接力（理由写 commit message） |
| 选项 C Waive | 改 task spec Status → Waived + 在 §10 Completion Notes 追加 **Waiver 登记**（§12.3 五项展开）+ **规范化 §10 其余 6 项**（见下方留痕要求）→ 自 PR 自 merge → `git rm BLOCKED-*.md` + 跳过该 AC |
| 选项 D 求用户 | 写 `BLOCKED-*.md` 含具体卡点 + 解决方向选项 → AskUserQuestion 求决策 → 按用户裁决执行 A/B/C |

### Waive 后的留痕要求（s2v §12.3 + §10 Waiver 登记）

任何 Waive 的 AC 必须在 task spec **§10 Completion Notes 的 "Waiver 登记" 子项**追加（这是 Waiver 在 Task Spec 中的**唯一承载位置**，不要新建 §11 / §12 段或写到"剩余风险"自由文本里）：

```markdown
- **Waiver 登记**：
  - **AC<N> Waived**：
    - 豁免对象：<AC 描述或 SCEN-X.Y.N>
    - 原因：<技术 / 业务 / 时间>
    - 替代验证：<命令 / 手工 checklist>
    - 补齐条件：<何时 / 触发条件>
    - 负责人：<主 Agent / 用户 / 关联 ADR / Issue 链接>
```

> Gate 4 检测到 task spec 顶部 Status = Waived 但 §10 缺 "Waiver 登记" 子项 → BLOCK。详见 standard.md §10 / §12.3。
>
> ⚠️ **Waive 还须规范化 §10 其余 6 项**（Gate 4 door 1「6 项字段全检」+ door 2「占位拒绝」**无条件先于** Waiver 专用 door 执行，不因 Status=Waived 豁免）。不可达 AC 被 Waive 的 task 通常**从未实施**，§10 仍是 init/add 占位 → 若只加 Waiver 登记就 commit，Gate 4 会在 door 1（缺『完成日期』）即 BLOCK，永远到不了 Waiver 校验。Waive 时主 Agent 必须同时：
> - **完成日期** → 填 Waive 当天日期（YYYY-MM-DD）
> - **改动文件 / commit 列表 / §9 Verification 结果 / 剩余风险 / 下游 task 影响** → 未实施填字面量 `无（已 Waive，未实施）`；部分实施填实际值
> - **清除所有 `<TBD-after-impl>` / `<...>` 占位**（door 2 见占位即 BLOCK）
>
> 这样 §10 同时满足 door 1/2（6 项齐 + 无占位）与 door 4（Waiver 五项齐）→ 文档化 Waive 路径才能"自 PR 自 merge"。

---

## 8.5 SPEC-DRIFT 升交协议

### 触发条件

主 Agent 实施时发现 task spec §1-§9 的"业务契约字段"（Background / Goal / Scope&Out-of-Scope / Actors / Behavior Contract / AC / Risks / Verification Plan）写错或需要改。主 Agent **禁止私自改 task spec**（R5 单一事实源 + adapter §派工模板硬约束）。

### 标准动作

1. 不要私自改 task spec
2. 写 `SPEC-DRIFT-task-<X.Y>.md`：

   ```markdown
   # SPEC-DRIFT — task-<X.Y> `<module>`

   > 状态：**待主 Agent 裁决**

   ## 漂移点
   - <field>: <原文> → 建议 <修改>

   ## 影响
   - 上游 / 下游 / 自身：<具体影响>

   ## 建议处理
   - 选项 A: 主 Agent 改 spec（具体改哪行）
   - 选项 B: 主 Agent 给提示，主 Agent 在现有 spec 下变通
   - 选项 C: 撤项（task spec 该字段不变，建议方向不采纳）
   ```

3. `git add SPEC-DRIFT-task-<X.Y>.md && git commit -m "drift(<scope>): task-<X.Y> spec 漂移求裁"`
4. push branch + 在 PR 标 `[spec-drift]`

### 主 Agent 自决策路径

| 决策 | 主 Agent 动作 |
|---|---|
| 选项 A 改 spec | 切独立 worktree `<repo>-wt-chore-spec-fix-task-<X.Y>` + `chore/spec-fix-task-<X.Y>` branch（R1.1）→ 改 task spec → 自 PR 自 merge → 回 task worktree rebase → **`git rm SPEC-DRIFT-task-<X.Y>.md` + commit** + 接力 |
| 选项 B 自决变通 | 在 SPEC-DRIFT.md 末尾追加"自决变通方案"段说明理由 + commit → **`git rm SPEC-DRIFT-task-<X.Y>.md` + commit**（变通理由已落 commit message 作审计） + 接力 |
| 选项 C 撤项 | 在 SPEC-DRIFT.md 末尾追加"撤项理由"段 + commit → **`git rm SPEC-DRIFT-task-<X.Y>.md` + commit**（撤项理由已落 commit message） + 按现有 spec 实施 |
| 选项 D 求用户 | AskUserQuestion 列三选项 + 业务影响 → 按用户裁决执行 A/B/C |

> ⚠️ **lifecycle 闭环（与 §8 BLOCKED / R7 NEEDS-DEP 同款）**：SPEC-DRIFT 文件是协调脚手架，主 Agent 裁决后**必须删除**，**禁止留在 master root**。审计链由：① SPEC-DRIFT commit / ② 主 Agent `chore/spec-fix-*` PR commit message / ③ 主 Agent `git rm` 的 commit message 共同构成。

---

## 9. 主 Agent + subagent 协作 + 多维评审诊断规范

> 本节定义本项目"实施 / 评审 / 修复 / 合入"四件事的角色 & 流程。
> 与 §1（worktree）/ §2（R1–R7 铁律）/ §3（Phase/Task workflow）/ §4（PR gate）/ §8（BLOCKED / SPEC-DRIFT）正交补强：那几节是"机制"，本节是"决策链 + 角色 + spawn 模板"。
> **本节 2026-05-23 由"多 Agent 协作"（team tier）改写为"主 Agent + subagent"（solo-autonomous tier）— 不再有外部 worker session**，详见 PR #50。

### 9.1 角色名册

| 角色 | 形态 | 何时存在 |
|---|---|---|
| **主 Agent** | 用户当前对话的 Agent（单一实例）— 全权实施 + 协调 + 决策 | 整个 session 常驻 |
| **subagent**（reviewer 维度）| 主 Agent 用平台 spawn 工具（Claude Code Agent tool `subagent_type: general-purpose` 或等价）派的 subagent | 仅 review / 调研期间临时存在，跑完销毁 |
| **subagent**（Explore 维度）| 同上，但用于跨多文件 codebase 调研 | 仅调研期间临时存在 |
| **autonomous 模式** | 平台提供的跨 turn 自动续跑机制（如 Claude Code `/goal`） | 主 Agent 调用，整 session 跨多 turn 直到条件满足 |

### 9.2 决策链

```
[subagent reviewer]  →  主 Agent  →  实施（主 Agent 自己 / 可 spawn subagent 辅助）
```

- subagent reviewer 评论 / PR review 结果**必经主 Agent 评判**（Blocker / Major 必 fix；Nit 看价值；reviewer 误读 → 主 Agent 反驳不 fix，不要"全 fix"）
- 合并决策**必经主 Agent**（R6 + §4 写死 — 不存在自审自合，因为 review 由 subagent 出具，主 Agent 是合入决策者，二者职责分离）

### 9.3 实施流程

**主 Agent 实施一个 task / chore PR 的标准动作**：

1. **规划**：读 task spec + 相关 ADR + 上游 spec；用 TaskCreate / TaskList 拆分（可选）
2. **建 worktree**：`git worktree add ../<repo>-wt-<scope> -b <branch> master` + `cd` 进 worktree（R1.1 强制）
3. **基线绿**：`bash tools/s2v-{install,typecheck,unit-test}.sh`
4. **实施**：RED → GREEN → REFACTOR 三段 commit（§2.5 节律）；可按需 spawn subagent 辅助（如审 read-only 模块、跑大范围 grep / glob 调研）
5. **§9 Verification**：跑三命令 + 回填 spec §10 Completion Notes + 推进 Status: In Progress → Done
6. **push + 开 PR**：`git push -u origin <branch>` + `gh pr create`
7. **spawn reviewer subagent**：用 Agent tool spawn `general-purpose` subagent 跑 §9.6 八维度
8. **CI 绿 + reviewer pass → merge**：主 Agent 回主 repo（HEAD 自动在 master）`gh pr merge --merge`
9. **清理**：`git worktree remove` + `git branch -d`

**autonomous 模式适用场景**：步骤 4-8 可在 autonomous（如 /goal）下连续跑直到 PR merged；条件写法见 §9.7。

**Task brief / subagent prompt 落盘约定**（可选 — 复杂任务建议、简单任务可省）：

- 路径：`_dispatch/sessions/<YYYY-MM-DD>/<seq>-<subagent-purpose>__<task>.md`（`_dispatch/` 在 `.git/info/exclude`，不入 git）
- 用途：① 主 Agent 自用 task brief（开工前梳理） ② spawn subagent 时的详细 prompt ③ 历史档案
- 落盘命名规范 + 反模式：见 `_dispatch/README.md`

### 9.4 Subagent spawn 模板

主 Agent 用平台 spawn 工具（Claude Code Agent tool / 其他平台等价）派 subagent 时，prompt 必须含：

```
[subagent 角色]  reviewer / Explore / 其他单一明确维度
[审查对象]      PR #N / 模块路径 / 调研问题
[工作目录]      项目根（read-only） — subagent 不进 worktree，不 checkout

【任务步骤】<具体步骤，引用 §9.6 八维度 / §9.5 硬约束>

【硬约束】见 §9.5

【输出格式】见 §9.6 / §9.7
```

精简实例见 `_dispatch/reviewer__per-PR.md`。

### 9.5 Subagent 硬约束（防 token 翻倍 + 决策链断裂）

`solo-autonomous` tier 的 subagent 是**只读临时调研 / 评审**用，不持有 worktree、不写代码、不开 PR。

主 Agent 派 subagent 时 prompt **必须含**：

```
━━ Subagent 硬约束 ━━
- 你【只评审 / 只调研】：read-only + 把结论 return 给主 Agent。
- 【不再 spawn】：**不得用 Agent / Task / 任何 subagent 工具委托工作**。subagent 再 spawn 会导致
  token 翻倍 + 信息二手转述损失 + 决策链断裂 — 所有读代码 / 跑验证 / 写结论都你直接做。
- 严禁任何写操作：edit / commit / push / merge / 改 spec / 改代码 / 进主 repo / 新建 worktree。
- 严禁 `gh pr merge` / `gh pr review --approve` / `--request-changes`（合并权属主 Agent）。
  PR 评论结论一律 `gh pr comment <N> --body-file <file>` 普通评论形式。
- 跑验证 / 试运行只在【临时克隆】里（`mktemp -d` + `gh repo clone`），绝不碰主工作树。
- 跑完按 prompt 末尾【输出格式】return 结果给主 Agent — Agent tool 自动回报，**不需要人工中转**。
- ✅ 例外（允许工具）：Glob / Grep / Read / WebFetch / WebSearch / Bash（只读命令） / TaskCreate /
  TaskList / TaskUpdate 等**只读工具 + 状态追踪工具**。
```

**子 agent 数量按任务情况**（主 Agent 决策）：
- 小 PR / 单模块改动 → 1 个 subagent 跑整套 §9.6 八维度
- 大 PR / 跨多模块改动 → 可分维度并行 spawn（如 1 个跑维度 1-4 + 1 个跑维度 5-8）；分维度时主 Agent 在每个 subagent prompt 里**明示该 subagent 只跑哪几个维度**避免重复 + 等所有 subagent 回报后汇总评判

### 9.6 多维评审诊断（reviewer subagent 评审 8 维度）

每条结论给 **文件:行 + 命中规则 + 改法**（一句话可执行建议）：

1. **SDD/BDD/TDD 契约**：每条 AC 是否真有对应测试且测试有效（非凑数 / 弱断言）；§7 追踪表 1:1；RED→GREEN 节律真实（RED commit 单独可复现红、非编译错）— 对齐 §2.5 commit 节律
2. **范围**：是否做了 Out-of-Scope 的事；是否实现了 spec 没写的字段 / 方法；过度工程
3. **真绿一致性**：subagent 实测结果与主 Agent §10 完成 Notes 自述一致（**不一致 = Blocker**）
4. **完成 Notes 合规**：task spec §10 schema 6 项齐 / 验证 key 1:1 / Status=Done / 追踪表全 Done / 无 `<placeholder>` 残留（对齐 `docs/s2v/standard.md` §8.3 + §10.5.1）
5. **依赖与合入**：业务 commit 只在 feat 分支（非 `master`）；未私改 lockfile（R7）
6. **早启动契约合规**（若适用）：仅只读消费冻结契约（如 coreadapter Contract v1 / ADR-008）；未私改 schema；需改 → STOP 写 SPEC-DRIFT（§8.5）
7. **安全基线**（对齐 PRD §Constraints + ADR-005 secure-by-default）：默认 localhost / 配置文件权限 / 默认 denylist 不可静默绕过 / secret 不入索引 + 日志
8. **代码质量**：正确性 / 边界 / 错误处理 / 并发 / 资源泄漏 / 可维护性；最小实现，不为重构而重构

### 9.7 Reviewer 评论输出格式

```
## Code Review — PR #<N> (task-<X.Y> <module>)
**结论**：✅ 可进合并 gate / 🟡 修复后再合 / ⛔ Blocker 必修
**独立验证**：
- install:    ✅ / ❌ <实测结果>
- typecheck:  ✅ / ❌ <实测结果>
- unit-test:  <N passed / M failed>（与主 Agent task spec §10 自述 <N>/<M> <一致 / 不一致 = Blocker>）

### 发现（按严重度）
[Blocker|Major|Minor|Nit] <文件:行> — <问题>；命中 <AC# / R# / §X>；**改法**：<一句话可执行>

### 符合项
（简述做对的关键 — 避免只挑错）

### 修复工单（按严重度排序，给主 Agent 决策修复）
- [ ] FIX-1 (Blocker) <文件:行> — <做什么> — <关联 AC>
- [ ] FIX-2 (Major) ...
- [ ] FIX-N (Nit) ...
```

### 9.8 修复 loop（review → fix → 再 review）

- 主 Agent 在**原 PR feat 分支 / worktree** 修（**不开新 PR**）
- rework 涉及 rebase → `git push --force-with-lease`（**不用** `--force`，防同分支被他人推过的 commit 被吞）
- spec Status 状态机 hygiene：rework 期间退回 `In Progress`，重跑验证全绿后再推 `Done`（对齐 standard.md §10.5.1）
- 主 Agent 决定是否需要二轮 review：复用同一 PR 评论流（重新 spawn reviewer subagent 跑增量审，不开新 PR）

### 9.9 依赖 / 漂移 / 卡住处理（与 §8 / R7 / §8.5 一致）

| 触发 | 主 Agent 处置 |
|---|---|
| 需新依赖（改 lockfile）| 选项 A 同 PR 直接改（适合简单 task）<br>选项 B 主 Agent 切独立 `chore/dep-*` worktree → 开 chore PR → merge → 回 task worktree rebase（适合复杂或跨 task 依赖） |
| spec 业务字段写错 | 走 §8.5 三选项（A 改 spec / B 给提示 / C 撤项）— 主 Agent 自己 spec 改也走独立 `chore/spec-fix-*` worktree |
| 卡住（环境 / 工具链 / 上游 task 未完成 / 等） | 看 §8 协议；可写 `BLOCKED-*.md` 留痕 + 切场景调研 / 等待 / 升级 |

**核心精神**：流程开销（chore PR / 独立 worktree / 状态机推进）是代码安全机制不是阻碍 — 出现"in-place 改一下省事"苗头必停 + 走规范路径。

### 9.10 Worktree / 隔离 / PR 合入（指向既有章节）

- 主 repo 仅主 Agent 在 §4 Gate 5 期间 merge — **R1 + R1.1** 已写死
- 每个 task / chore 独立 `git worktree`（`<repo>-wt-<scope>/`）— **§1 拓扑**
- 主 Agent 跑 phase smoke gate（spec 完成度 / 测试真绿 / 安全基线 / 业务契约一致性）+ merge — **§4 PR 合入流程** Gate 0-N
- subagent / 用户**都不 merge**（**R6** PR-only，merge 仅主 Agent）

---

## 参考（项目内自包含）

- S2V 完整规范：`docs/s2v/standard.md`（项目快照，由 `/s2v-init` 时复制）
- Tier 详细差异：`docs/s2v/standard.md` §4.5
- Tier 决策树：`docs/s2v/tier-decision-tree.md`
- 模板归档：`docs/s2v/templates-used/`（init 时实际使用的 adapter/agents 模板快照）

> 这些文件是 `/s2v-init` 时从全局 skill（步 0 `_s2v_skill_dir` resolver 解析路径；Claude Code 默认 `~/.claude/skills/s2v/`，其他 Agent 平台见 `docs/s2v/standard.md` §22）复制的快照，让协作者 / CI / 任何 Agent 平台即使没安装全局 skill 也能读到完整规范。
