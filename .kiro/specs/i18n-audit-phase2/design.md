# Design Document: i18n Audit Phase 2

## Overview

本设计文档描述了对 GoodNewsRingWebPage 前端项目进行第二阶段 i18n 审计和修复的技术方案。本阶段将完成剩余页面（MetricCreate、MetricEdit、MetricAlerts、MetricDetail、AlertCreate、AlertEdit、ProductDashboard、ProductNotifications）的国际化改造。

## Architecture

### 现有 i18n 架构

项目已经使用 react-i18next 作为国际化框架，第一阶段已建立完善的翻译键命名规范：

```
GoodNewsRingWebPage/src/i18n/
├── index.ts          # i18n 配置和初始化
└── locales/
    ├── zh-CN.json    # 中文翻译
    └── en-US.json    # 英文翻译
```

### 翻译键命名规范

翻译键采用命名空间分层结构：
- `common.*` - 通用文案
- `alerts.*` - 告警相关（已部分存在）
- `metricCreate.*` - 指标创建页面（已部分存在）
- `metricEdit.*` - 指标编辑页面（新增）
- `metricDetail.*` - 指标详情页面（新增）
- `metricAlerts.*` - 指标告警页面（新增）
- `alertCreate.*` - 告警创建页面（新增）
- `alertEdit.*` - 告警编辑页面（新增）
- `productDashboard.*` - 产品大屏页面（新增）

## Components and Interfaces

### 需要修复的页面

1. **MetricCreate.tsx** - 指标创建页面
   - 登录提示、产品信息获取失败、创建成功/失败消息

2. **MetricEdit.tsx** - 指标编辑页面
   - 登录提示、产品/指标信息获取失败、更新成功/失败消息

3. **MetricAlerts.tsx** - 指标告警页面
   - 登录提示、告警配置获取/删除/更新消息、测试播报消息

4. **MetricDetail.tsx** - 指标详情页面
   - 页面标题、数据加载消息

5. **AlertCreate.tsx** - 告警创建页面
   - 登录提示、指标信息获取、创建成功/失败、语音播报相关消息

6. **AlertEdit.tsx** - 告警编辑页面
   - 登录提示、配置获取/更新消息、模板应用/复制消息

7. **ProductDashboard.tsx** - 产品大屏页面
   - WebSocket 连接状态消息、语音合成消息、产品信息获取消息

8. **ProductNotifications.tsx** - 产品通知配置页面
   - 已在第一阶段部分处理，需要验证完整性

### 使用模式

```typescript
// 组件中使用 useTranslation hook
import { useTranslation } from 'react-i18next';

const Component = () => {
  const { t } = useTranslation();
  
  // 消息提示
  message.success(t('namespace.successMessage'));
  message.error(t('namespace.errorMessage'));
  
  // UI 文本
  return <div>{t('namespace.title')}</div>;
};
```

## Data Models

### 新增翻译键结构

```json
{
  "metricEdit": {
    "loginRequired": "请先登录",
    "fetchProductFailed": "获取产品信息失败",
    "fetchMetricFailed": "获取指标信息失败",
    "updateSuccess": "指标更新成功！",
    "updateFailed": "更新指标失败，请重试"
  },
  "metricDetail": {
    "loginRequired": "请先登录",
    "fetchFailed": "获取指标详情失败"
  },
  "metricAlerts": {
    "loginRequired": "请先登录",
    "fetchMetricFailed": "获取指标信息失败",
    "fetchFailed": "获取提醒配置失败",
    "deleteSuccess": "提醒配置删除成功",
    "deleteFailed": "删除提醒配置失败",
    "updateStatusFailed": "更新提醒状态失败",
    "testSuccess": "语音播报测试完成",
    "testAudioSuccess": "音频播放测试完成",
    "testAudioFailed": "音频播放失败",
    "testFailed": "测试提醒失败",
    "browserTTSNotSupported": "浏览器不支持语音播报功能"
  },
  "alertCreate": {
    "loginRequired": "请先登录",
    "fetchMetricFailed": "获取指标信息失败",
    "createSuccess": "提醒配置创建成功",
    "createFailed": "创建提醒配置失败",
    "enterTextFirst": "请先输入播报文本",
    "browserNotSupported": "您的浏览器不支持语音合成功能",
    "fileSizeLimit": "文件大小不能超过10MB",
    "uploadSuccess": "文件上传成功",
    "uploadFailed": "文件上传失败"
  },
  "alertEdit": {
    "loginRequired": "请先登录",
    "fetchMetricFailed": "获取指标信息失败",
    "fetchFailed": "获取提醒配置失败",
    "updateSuccess": "提醒配置更新成功",
    "updateFailed": "更新提醒配置失败",
    "templateApplied": "模板已应用",
    "templateCopied": "模板已复制到剪贴板",
    "copyFailed": "复制失败"
  },
  "productDashboard": {
    "browserNotSupported": "您的浏览器不支持语音合成功能",
    "saveSettingsFailed": "保存设置失败",
    "fetchProductFailed": "获取产品信息失败",
    "wsConnected": "实时连接已建立",
    "wsDisconnected": "实时连接已断开"
  }
}
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property Reflection

After analyzing the acceptance criteria, the following consolidations were made:
- Requirements 1.1-1.4 (metric pages) can be verified by the existing Property 1 (Translation Key Parity) and Property 3 (Namespace Structure Compliance)
- Requirements 2.1-2.3 (alert pages) can be verified by the same properties
- Requirements 3.1-3.3 (ProductDashboard) can be verified by the same properties
- Requirements 4.1-4.2 (ProductNotifications) can be verified by the same properties
- Requirements 5.1-5.2 are already covered by existing Property 1 and Property 3

Since the existing property tests from Phase 1 already verify:
1. Translation Key Parity (all keys exist in both locales)
2. Language Switch Consistency (values differ between languages)
3. Namespace Structure Compliance (keys follow namespace pattern)

No new properties are needed. The existing tests will automatically validate the new translation keys added in this phase.

### Property 4: New Namespace Coverage
*For any* newly added namespace (metricEdit, metricDetail, metricAlerts, alertCreate, alertEdit, productDashboard), the namespace SHALL exist in both zh-CN.json and en-US.json with matching keys.
**Validates: Requirements 1.1, 1.2, 1.3, 1.4, 2.1, 2.2, 3.1, 4.1, 5.1, 5.2**

Note: This property is implicitly covered by the existing Property 1 (Translation Key Parity) test, which verifies all keys exist in both locales.

## Error Handling

### 翻译键缺失处理

- react-i18next 配置了 `fallbackLng: 'zh-CN'`，当翻译键缺失时回退到中文
- 开发环境下应启用 missing key 警告以便及时发现问题

## Testing Strategy

### 双重测试方法

本项目采用单元测试和属性测试相结合的方式：

1. **单元测试** - 验证特定示例和边界情况
2. **属性测试** - 验证跨所有输入的通用属性

### 属性测试框架

使用 **fast-check** 作为 TypeScript/JavaScript 的属性测试库。

### 测试配置

- 每个属性测试运行最少 100 次迭代
- 测试注释格式：`**Feature: i18n-audit-phase2, Property {number}: {property_text}**`

### 现有测试覆盖

第一阶段已创建的属性测试将自动验证本阶段新增的翻译键：
- Property 1: Translation Key Parity - 验证所有键在两个语言文件中都存在
- Property 2: Language Switch Consistency - 验证语言切换时文本变化
- Property 3: Namespace Structure Compliance - 验证命名空间结构

本阶段只需确保新增的翻译键符合现有规范，现有测试将自动验证。
