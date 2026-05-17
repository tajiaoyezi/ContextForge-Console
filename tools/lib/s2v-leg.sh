#!/usr/bin/env bash
# tools/lib/s2v-leg.sh — S2V 聚合脚本"模块腿"单一实现（task-1.1 REFACTOR）
#
# 把 s2v-install/typecheck/unit-test 中重复 6 份的"目录+配置存在性判定 / 跳过打印 /
# 子命令失败传播"语义收敛到一处（§8 风险：该语义实现错误会致后续 phase 基线绿误判
# greenfield —— 单点实现 + 由 tools/test/s2v-scripts.test.sh 统一覆盖，降低 drift 面）。
#
# s2v_leg <module_dir> <config_file> <label> <desc> <cmd...>
#   - <module_dir> 存在且 <config_file> 存在 → 打印 "[label] dir: desc" 后执行 <cmd...>，
#     返回其退出码（调用方累积到聚合 RC，实现"任一已执行子命令非零 → 脚本非零"）
#   - 否则 → 打印 "[label] dir: 已跳过 (skip ...)" 并返回 0（缺目录/配置不算失败）
s2v_leg() {
  local dir="$1" cfg="$2" label="$3" desc="$4"
  shift 4
  if [ -d "$dir" ] && [ -f "$cfg" ]; then
    echo "[$label] $dir: $desc"
    "$@"
    return $?
  fi
  echo "[$label] $dir: 已跳过 (skip — 无 $dir 或 $cfg)"
  return 0
}
