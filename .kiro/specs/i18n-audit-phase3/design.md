# Design Document

## Overview

本设计文档描述了 GoodNewsRingWebPage 前端项目第三阶段 i18n 审计和修复的技术方案。本阶段将完成剩余页面和组件的国际化工作，确保所有用户可见文案都通过 i18n 系统管理。

## Architecture

项目使用 react-i18next 作为国际化框架，翻译文件存储在 `src/i18n/locales/` 目录下：
- `zh-CN.json` - 中文翻译
- `en-US.json` - 英文翻译

翻译键按页面/组件命名空间组织，例如：
- `alertCreate.*` - AlertCreate 页面
- `productDashboard.*` - ProductDashboard 页面
- `teamManagement.*` - TeamManagement 页面
- `notifications.*` - 通知配置组件

## Components and Interfaces

### 需要修改的页面

1. **AlertCreate.tsx** - 告警创建页面
   - 触发条件描述（任何增长、绝对增长、相对增长）
   - 语音播报配置
   - 表单验证消息
   - 操作成功/失败消息

2. **AlertEdit.tsx** - 告警编辑页面
   - 与 AlertCreate 类似的文案

3. **ProductDashboard.tsx** - 产品大屏监控页面
   - 语音合成相关消息
   - 用户设置相关消息
   - 数据加载消息

4. **ProductNotifications.tsx** - 产品通知配置页面
   - 通知类型标签（企业微信、钉钉群、飞书群等）
   - 触发类型标签（任意变化、绝对阈值、相对阈值）
   - 状态标签（待发送、成功、失败、重试中）
   - 操作消息

5. **TeamManagement.tsx** - 团队管理页面
   - 角色标签（所有者、管理员、成员）
   - 邀请状态标签（待处理、已接受、已拒绝、已过期、已取消）
   - 表格列标题
   - 操作消息

6. **GitHubApiTokens.tsx** - GitHub Token 管理页面
   - Token 状态标签（有效、失效、测试中、未测试）
   - 统计卡片标题
   - 使用说明
   - 操作消息

### 需要修改的组件

1. **CurlImporter.tsx** - curl 命令导入组件
   - 按钮文案
   - 模态框标题和内容
   - 帮助说明
   - 操作消息

2. **BrowserPushConfig.tsx** - 浏览器推送通知配置
   - 权限状态消息
   - 表单标签
   - 变量占位符描述

3. **EmailConfig.tsx** - 邮件通知配置
   - 表单标签
   - 变量占位符描述

4. **SlackConfig.tsx** - Slack 通知配置
   - Webhook URL 获取说明
   - 表单标签和帮助文本
   - 变量占位符描述
   - 操作消息

5. **DiscordConfig.tsx** - Discord 通知配置
   - Webhook URL 获取说明
   - Embed 标题和颜色配置
   - 表单标签和帮助文本
   - 变量占位符描述
   - 操作消息

6. **TelegramConfig.tsx** - Telegram 通知配置
   - Bot Token 和 Chat ID 获取说明
   - 表单标签和帮助文本
   - 变量占位符描述
   - 操作消息

7. **WebHookConfig.tsx** - WebHook 通知配置
   - 安全提示
   - HTTP 方法选择
   - 自定义请求头配置
   - 请求体模板
   - 变量占位符描述
   - 操作消息

8. **DurationInput.tsx** - 时间输入组件
   - 验证消息（无效时间单位、频率限制等）

### 需要修改的页面（新增）

7. **PinnedProductsManagement.tsx** - 固定产品管理页面
   - 页面标题和描述
   - 空状态提示
   - 操作按钮文案
   - 工具提示
   - 操作消息

## Data Models

翻译键命名规范：
```
{namespace}.{category}.{key}
```

示例：
- `alertCreate.trigger.anyGrowth` - 告警创建页面的触发条件"任何增长"
- `teamManagement.role.owner` - 团队管理页面的角色"所有者"
- `notifications.type.workWechat` - 通知类型"企业微信"
- `pinnedProducts.title` - 固定产品管理页面标题
- `durationInput.validation.invalidUnit` - 时间输入组件验证消息
- `notifications.slack.webhookHelp` - Slack 配置帮助文本
- `notifications.discord.embedTitle` - Discord Embed 标题
- `notifications.telegram.botTokenHelp` - Telegram Bot Token 帮助
- `notifications.webhook.securityTip` - WebHook 安全提示

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Translation Key Parity

*For any* translation key that exists in zh-CN.json, the same key SHALL exist in en-US.json, and vice versa.

**Validates: Requirements 8.2**

### Property 2: No Hardcoded Chinese Text in Components

*For any* React component file (.tsx) in the pages or components directory, after i18n refactoring, the file SHALL NOT contain hardcoded Chinese text strings in JSX elements or message calls.

**Validates: Requirements 1.1, 1.2, 2.1, 3.1, 4.1, 5.1, 6.1, 6.2, 7.1**

### Property 3: Language Switch Consistency

*For any* page or component, when the language is switched from zh-CN to en-US (or vice versa), all visible text SHALL change to the corresponding language.

**Validates: Requirements 1.3, 1.4, 2.2, 2.3, 2.4, 3.2, 3.3, 3.4, 4.2, 4.3, 4.4, 5.2, 5.3, 6.3, 7.2, 7.3**

### Property 4: Namespace Structure Compliance

*For any* new translation key added to the locale files, the key SHALL follow the existing namespace structure pattern (e.g., `pageName.category.key`).

**Validates: Requirements 8.1, 8.3**

## Error Handling

- 如果翻译键不存在，react-i18next 将显示键名作为回退
- 使用 `t('key', 'default value')` 形式提供默认值作为额外保护
- 在开发环境中，缺失的翻译键会在控制台输出警告

## Testing Strategy

### Property-Based Testing

使用 Vitest 和 fast-check 进行属性测试：

1. **Translation Key Parity Test**
   - 读取 zh-CN.json 和 en-US.json
   - 验证两个文件的键集合完全相同
   - 配置运行 100 次迭代

2. **Namespace Structure Test**
   - 验证所有翻译键符合命名规范
   - 检查键名格式为 `namespace.category.key`

### Unit Testing

1. **Component Rendering Test**
   - 验证组件在不同语言下正确渲染
   - 检查关键文案是否正确显示

2. **Language Switch Test**
   - 模拟语言切换
   - 验证文案随语言变化

### Testing Framework

- 使用 Vitest 作为测试框架
- 使用 fast-check 进行属性测试
- 测试文件位于 `src/i18n/i18n.test.ts`
