# Implementation Plan: Theme Advanced Features

## Overview

本实现计划将主题系统高级功能分解为可执行的开发任务。实现顺序按照功能依赖关系和用户价值排序，优先实现核心功能（自定义主题、导入导出），然后是增强功能（调度、特效、统计、推荐）。

## Tasks

- [x] 1. 扩展数据模型和验证逻辑
  - [x] 1.1 扩展 ThemeConfig 接口，添加 isCustom、basedOn、createdAt、effects 字段
    - 修改 `GoodNewsRingWebPage/src/contexts/ThemeContext.tsx`
    - 添加 ThemeEffects 接口定义
    - _Requirements: 1.5, 5.4_
  - [x] 1.2 创建主题验证工具函数
    - 创建 `GoodNewsRingWebPage/src/utils/themeValidation.ts`
    - 实现 validateThemeConfig、validateColor、validateThemeName 函数
    - _Requirements: 1.4, 1.7, 3.4_
  - [-]* 1.3 编写主题验证属性测试
    - **Property 1: Theme Validation Correctness**
    - **Validates: Requirements 1.4, 1.7**

- [x] 2. 实现自定义主题创建功能
  - [x] 2.1 扩展 ThemeContext 添加自定义主题管理
    - 添加 customThemes 状态
    - 实现 createCustomTheme、updateCustomTheme、deleteCustomTheme 函数
    - 实现 localStorage 持久化
    - _Requirements: 1.5_
  - [x] 2.2 创建 ThemeEditor 组件
    - 创建 `GoodNewsRingWebPage/src/components/ThemeEditor/ThemeEditor.tsx`
    - 创建 `GoodNewsRingWebPage/src/components/ThemeEditor/ThemeEditor.css`
    - 实现颜色选择器、实时预览、保存/取消按钮
    - _Requirements: 1.1, 1.2, 1.3, 1.6_
  - [x] 2.3 实现主题克隆功能
    - 在 ThemeContext 中添加 cloneTheme 函数
    - 在 ThemeSelector 中添加克隆按钮
    - _Requirements: 2.1, 2.2, 2.3, 2.4_
  - [x]* 2.4 编写自定义主题持久化属性测试
    - **Property 2: Custom Theme Persistence Round-Trip**
    - **Validates: Requirements 1.5**
  - [x]* 2.5 编写主题克隆属性测试
    - **Property 3: Theme Clone Preservation**
    - **Validates: Requirements 2.2, 2.3**

- [x] 3. Checkpoint - 确保自定义主题功能正常
  - 确保所有测试通过，如有问题请询问用户

- [x] 4. 实现主题导入导出功能
  - [x] 4.1 创建导入导出工具函数
    - 创建 `GoodNewsRingWebPage/src/utils/themeExportImport.ts`
    - 实现 exportTheme、importTheme、validateImportedTheme 函数
    - _Requirements: 3.2, 3.4_
  - [x] 4.2 在 ThemeSelector 中添加导入导出 UI
    - 添加导出按钮到每个主题卡片
    - 添加导入按钮和文件选择器
    - 显示导入错误信息
    - _Requirements: 3.1, 3.3, 3.5, 3.6_
  - [x]* 4.3 编写导入导出属性测试
    - **Property 4: Theme Export/Import Round-Trip**
    - **Validates: Requirements 3.2, 3.4, 3.5, 3.6**

- [x] 5. 实现主题定时切换功能
  - [x] 5.1 创建 ThemeSchedule 数据模型和管理逻辑
    - 在 ThemeContext 中添加 schedules 状态
    - 实现 createSchedule、updateSchedule、deleteSchedule 函数
    - 实现 getActiveSchedule 调度解析逻辑
    - _Requirements: 4.1, 4.5_
  - [x] 5.2 创建 ThemeScheduler 组件
    - 创建 `GoodNewsRingWebPage/src/components/ThemeScheduler/ThemeScheduler.tsx`
    - 创建 `GoodNewsRingWebPage/src/components/ThemeScheduler/ThemeScheduler.css`
    - 实现时间选择、主题选择、日夜模式切换
    - _Requirements: 4.2, 4.4_
  - [x] 5.3 实现自动主题切换
    - 添加定时器检查当前时间
    - 根据活动调度自动切换主题
    - _Requirements: 4.3_
  - [x]* 5.4 编写调度解析属性测试
    - **Property 5: Schedule Resolution Correctness**
    - **Validates: Requirements 4.3, 4.4, 4.5**
  - [x]* 5.5 编写调度持久化属性测试
    - **Property 6: Schedule Persistence Round-Trip**
    - **Validates: Requirements 4.6**

- [x] 6. Checkpoint - 确保调度功能正常
  - 确保所有测试通过，如有问题请询问用户

- [x] 7. 实现主题特效功能
  - [x] 7.1 创建 ThemeEffectsLayer 组件
    - 创建 `GoodNewsRingWebPage/src/components/ThemeEffects/ThemeEffectsLayer.tsx`
    - 创建 `GoodNewsRingWebPage/src/components/ThemeEffects/ThemeEffectsLayer.css`
    - 实现粒子效果渲染（使用 Canvas）
    - 实现渐变动画效果
    - _Requirements: 5.1, 5.2, 5.3_
  - [x] 7.2 在 ThemeContext 中添加特效管理
    - 添加 effectSettings 状态
    - 实现 updateEffectSettings、disableAllEffects 函数
    - _Requirements: 5.4, 5.5_
  - [x] 7.3 在 ProductDashboard 中集成特效层
    - 添加 ThemeEffectsLayer 组件
    - 在设置中添加特效开关
    - _Requirements: 5.1, 5.5_
  - [x]* 7.4 编写特效禁用属性测试
    - **Property 7: Effects Disable Completeness**
    - **Validates: Requirements 5.5**
  - [x]* 7.5 编写粒子颜色匹配属性测试
    - **Property 8: Particle Color Matching**
    - **Validates: Requirements 5.2**

- [x] 8. 实现快捷键支持
  - [x] 8.1 创建键盘快捷键管理 Hook
    - 创建 `GoodNewsRingWebPage/src/hooks/useThemeKeyboardShortcuts.ts`
    - 实现 Ctrl/Cmd + Shift + T 打开主题选择器
    - 实现方向键导航、数字键快速切换、Escape 关闭
    - _Requirements: 6.1, 6.2, 6.3, 6.4_
  - [x] 8.2 在 ThemeSelector 中显示快捷键提示
    - 添加快捷键提示 UI
    - _Requirements: 6.5_
  - [x]* 8.3 编写快捷键切换属性测试
    - **Property 9: Keyboard Shortcut Theme Switching**
    - **Validates: Requirements 6.3**

- [x] 9. Checkpoint - 确保特效和快捷键功能正常
  - 确保所有测试通过，如有问题请询问用户

- [x] 10. 实现使用统计功能
  - [x] 10.1 创建使用统计管理逻辑
    - 在 ThemeContext 中添加 usageStats 状态
    - 实现使用时长跟踪（主题切换时记录）
    - 实现 getMostUsedThemes、getRecentlyUsedThemes 函数
    - _Requirements: 7.1, 7.3, 7.4_
  - [x] 10.2 创建时长格式化工具函数
    - 创建 `GoodNewsRingWebPage/src/utils/formatDuration.ts`
    - 实现 formatUsageDuration 函数
    - _Requirements: 7.5_
  - [x] 10.3 在 ThemeSelector 中显示使用统计
    - 添加 "最常使用" 和 "最近使用" 分区
    - 显示每个主题的使用时长
    - _Requirements: 7.2, 7.3_
  - [x]* 10.4 编写使用统计属性测试
    - **Property 10: Usage Statistics Tracking**
    - **Property 11: Usage Sorting Correctness**
    - **Validates: Requirements 7.1, 7.3, 7.4**
  - [x]* 10.5 编写时长格式化属性测试
    - **Property 12: Duration Formatting**
    - **Validates: Requirements 7.5**

- [x] 11. 实现主题推荐功能
  - [x] 11.1 创建颜色相似度计算工具
    - 扩展 `GoodNewsRingWebPage/src/utils/colorContrast.ts`
    - 实现 calculateColorDistance、findSimilarThemes 函数
    - _Requirements: 8.3_
  - [x] 11.2 实现推荐算法
    - 在 ThemeContext 中添加 getRecommendedThemes 函数
    - 基于收藏主题颜色相似度推荐
    - 基于常用分类推荐
    - 生成推荐理由
    - _Requirements: 8.1, 8.3, 8.4, 8.5_
  - [x] 11.3 在 ThemeSelector 中显示推荐
    - 添加 "推荐主题" 分区
    - 显示推荐理由
    - _Requirements: 8.2, 8.5_
  - [x]* 11.4 编写推荐算法属性测试
    - **Property 13: Recommendation Algorithm**
    - **Validates: Requirements 8.1, 8.3, 8.4**

- [x] 12. 添加国际化支持
  - [x] 12.1 更新 i18n 翻译文件
    - 更新 `GoodNewsRingWebPage/src/i18n/locales/zh-CN.json`
    - 更新 `GoodNewsRingWebPage/src/i18n/locales/en-US.json`
    - 添加所有新功能的翻译键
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
- 特效功能需要考虑性能影响，提供禁用选项
