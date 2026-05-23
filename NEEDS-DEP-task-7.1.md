# NEEDS-DEP — task-7.1 coreadapter

**触发**：task-7.1 §5.2 Imports / §3 Scope 引入 gRPC adapter，新增 Go 后端 runtime 第三方依赖。
**状态**：✅ owner 批准（2026-05-23 / chore/draft-spec-batch PR #51）
**生命周期**：本文件由 task-7.1 worker 实施完工后 git rm（R7 协议 / §8.5 闭环规范）。

## 新增依赖

| 包名 | 版本范围 | 类型 | 装到哪 |
|---|---|---|---|
| `google.golang.org/grpc` | `v1.6x.x` (最新 stable) | runtime dep | `console-api/go.mod` |
| `google.golang.org/protobuf` | `v1.3x.x` (最新 stable) | runtime dep | `console-api/go.mod` |

可选 build-time 工具（不进 binary）：
- `buf` / `protoc-gen-go` / `protoc-gen-go-grpc` — protobuf 编译期工具链；worker 可在 `tools/` 下挂手写 `.pb.go`（v1.0 简单接口）或引 buf；本 NEEDS-DEP **不**预批准 buf，worker 实施时若需引 buf 须另起 NEEDS-DEP-task-7.1-buf.md。

## 用途

task-7.1 §3 In Scope 明示：v1.0 必须实现真实 **HTTP Adapter + gRPC Adapter + Mock Adapter** 三种（CLI Adapter 留 v1.x）；其中 gRPC Adapter 实现 `CoreAdapter` interface 全部 20+ 方法。

具体用法（task-7.1 §5.3）：

```go
// console-api/internal/coreadapter/grpc_adapter.go
import (
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials"  // mTLS 留 v1.x 但 interface 占位

    corev1pb "<module-path>/console-api/internal/coreadapter/proto/core_v1"  // 本 task 新建
)

type GRPCAdapter struct {
    conn   *grpc.ClientConn
    client corev1pb.CoreServiceClient
    auth   authInjector
}

func NewGRPCAdapter(cfg *Config) (*GRPCAdapter, error) {
    dialOpts := []grpc.DialOption{...}  // 按 cfg.AuthMode 选 token / trusted-network
    conn, err := grpc.Dial(cfg.GRPCAddr, dialOpts...)
    if err != nil { return nil, err }
    return &GRPCAdapter{conn: conn, client: corev1pb.NewCoreServiceClient(conn)}, nil
}
```

## ADR 一致性论证

- **D8 (ADR-008 Contract v1 + adapters)** 明示锁定 "v1.0 至少支持 HTTP/gRPC/CLI/Mock 四 Adapter 形态"；gRPC Adapter 是 D8 兑现的核心交付物
  - 注：task-7.1 §3 Out-of-Scope 把 CLI Adapter 实施推 v1.x（PRD "至少"语义弱化为 v1.0 实现 3/4，CLI 留接口位），符合 §8.5 SPEC-DRIFT 选项 B in-place 变通；本 NEEDS-DEP 不影响该决策
- **D2 (ADR-002 前端 Go 栈)** "Core 是 Go+Rust，后端用 Go 与 Core 同栈" 与 gRPC 一致（gRPC + Go 是 Core 通信的工业标准之一）
- **D1 (ADR-001 coreadapter 单一边界)** 不受影响：本依赖仅在 `internal/coreadapter/grpc_adapter.go` 文件作 transport 实现，不暴露给 feature 模块；feature 经 `CoreAdapter` interface 调（D1 边界不变）

## 拒绝候选

| 候选 | 拒绝理由 |
|---|---|
| 跳过 gRPC，仅 HTTP Adapter | 违反 D8 锁定四 adapter 形态；缩减 v1.0 与 Core HTTP/gRPC dual-mode 设计原意；不可接受 |
| `connectrpc.com/connect` | 较新，maintainer 信任度 / 生态成熟度尚不如 Google 官方 grpc-go；v1.x 可换 |
| 第三方轻量 gRPC client（如 `grpcfusion`） | 维护风险高；Core 端可能基于 Google 官方 grpc-go 实现 server side，client 端选官方更兼容 |

## owner approve audit（2026-05-23）

owner = `tajiaoyezi`，在 chore/draft-spec-batch PR #51 内审阅本 NEEDS-DEP + task-7.1 spec §3/§5.3 全部内容后批准。

理由：
1. D8 兑现刚性需求（v1.0 必须 HTTP + gRPC 双 mode）
2. Go grpc 是工业标准 + Core 同栈
3. 经 D1 single-boundary 隔离，不污染 feature 模块
4. 包体积 + 编译时间可接受（grpc + protobuf 总约 ~3MB）

worker 实施 task-7.1 时：
1. 直接 `cd console-api && go get google.golang.org/grpc google.golang.org/protobuf`
2. 创建 `console-api/internal/coreadapter/proto/core_v1.proto`（消息类型对齐 contractv1 struct）
3. 用手写 `.pb.go` v1.0（不引 buf；avoid build-time tool dep）；如发现手写不可行，再起 NEEDS-DEP-task-7.1-buf.md
4. 在本 NEEDS-DEP 末尾追加 "Implemented: <commit-hash>" 行后 git rm 闭环本文件
