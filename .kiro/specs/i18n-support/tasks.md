# Implementation Plan: i18n Support

## Overview

按照 i18n 基础设施 → 翻译文件 → 组件改造 → 集成测试的顺序实现国际化支持。

## Tasks

- [x] 1. 安装依赖和基础配置
  - [x] 1.1 安装 i18next 和 react-i18next
    - 运行 `npm install i18next react-i18next`
    - _Requirements: 1.1_
  - [x] 1.2 创建 i18n 配置文件
    - 创建 `src/i18n/index.ts`
    - 配置语言检测和 localStorage 持久化
    - _Requirements: 1.1, 1.3, 1.4, 1.5_

- [x] 2. 创建翻译文件
  - [x] 2.1 创建中文翻译文件
    - 创建 `src/i18n/locales/zh-CN.json`
    - 包含所有页面的中文文本
    - _Requirements: 1.2, 3.1, 3.2, 3.3, 3.4_
  - [x] 2.2 创建英文翻译文件
    - 创建 `src/i18n/locales/en-US.json`
    - 包含所有页面的英文文本
    - _Requirements: 1.2, 3.1, 3.2, 3.3, 3.4_

- [x] 3. 创建语言切换组件
  - [x] 3.1 实现 LanguageSwitcher 组件
    - 创建 `src/components/LanguageSwitcher.tsx`
    - 支持下拉选择语言
    - 保存语言偏好到 localStorage
    - _Requirements: 2.1, 2.2, 2.3, 2.4_

- [x] 4. 集成到应用
  - [x] 4.1 修改 App.tsx 集成 i18n
    - 导入 i18n 配置
    - 配置 Ant Design 的 ConfigProvider locale
    - _Requirements: 4.1, 4.2, 4.3_
  - [x] 4.2 在 Layout 中添加语言切换器
    - 在页面头部添加 LanguageSwitcher
    - _Requirements: 2.1_

- [x] 5. 改造核心页面
  - [x] 5.1 改造 Login 页面
    - 使用 useTranslation hook
    - 替换所有硬编码文本为翻译键
    - _Requirements: 3.1_
  - [x] 5.2 改造 Dashboard 页面
    - 使用 useTranslation hook
    - 替换所有硬编码文本为翻译键
    - _Requirements: 3.1_
  - [x] 5.3 改造 Terms 和 Privacy 页面
    - 使用 useTranslation hook
    - 替换所有硬编码文本为翻译键
    - _Requirements: 3.1_

- [x] 6. 改造产品相关页面
  - [x] 6.1 改造 Products 列表页面
    - _Requirements: 3.1_
  - [x] 6.2 改造 ProductDetail 页面
    - _Requirements: 3.1_
  - [x] 6.3 改造 ProductCreate/ProductEdit 页面
    - _Requirements: 3.1_

- [x] 7. 改造其他组件和页面
  - [x] 7.1 改造 Layout 组件
    - 替换 logo alt 文本 `alt="捷音坊"` 为翻译键
    - 替换 GitHub tooltip `title="去Github star支持一下！"` 为翻译键
    - 替换 `label: 'GitHub API Token'` 为翻译键
    - _Requirements: 3.4_
  - [x] 7.2 改造 DurationInput 组件
    - 替换时间单位标签（秒、分钟、小时、天、周、月、年）为翻译键
    - _Requirements: 3.2_
  - [x] 7.3 改造 CronEditor 组件
    - 替换预设标签（每30秒、每分钟等）为翻译键
    - 替换默认标题为翻译键
    - _Requirements: 3.2_
  - [x] 7.4 改造剩余页面
    - ProductNotifications, MetricDetail, ApiDocs 等
    - _Requirements: 3.1_

- [x] 8. Checkpoint - 功能测试
  - 测试语言切换功能
  - 测试所有页面在两种语言下的显示
  - 如有问题请询问用户

## Notes

- 使用 react-i18next 的 useTranslation hook
- 翻译键采用命名空间组织：common, nav, login, dashboard, products 等
- Ant Design 组件通过 ConfigProvider 自动国际化
