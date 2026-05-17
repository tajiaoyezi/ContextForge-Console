# BLOCKED — task-1.3

## 卡住的 AC
- AC3: BFF 经 `internal/coreadapter`（Mock）代理至少一条最小读路径，证明 `console-web → console-api → coreadapter → (Mock) Core` 空链路连通
- AC4: 后端为 Go + Gin；`go.mod` 位于 `console-api/`（非仓库根），与 adapter §Source areas 一致

## 已尝试方案
1. 执行用户指定前置闸 `git fetch origin && git log --oneline origin/master | grep -q "task-1.2"`：命中，说明 `origin/master` 里有 task-1.2 相关提交。
2. 检查 `origin/master` 文件树：`git ls-tree -r --name-only origin/master | rg '(^console-api/|coreadapter|go\.mod|go\.sum)'` 仅找到 spec/ADR/feature 文档，没有 `console-api/`、`go.mod`、`go.sum` 或 `internal/coreadapter` 实现。
3. 检查全部本地/远端历史与分支：`git log --oneline --all -- console-api` 无输出；`git branch -a --list '*1.2*' '*coreadapter*' '*task-1.2*'` 无输出。当前可见历史只有 task-1.2 Draft→Ready 的 spec 提交，没有 implementation merge。

## 当前假设
- task-1.2 仅完成了主 agent 审核派工前置（spec Draft→Ready），还没有把 coreadapter 实现合入 `origin/master`。
- task-1.3 的合法 RED 需要 import 已存在的 `console-api/internal/coreadapter` interface，并且需要共享 `console-api/go.mod`。缺少这两个上游产物时，如果在 1.3 分支补 stub 或新建 go.mod，会越界实现 task-1.2 / 违反 R7 共享依赖管理约束。

## 主 agent 决策需求
- 选项 A: 先完成并合并 task-1.2 implementation，使 `origin/master` 包含 `console-api/go.mod` 与 `console-api/internal/coreadapter` Contract v1 + Mock。
- 选项 B: 若 task-1.2 implementation 已在其他未合并分支，请先按 R6 合入 `master`，再通知本 worktree rebase。
- 选项 C: 如计划调整依赖顺序，请主 agent 修改 `docs/specs/tasks/task-1.3-console-api.md` 的依赖/§5 契约并走 PR 合入后重新派工。

## 当前测试 / 代码状态
- 红测试尚未写入。原因：缺少上游 `coreadapter` 和 `console-api/go.mod`，测试会变成“找不到包/模块”的编译失败，不是 S2V 允许的功能断言 RED。
- 实施代码尚未写入。原因：BFF 必须只经 `internal/coreadapter` 调 Core，当前主干没有该接口可导入。
