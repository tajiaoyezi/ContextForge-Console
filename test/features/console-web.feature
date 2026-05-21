# language: en
# Maps to:
#   - docs/specs/tasks/task-1.5-console-web.md

Feature: console-web
  In order to 可视化调试 ContextForge workspace 与系统状态
  As 开发者或 AI Agent 工程师
  I want Next.js 前端外壳（路由/布局/数据请求层），经 console-api BFF 取数，不直连 Core

  # ---
  # Maps to: docs/specs/tasks/task-1.5-console-web.md

  Scenario: SCEN-1.5.1 — 基础布局可打开（导航/路由渲染无错）
    Given 用户访问 console-web 根路径
    When 页面完成首屏渲染
    Then Sidebar 导航可见且包含 8 个页面入口
    And Header 标题栏渲染无错误
    And Main 内容区域渲染当前路由对应的页面组件

  Scenario: SCEN-1.5.2 — 经 TanStack Query 调 console-api 渲染数据，空链路连通
    Given console-web 数据层已配置 TanStack Query Client
    When 前端发起 health 查询请求
    Then api-client 将请求发送至 console-api BFF 地址（非 Core 直连）
    And 返回数据经 TanStack Query 缓存后渲染到页面

  Scenario: SCEN-1.5.3 — 前端栈为 Next.js/React/TS/Tailwind/shadcn，pnpm 管理
    Given console-web 目录存在 package.json
    Then 依赖列表包含 next、react、typescript、tailwindcss
    And 使用 pnpm 作为包管理器（存在 pnpm-lock.yaml）
    And 源码文件为 .tsx（TypeScript + JSX）

  Scenario: SCEN-1.5.4 — 前端不直连 Core，数据经 BFF
    Given 前端需要获取系统健康状态
    When api-client 构建请求 URL
    Then 目标地址为 console-api BFF（localhost:8080）
    And 请求不指向 Core gRPC/内部地址（如 localhost:50051）

  Scenario: SCEN-1.5.5 — 路由骨架预留 8 个页面入口位
    Given console-web 使用 Next.js app router
    Then app 目录下存在以下路由页面文件：
      | 路由路径        | 页面组件        |
      | /               | Dashboard       |
      | /workspaces     | Workspaces      |
      | /index-jobs     | Index Jobs      |
      | /search-lab     | Search Lab      |
      | /memory-ops     | MemoryOps       |
      | /eval-reports   | Eval Reports    |
      | /observability  | Observability   |
      | /settings       | Settings        |
    And Sidebar 导航链接与上述路由一一对应
