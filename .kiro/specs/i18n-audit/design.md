# Design Document: i18n Audit

## Overview

本设计文档描述了对 GoodNewsRingWebPage 前端项目进行全面 i18n 审计和修复的技术方案。目标是确保所有页面和组件中的用户可见文案都通过 react-i18next 的 `t()` 函数进行管理，支持中英文无缝切换。

## Architecture

### 现有 i18n 架构

项目已经使用 react-i18next 作为国际化框架：

```
GoodNewsRingWebPage/src/i18n/
├── index.ts          # i18n 配置和初始化
└── locales/
    ├── zh-CN.json    # 中文翻译
    └── en-US.json    # 英文翻译
```

### 翻译键命名规范

翻译键采用命名空间分层结构：
- `common.*` - 通用文案（按钮、状态等）
- `nav.*` - 导航相关
- `{pageName}.*` - 页面特定文案
- `{componentName}.*` - 组件特定文案

## Components and Interfaces

### 需要审计的页面

1. **Messages.tsx** - 站内消息页面（优先级高）
   - 页面标题、按钮文案
   - 消息状态标签
   - 确认对话框
   - 分页信息
   - 空状态提示

2. **其他页面** - 根据审计结果确定

### 使用模式

```typescript
// 组件中使用 useTranslation hook
import { useTranslation } from 'react-i18next';

const Component = () => {
  const { t } = useTranslation();
  return <div>{t('namespace.key')}</div>;
};
```

## Data Models

### 翻译文件结构

```json
{
  "messages": {
    "title": "站内消息",
    "markAsRead": "标记已读",
    "markAllAsRead": "全部标记已读",
    "delete": "删除",
    "confirmDelete": "确认删除",
    "confirmDeleteContent": "确定要删除这条消息吗？",
    "loadFailed": "加载消息失败",
    "markSuccess": "已标记为已读",
    "markFailed": "标记失败",
    "deleteSuccess": "消息已删除",
    "deleteFailed": "删除失败",
    "noMessages": "暂无消息",
    "showAll": "显示全部",
    "showUnread": "只看未读",
    "unread": "未读",
    "productInvitation": "产品邀请",
    "systemMessage": "系统消息",
    "from": "来自",
    "expiresAt": "过期时间",
    "acceptInvitation": "接受邀请",
    "rejectInvitation": "拒绝邀请",
    "confirmAccept": "确认接受邀请",
    "confirmAcceptContent": "确定要接受这个产品邀请吗？",
    "confirmReject": "确认拒绝邀请",
    "confirmRejectContent": "确定要拒绝这个产品邀请吗？",
    "invitationAccepted": "邀请已接受",
    "invitationRejected": "邀请已拒绝",
    "acceptFailed": "接受邀请失败",
    "rejectFailed": "拒绝邀请失败",
    "paginationTotal": "第 {{start}}-{{end}} 条，共 {{total}} 条消息"
  }
}
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property Reflection

After analyzing the acceptance criteria, the following redundancies were identified:
- Properties 3.1, 3.2, 3.3 (error/success/dialog messages) can be combined into a single property about feedback messages
- Properties 4.1, 4.2 (form labels and placeholders) can be combined into a single form i18n property
- Properties 5.1, 5.2 (page and section titles) can be combined into a single title property

### Property 1: Translation Key Parity
*For any* translation key that exists in zh-CN.json, the same key SHALL exist in en-US.json with a non-empty value, and vice versa.
**Validates: Requirements 2.2**

### Property 2: Language Switch Consistency
*For any* UI component that displays text, when the language is switched from zh-CN to en-US (or vice versa), the displayed text SHALL change to the corresponding translation.
**Validates: Requirements 1.1**

### Property 3: Namespace Structure Compliance
*For any* translation key in the translation files, the key SHALL follow the namespace pattern `{namespace}.{key}` where namespace corresponds to a page, component, or common category.
**Validates: Requirements 2.1, 2.3**

### Property 4: Feedback Message Translation
*For any* user action that triggers a feedback message (error, success, or confirmation dialog), the message text SHALL be retrieved from the translation files using the `t()` function.
**Validates: Requirements 3.1, 3.2, 3.3**

### Property 5: Form Element Translation
*For any* form element (label, placeholder, validation message), the text SHALL be retrieved from the translation files using the `t()` function.
**Validates: Requirements 4.1, 4.2, 4.3**

### Property 6: Title Translation
*For any* page title, card title, or section header, the text SHALL be retrieved from the translation files using the `t()` function.
**Validates: Requirements 5.1, 5.2**

### Property 7: Pagination Translation
*For any* pagination component displaying count information, the text SHALL use translation keys with interpolation for dynamic values.
**Validates: Requirements 5.3**

## Error Handling

### 翻译键缺失处理

- react-i18next 配置了 `fallbackLng: 'zh-CN'`，当翻译键缺失时回退到中文
- 开发环境下应启用 missing key 警告以便及时发现问题

### 插值错误处理

- 使用 `{{variable}}` 语法进行变量插值
- 确保传递的变量名与翻译文件中定义的一致

## Testing Strategy

### 双重测试方法

本项目采用单元测试和属性测试相结合的方式：

1. **单元测试** - 验证特定示例和边界情况
2. **属性测试** - 验证跨所有输入的通用属性

### 属性测试框架

使用 **fast-check** 作为 TypeScript/JavaScript 的属性测试库。

### 测试配置

- 每个属性测试运行最少 100 次迭代
- 测试注释格式：`**Feature: i18n-audit, Property {number}: {property_text}**`

### 测试用例

1. **翻译键一致性测试**
   - 验证 zh-CN.json 和 en-US.json 的键完全匹配
   - 验证所有值非空

2. **语言切换测试**
   - 模拟语言切换
   - 验证 UI 文本更新

3. **命名空间结构测试**
   - 验证所有键遵循命名空间模式

4. **组件 i18n 测试**
   - 验证 Messages 页面所有文案使用 t() 函数
   - 验证无硬编码中文字符串
