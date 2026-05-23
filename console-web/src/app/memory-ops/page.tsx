// task-5.1 §3 — /memory-ops 是 task-1.5 placeholder 路径，本 task 升级为
// redirect 到新建的 /memory/ops-history（保持 URL 兼容；Sidebar 中暂保留
// MemoryOps 链接，命名上"治理操作历史"语义同 /memory/ops-history 一致）。
import { redirect } from "next/navigation";

export default function MemoryOpsPage() {
  redirect("/memory/ops-history");
}
