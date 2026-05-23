// Package eval task-6.1 §5.3 Comparison — 跨 N runs metric delta + case-level diff。
//
// AC5：BuildComparison 给定 N runs (runs[0] = baseline) → 算 metrics diff + case
// diff（pass→fail regression / fail→pass fix / 同 status stable）。
package eval

import (
	"sort"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
)

// MetricChange 单 metric 跨 run delta（AC5）。
type MetricChange struct {
	Metric string    `json:"metric"`  // "recall@10" / "precision" / ...
	Values []float64 `json:"values"`  // 长度等于 runIDs 长度
	Delta  []float64 `json:"delta"`   // 长度 len(Values)-1；Values[i+1] - Values[0]（vs baseline）
}

// CaseDiff 单 case 跨 run 状态变化（AC5）。
type CaseDiff struct {
	CaseID   string   `json:"case_id"`
	Query    string   `json:"query"`
	Statuses []string `json:"statuses"` // "passed" / "failed" / "missing"
	Kind     string   `json:"kind"`     // "regression" / "fix" / "stable"
}

// Comparison 比较结果。
type Comparison struct {
	RunIDs        []string       `json:"run_ids"`
	MetricChanges []MetricChange `json:"metric_changes"`
	Regressions   []CaseDiff     `json:"regressions"`
	Fixes         []CaseDiff     `json:"fixes"`
	StableCount   int            `json:"stable_count"`
}

// BuildComparison 给定 N runs 算 Comparison。
//   - case_id 用作 matching key；缺失某 run → "missing"
//   - metric key 用作 matching key；缺失某 run → 跳过 delta 计算（保留 Values 对应位置为 NaN？
//     用 0 + 长度不一致风险）— 简化：metric 在所有 run 中都存在才进 MetricChanges
func BuildComparison(runs []contractv1.EvalRun) Comparison {
	cmp := Comparison{
		RunIDs:        make([]string, 0, len(runs)),
		MetricChanges: []MetricChange{},
		Regressions:   []CaseDiff{},
		Fixes:         []CaseDiff{},
	}
	if len(runs) == 0 {
		return cmp
	}
	for _, r := range runs {
		cmp.RunIDs = append(cmp.RunIDs, r.EvalRunID)
	}

	// metric changes — 只对 baseline 中存在 + 所有 run 中都存在的 metric 出 diff
	baselineMetrics := runs[0].Metrics
	if baselineMetrics != nil {
		metricKeys := make([]string, 0, len(baselineMetrics))
		for k := range baselineMetrics {
			metricKeys = append(metricKeys, k)
		}
		sort.Strings(metricKeys)
		for _, k := range metricKeys {
			values := make([]float64, len(runs))
			present := true
			for i, r := range runs {
				v, ok := r.Metrics[k]
				if !ok {
					present = false
					break
				}
				values[i] = v
			}
			if !present {
				continue
			}
			delta := make([]float64, len(values)-1)
			for i := 1; i < len(values); i++ {
				delta[i-1] = values[i] - values[0]
			}
			cmp.MetricChanges = append(cmp.MetricChanges, MetricChange{
				Metric: k, Values: values, Delta: delta,
			})
		}
	}

	// case diffs — 收集所有 case_id 并集，逐个跨 run 看 status
	allCases := make(map[string]contractv1.CaseResult)
	for _, r := range runs {
		for _, c := range r.CaseResults {
			if _, ok := allCases[c.CaseID]; !ok {
				allCases[c.CaseID] = c
			}
		}
	}
	caseIDs := make([]string, 0, len(allCases))
	for k := range allCases {
		caseIDs = append(caseIDs, k)
	}
	sort.Strings(caseIDs)

	for _, caseID := range caseIDs {
		statuses := make([]string, len(runs))
		for i, r := range runs {
			st := "missing"
			for _, c := range r.CaseResults {
				if c.CaseID == caseID {
					if c.Passed {
						st = "passed"
					} else {
						st = "failed"
					}
					break
				}
			}
			statuses[i] = st
		}
		// baseline vs latest run（最后一个 run）— 判 kind
		first := statuses[0]
		last := statuses[len(statuses)-1]
		var kind string
		switch {
		case first == "passed" && last == "failed":
			kind = "regression"
		case first == "failed" && last == "passed":
			kind = "fix"
		default:
			kind = "stable"
		}
		diff := CaseDiff{
			CaseID:   caseID,
			Query:    allCases[caseID].Query,
			Statuses: statuses,
			Kind:     kind,
		}
		switch kind {
		case "regression":
			cmp.Regressions = append(cmp.Regressions, diff)
		case "fix":
			cmp.Fixes = append(cmp.Fixes, diff)
		default:
			cmp.StableCount++
		}
	}
	return cmp
}

// ListFailedCases 提取 run 的 case_results 中 passed=false 项。
func ListFailedCases(run contractv1.EvalRun) []contractv1.CaseResult {
	out := make([]contractv1.CaseResult, 0)
	for _, c := range run.CaseResults {
		if !c.Passed {
			out = append(out, c)
		}
	}
	return out
}
