# Implementation Plan: Dashboard Theme Enhancement

## Overview

本实现计划将大屏监控主题系统增强功能分解为可执行的开发任务。采用增量开发方式，确保每个任务都能独立验证。

## Tasks

- [x] 1. 扩展主题数据结构和添加新主题
  - [x] 1.1 扩展 ThemeConfig 接口添加 category 字段
    - 在 ThemeContext.tsx 中添加 ThemeCategory 类型定义
    - 更新 ThemeConfig 接口包含 category 属性
    - _Requirements: 1.1_

  - [x] 1.2 为现有主题添加分类标签
    - 为 16 个现有主题分配分类：tech, nature, minimal, vibrant
    - _Requirements: 1.1_

  - [x] 1.3 添加 8 个新主题配置
    - 添加冰川蓝 (glacier-blue) 主题 - nature 分类
    - 添加日落橙 (sunset-orange) 主题 - nature 分类
    - 添加薰衣草紫 (lavender-purple) 主题 - nature 分类
    - 添加海洋深蓝 (ocean-deep) 主题 - nature 分类
    - 添加金属银 (metallic-silver) 主题 - minimal 分类
    - 添加玫瑰金 (rose-gold) 主题 - vibrant 分类
    - 添加极夜黑 (polar-night) 主题 - minimal 分类
    - 添加晨曦白 (dawn-white) 主题 - minimal 分类
    - _Requirements: 4.1, 4.2, 4.3_

  - [x]* 1.4 编写主题结构验证属性测试
    - **Property 1: Theme Structure Validity**
    - **Validates: Requirements 1.1, 4.3**

- [x] 2. 实现主题分类过滤功能
  - [x] 2.1 扩展 ThemeContext 添加分类状态管理
    - 添加 selectedCategory 状态
    - 添加 setSelectedCategory 方法
    - 添加 getFilteredThemes 方法
    - _Requirements: 1.2, 1.4_

  - [x] 2.2 创建分类标签组件
    - 创建 CategoryTabs 组件显示分类选项
    - 支持 "全部" 和 4 个分类标签
    - _Requirements: 1.3_

  - [x] 2.3 更新 ThemeSelector 集成分类过滤
    - 在 ThemeSelector 中添加 CategoryTabs
    - 根据选中分类过滤显示主题
    - _Requirements: 1.2, 1.4_

  - [x]* 2.4 编写分类过滤属性测试
    - **Property 2: Category Filter Correctness**
    - **Validates: Requirements 1.4**

- [x] 3. 实现主题搜索功能
  - [x] 3.1 扩展 ThemeContext 添加搜索状态
    - 添加 searchQuery 状态
    - 添加 setSearchQuery 方法
    - 更新 getFilteredThemes 支持搜索过滤
    - _Requirements: 6.1, 6.2, 6.3_

  - [x] 3.2 创建搜索输入组件
    - 在 ThemeSelector 顶部添加搜索框
    - 实现实时搜索过滤
    - 显示无结果提示
    - _Requirements: 6.1, 6.4_

  - [x]* 3.3 编写搜索过滤属性测试
    - **Property 10: Search Filter Correctness**
    - **Validates: Requirements 6.2, 6.3**

- [x] 4. Checkpoint - 确保分类和搜索功能正常
  - 确保所有测试通过，如有问题请询问用户

- [x] 5. 实现主题预览功能
  - [x] 5.1 扩展 ThemeContext 添加预览状态管理
    - 添加 previewTheme 状态
    - 添加 isPreviewMode 状态
    - 添加 startPreview, confirmPreview, cancelPreview 方法
    - _Requirements: 2.3, 2.5_

  - [x] 5.2 创建 PreviewBar 组件
    - 显示当前预览主题名称
    - 提供 "应用" 和 "取消" 按钮
    - 固定在页面底部显示
    - _Requirements: 2.4_

  - [x] 5.3 更新 ThemeSelector 添加预览按钮
    - 在主题卡片上添加 "预览" 按钮
    - 点击后进入预览模式
    - _Requirements: 2.3_

  - [x] 5.4 更新 ProductDashboard 集成预览功能
    - 在预览模式下显示 PreviewBar
    - 应用预览主题样式
    - _Requirements: 2.3, 2.4_

  - [x]* 5.5 编写预览模式属性测试
    - **Property 3: Preview Mode State Isolation**
    - **Property 4: Preview Cancel Reversion**
    - **Validates: Requirements 2.3, 2.5**

- [x] 6. 实现主题收藏功能
  - [x] 6.1 扩展 ThemeContext 添加收藏状态管理
    - 添加 favorites 状态数组
    - 添加 toggleFavorite 方法
    - 从用户设置加载收藏列表
    - _Requirements: 5.1, 5.3_

  - [x] 6.2 更新后端 API 支持收藏字段
    - 在 ProductDashboardUserSettings 模型添加 favorite_themes 字段
    - 更新 API 端点支持收藏数据
    - _Requirements: 5.4_

  - [x] 6.3 更新 ThemeSelector 显示收藏区域
    - 在顶部显示收藏主题区域
    - 在主题卡片上添加收藏图标
    - _Requirements: 5.2_

  - [x]* 6.4 编写收藏功能属性测试
    - **Property 8: Favorites Toggle Correctness**
    - **Property 9: Favorites Persistence Round-Trip**
    - **Validates: Requirements 5.1, 5.3, 5.4**

- [x] 7. Checkpoint - 确保预览和收藏功能正常
  - 确保所有测试通过，如有问题请询问用户

- [x] 8. 优化主题配色和动画
  - [x] 8.1 实现颜色对比度验证工具函数
    - 创建 calculateContrastRatio 函数
    - 创建 calculateColorDifference 函数 (Delta E)
    - _Requirements: 3.2, 3.3_

  - [x] 8.2 验证并优化所有主题配色
    - 确保文字与背景对比度 >= 4.5:1
    - 确保增减状态颜色差异 >= 30 Delta E
    - _Requirements: 3.2, 3.3_

  - [x] 8.3 添加主题切换过渡动画
    - 在 ProductDashboard.css 添加过渡动画
    - 默认动画时长 300ms
    - _Requirements: 7.1, 7.2, 7.3_

  - [x]* 8.4 编写颜色合规性属性测试
    - **Property 5: WCAG Contrast Compliance**
    - **Property 6: Status Color Distinction**
    - **Property 7: Theme Visual Distinctness**
    - **Validates: Requirements 3.2, 3.3, 4.4**

- [x] 9. 响应式适配优化
  - [x] 9.1 优化 ThemeSelector 移动端布局
    - 添加响应式断点样式
    - 移动端使用紧凑布局
    - _Requirements: 8.2_

  - [x] 9.2 优化主题卡片响应式显示
    - 调整不同屏幕尺寸下的卡片大小
    - 确保触摸友好的交互区域
    - _Requirements: 8.1, 8.3_

- [x] 10. 国际化支持
  - [x] 10.1 添加主题相关翻译文本
    - 在 zh-CN.json 添加主题名称和描述
    - 在 en-US.json 添加对应英文翻译
    - _Requirements: 1.2, 1.3_

- [x] 11. Final Checkpoint - 完整功能验证
  - 确保所有测试通过
  - 验证所有主题在不同设备上显示正常
  - 如有问题请询问用户

## Notes

- 标记 `*` 的任务为可选测试任务，可跳过以加快 MVP 开发
- 每个任务都引用了具体的需求以确保可追溯性
- Checkpoint 任务用于阶段性验证
- 属性测试使用 fast-check 库实现
