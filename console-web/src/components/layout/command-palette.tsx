// 全局命令面板：⌘K / Ctrl+K 触发 → cmdk dialog
//   - 导航组：8 个 NAV_ITEMS 路由跳转（与 Sidebar 同步）
//   - 主题组：浅色 / 深色 / 跟随系统 切换
//   - cmdk Command.Item keywords prop 注入中英文 + 缩写别名（"ws" 找工作区
//     "evl" 找评测报告 "obs" 找可观测性等；cmdk 内置 command-score 算法 fuzzy match）
// 高级扩展（工作区 / 任务 / 记忆 ID 搜索 + 后端接 listWorkspaces）留下游 PR。
"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { useTheme } from "next-themes";
import { Command } from "cmdk";
import * as Dialog from "@radix-ui/react-dialog";
import * as VisuallyHidden from "@radix-ui/react-visually-hidden";
import { Moon, Search, Sun, Monitor } from "lucide-react";

import { NAV_ITEMS } from "./nav";

interface CommandPaletteProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function CommandPalette({ open, onOpenChange }: CommandPaletteProps) {
  const router = useRouter();
  const { setTheme } = useTheme();
  const [search, setSearch] = useState("");

  // 关闭后清空搜索（再次打开是干净状态）
  useEffect(() => {
    if (!open) setSearch("");
  }, [open]);

  function runThenClose(fn: () => void) {
    fn();
    onOpenChange(false);
  }

  return (
    <Command.Dialog
      open={open}
      onOpenChange={onOpenChange}
      label="命令面板"
      className="fixed inset-0 z-50 flex items-start justify-center bg-black/60 backdrop-blur-sm pt-[18vh]"
      data-testid="command-palette"
    >
      {/* a11y: Radix Dialog 要求 DialogTitle + DialogDescription；视觉隐藏但 SR 朗读 */}
      <VisuallyHidden.Root>
        <Dialog.Title>命令面板</Dialog.Title>
        <Dialog.Description>
          搜索并跳转到页面、切换主题；上下键移动、Enter 选中、Esc 关闭
        </Dialog.Description>
      </VisuallyHidden.Root>
      <div
        className="w-full max-w-xl overflow-hidden rounded-[var(--radius-md)] border border-[var(--line-1)] bg-[var(--bg-1)] text-[var(--fg-1)] shadow-[var(--shadow-overlay)]"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center gap-2 border-b border-[var(--line-1)] px-3.5">
          <Search size={14} className="shrink-0 text-[var(--fg-3)]" />
          <Command.Input
            value={search}
            onValueChange={setSearch}
            placeholder="搜索命令、页面、设置…"
            className="h-11 flex-1 bg-transparent text-[13px] text-[var(--fg-1)] placeholder:text-[var(--fg-4)] focus:outline-none"
          />
          <kbd className="mono rounded-[var(--radius-sm)] border border-[var(--line-1)] bg-[var(--bg-2)] px-1.5 py-px text-[10px] text-[var(--fg-4)]">
            esc
          </kbd>
        </div>

        <Command.List className="max-h-[60vh] overflow-y-auto p-1.5">
          <Command.Empty className="px-3 py-6 text-center text-[12px] text-[var(--fg-4)]">
            未找到匹配项
          </Command.Empty>

          <Command.Group
            heading="导航"
            className="text-[10px] font-semibold uppercase tracking-wider text-[var(--fg-4)] [&_[cmdk-group-heading]]:px-2 [&_[cmdk-group-heading]]:py-1.5"
          >
            {NAV_ITEMS.map((item) => {
              const Icon = item.icon;
              return (
                <Command.Item
                  key={item.href}
                  value={item.label}
                  keywords={item.keywords}
                  onSelect={() => runThenClose(() => router.push(item.href))}
                  className="flex cursor-pointer items-center gap-2.5 rounded-[var(--radius)] px-2 py-1.5 text-[13px] text-[var(--fg-2)] aria-selected:bg-[var(--bg-2)] aria-selected:text-[var(--fg-1)]"
                >
                  <Icon size={14} className="shrink-0 text-[var(--fg-3)]" />
                  <span className="flex-1">{item.label}</span>
                  <span className="mono text-[10px] text-[var(--fg-4)]">{item.href}</span>
                  <kbd className="mono rounded-[var(--radius-sm)] border border-[var(--line-1)] bg-[var(--bg-2)] px-1.5 text-[10px] text-[var(--fg-4)]">
                    {item.kbd}
                  </kbd>
                </Command.Item>
              );
            })}
          </Command.Group>

          <Command.Group
            heading="主题"
            className="text-[10px] font-semibold uppercase tracking-wider text-[var(--fg-4)] [&_[cmdk-group-heading]]:px-2 [&_[cmdk-group-heading]]:py-1.5"
          >
            <Command.Item
              value="切换为深色主题"
              keywords={["dark", "theme", "夜间", "暗", "night"]}
              onSelect={() => runThenClose(() => setTheme("dark"))}
              className="flex cursor-pointer items-center gap-2.5 rounded-[var(--radius)] px-2 py-1.5 text-[13px] text-[var(--fg-2)] aria-selected:bg-[var(--bg-2)] aria-selected:text-[var(--fg-1)]"
            >
              <Moon size={14} className="shrink-0 text-[var(--fg-3)]" />
              <span>切换为深色主题</span>
            </Command.Item>
            <Command.Item
              value="切换为浅色主题"
              keywords={["light", "theme", "白天", "亮", "day"]}
              onSelect={() => runThenClose(() => setTheme("light"))}
              className="flex cursor-pointer items-center gap-2.5 rounded-[var(--radius)] px-2 py-1.5 text-[13px] text-[var(--fg-2)] aria-selected:bg-[var(--bg-2)] aria-selected:text-[var(--fg-1)]"
            >
              <Sun size={14} className="shrink-0 text-[var(--fg-3)]" />
              <span>切换为浅色主题</span>
            </Command.Item>
            <Command.Item
              value="跟随系统主题"
              keywords={["system", "auto", "theme", "自动", "默认"]}
              onSelect={() => runThenClose(() => setTheme("system"))}
              className="flex cursor-pointer items-center gap-2.5 rounded-[var(--radius)] px-2 py-1.5 text-[13px] text-[var(--fg-2)] aria-selected:bg-[var(--bg-2)] aria-selected:text-[var(--fg-1)]"
            >
              <Monitor size={14} className="shrink-0 text-[var(--fg-3)]" />
              <span>跟随系统主题</span>
            </Command.Item>
          </Command.Group>
        </Command.List>

        <div className="flex items-center gap-3 border-t border-[var(--line-1)] bg-[var(--bg-0)] px-3.5 py-2 text-[10px] text-[var(--fg-4)]">
          <span className="mono">↑↓ 移动</span>
          <span className="mono">↩ 选中</span>
          <span className="mono">esc 关闭</span>
        </div>
      </div>
    </Command.Dialog>
  );
}

/** 全局 ⌘K / Ctrl+K 键盘 hook —— 在 layout 顶层使用一次即可，自动监听 window keydown */
export function useCmdKShortcut(setOpen: (open: boolean) => void) {
  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        setOpen(true);
      }
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [setOpen]);
}
