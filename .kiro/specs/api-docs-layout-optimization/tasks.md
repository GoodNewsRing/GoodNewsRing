# Implementation Plan: API 文档页面布局优化

## Overview

本实现计划将 API 文档页面布局优化功能分解为可执行的开发任务。按照组件开发 → 页面重构 → 样式优化 → 响应式适配的顺序实现，确保每个步骤都可独立验证。

## Tasks

- [x] 1. 创建 CodeBlock 代码块组件
  - [x] 1.1 创建 CodeBlock 组件基础结构
    - 创建 `GoodNewsRingWebPage/src/components/CodeBlock/CodeBlock.tsx`
    - 创建 `GoodNewsRingWebPage/src/components/CodeBlock/CodeBlock.css`
    - 创建 `GoodNewsRingWebPage/src/components/CodeBlock/index.ts`
    - 实现语法高亮（使用 Prism.js 或 highlight.js）
    - _Requirements: 3.1_
  - [x] 1.2 实现代码块功能特性
    - 添加行号显示功能
    - 添加语言标签显示
    - 实现复制按钮和复制功能
    - 支持水平滚动（代码不换行）
    - _Requirements: 3.2, 3.3, 3.4, 3.5_
  - [ ]* 1.3 编写代码块复制属性测试
    - **Property 1: 代码块复制功能正确性**
    - **Validates: Requirements 3.3**

- [x] 2. 创建 TokenManager 组件
  - [x] 2.1 创建 TokenManager 组件基础结构
    - 创建 `GoodNewsRingWebPage/src/components/TokenManager/TokenManager.tsx`
    - 创建 `GoodNewsRingWebPage/src/components/TokenManager/TokenManager.css`
    - 创建 `GoodNewsRingWebPage/src/components/TokenManager/index.ts`
    - _Requirements: 4.1_
  - [x] 2.2 实现 Token 显示/隐藏功能
    - 默认显示掩码形式
    - 点击切换显示/隐藏状态
    - 实现一键复制功能
    - _Requirements: 4.1, 4.2, 4.3_
  - [x] 2.3 实现 Token 重新生成功能
    - 添加重新生成按钮
    - 显示确认对话框并说明影响
    - _Requirements: 4.4_
  - [ ]* 2.4 编写 Token 状态切换属性测试
    - **Property 2: Token 显示/隐藏状态切换**
    - **Validates: Requirements 4.2**

- [x] 3. Checkpoint - 确保基础组件正常
  - 确保所有测试通过，如有问题请询问用户

- [x] 4. 创建 NavigationSidebar 侧边导航组件
  - [x] 4.1 创建 NavigationSidebar 组件
    - 创建 `GoodNewsRingWebPage/src/components/NavigationSidebar/NavigationSidebar.tsx`
    - 创建 `GoodNewsRingWebPage/src/components/NavigationSidebar/NavigationSidebar.css`
    - 创建 `GoodNewsRingWebPage/src/components/NavigationSidebar/index.ts`
    - 使用 Ant Design Menu 组件
    - _Requirements: 2.1_
  - [x] 4.2 实现导航功能
    - 支持层级目录结构
    - 支持展开/折叠子级导航项
    - 点击导航项平滑滚动到对应内容
    - _Requirements: 2.1, 2.2, 2.4_
  - [x] 4.3 实现滚动高亮功能
    - 监听页面滚动事件
    - 高亮当前可见章节的导航项
    - _Requirements: 2.3_

- [x] 5. 创建 DocTabs 文档标签页组件
  - [x] 5.1 创建 DocTabs 组件
    - 创建 `GoodNewsRingWebPage/src/components/DocTabs/DocTabs.tsx`
    - 创建 `GoodNewsRingWebPage/src/components/DocTabs/DocTabs.css`
    - 创建 `GoodNewsRingWebPage/src/components/DocTabs/index.ts`
    - _Requirements: 5.1_
  - [x] 5.2 实现标签页状态管理
    - 从 URL hash 读取初始标签
    - 切换时更新 URL hash
    - 保存到 localStorage
    - 添加平滑过渡动画
    - _Requirements: 5.1, 5.2, 5.3_
  - [x] 5.3 添加语言图标
    - 在标签项上显示对应编程语言的图标
    - _Requirements: 5.4_
  - [ ]* 5.4 编写标签页状态持久化属性测试
    - **Property 3: 标签页状态持久化与 URL 同步**
    - **Validates: Requirements 5.2, 5.3**

- [x] 6. Checkpoint - 确保导航和标签组件正常
  - 确保所有测试通过，如有问题请询问用户

- [x] 7. 重构 ApiDocs 页面布局
  - [x] 7.1 实现双栏布局结构
    - 修改 `GoodNewsRingWebPage/src/pages/ApiDocs.tsx`
    - 采用左侧导航 + 右侧内容的双栏布局
    - 侧边导航使用 sticky 定位
    - _Requirements: 1.1, 1.3_
  - [x] 7.2 集成新组件
    - 集成 NavigationSidebar 组件
    - 集成 TokenManager 组件
    - 集成 DocTabs 组件
    - 集成 CodeBlock 组件
    - _Requirements: 1.1, 2.1, 3.1, 4.1, 5.1_
  - [x] 7.3 优化内容区域留白
    - 调整内容区域的 padding 和 margin
    - 提升可读性
    - _Requirements: 1.4_

- [x] 8. 实现 HTTP 方法颜色标识
  - [x] 8.1 创建 HTTP 方法颜色映射
    - 定义 GET/POST/PUT/DELETE/PATCH 的颜色
    - 创建 HttpMethodTag 组件
    - _Requirements: 7.2_
  - [ ]* 8.2 编写 HTTP 方法颜色属性测试
    - **Property 4: HTTP 方法颜色区分**
    - **Validates: Requirements 7.2**

- [x] 9. 实现主题适配
  - [x] 9.1 添加深色/浅色主题支持
    - 代码块支持主题切换
    - 页面整体配色跟随系统主题
    - _Requirements: 7.4_
  - [ ]* 9.2 编写主题切换属性测试
    - **Property 5: 主题切换响应**
    - **Validates: Requirements 7.4**

- [x] 10. Checkpoint - 确保页面重构完成
  - 确保所有测试通过，如有问题请询问用户

- [x] 11. 实现响应式设计
  - [x] 11.1 实现响应式布局切换
    - 页面宽度 < 992px 时切换为单栏布局
    - 隐藏侧边导航
    - _Requirements: 1.2_
  - [x] 11.2 优化移动端显示
    - 页面宽度 < 768px 时调整字体大小和间距
    - 页面宽度 < 576px 时代码块使用更小字体
    - _Requirements: 6.1, 6.2_
  - [x] 11.3 添加移动端底部导航
    - 创建 MobileNavigation 组件
    - 固定在页面底部
    - _Requirements: 6.3_

- [x] 12. 添加国际化支持
  - [x] 12.1 更新 i18n 翻译文件
    - 更新 `GoodNewsRingWebPage/src/i18n/locales/zh-CN.json`
    - 更新 `GoodNewsRingWebPage/src/i18n/locales/en-US.json`
    - 添加 API 文档页面相关翻译键
    - _Requirements: All_

- [x] 13. Final Checkpoint - 最终验证
  - 确保所有测试通过
  - 验证前端构建成功 (`npm run build`)
  - 如有问题请询问用户

## Notes

- 标记 `*` 的任务为可选的属性测试任务
- 每个 Checkpoint 用于验证阶段性功能完整性
- 属性测试使用 fast-check 库
- 所有新组件需要支持 i18n
- 代码块语法高亮推荐使用 Prism.js
