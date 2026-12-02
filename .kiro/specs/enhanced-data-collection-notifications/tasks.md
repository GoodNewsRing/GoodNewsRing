# Implementation Plan: Enhanced Data Collection & Notifications

## Overview

实现 HTML 页面采集功能（支持 XPath/CSS 选择器和在线调试）以及扩展通知类型（WebHook、邮件、Telegram、Slack、Discord、浏览器推送），包含完善的安全检查机制。

## Tasks

- [x] 1. 实现前端 HTML 页面采集配置组件
  - [x] 1.1 创建 HtmlScraperConfig 组件
    - 创建 `GoodNewsRingWebPage/src/components/HtmlScraperConfig.tsx`
    - 包含 URL 输入、选择器类型切换、XPath/CSS 输入
    - 添加文本处理选项（原始、去空格、提取数字、正则）
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 1.7_
  
  - [x] 1.2 创建在线调试面板组件
    - 创建 `GoodNewsRingWebPage/src/components/ScraperDebugPanel.tsx`
    - 显示提取结果、匹配的 HTML、响应状态和耗时
    - 显示错误信息和安全警告
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5, 2.6_

  - [x] 1.3 集成到 MetricCreate 页面
    - 在数据采集方式中添加 "HTML页面采集" 选项
    - 渲染 HtmlScraperConfig 组件
    - _Requirements: 1.1_

- [x] 2. 实现前端扩展通知类型配置
  - [x] 2.1 创建 WebHook 通知配置组件
    - 创建 `GoodNewsRingWebPage/src/components/notifications/WebHookConfig.tsx`
    - URL 输入、HTTP 方法选择、请求头配置、请求体模板
    - 变量占位符提示和预览
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5_

  - [x] 2.2 创建邮件通知配置组件
    - 创建 `GoodNewsRingWebPage/src/components/notifications/EmailConfig.tsx`
    - 多收件人输入、主题模板、正文模板
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5_

  - [x] 2.3 创建 Telegram 通知配置组件
    - 创建 `GoodNewsRingWebPage/src/components/notifications/TelegramConfig.tsx`
    - Bot Token 输入、Chat ID 输入、消息模板
    - _Requirements: 5.1, 5.2, 5.3, 5.4_

  - [x] 2.4 创建 Slack 通知配置组件
    - 创建 `GoodNewsRingWebPage/src/components/notifications/SlackConfig.tsx`
    - Webhook URL 输入、消息格式配置
    - _Requirements: 6.1, 6.2, 6.3, 6.4_

  - [x] 2.5 创建 Discord 通知配置组件
    - 创建 `GoodNewsRingWebPage/src/components/notifications/DiscordConfig.tsx`
    - Webhook URL 输入、Embed 配置
    - _Requirements: 8.1, 8.2, 8.3, 8.4_

  - [x] 2.6 创建浏览器推送通知配置组件
    - 创建 `GoodNewsRingWebPage/src/components/notifications/BrowserPushConfig.tsx`
    - 权限请求、标题和内容模板
    - _Requirements: 9.1, 9.2, 9.3, 9.4_

- [x] 3. 集成通知配置到 ProductNotifications 页面
  - [x] 3.1 扩展通知类型列表
    - 添加 WebHook、邮件、Telegram、Slack、Discord、浏览器推送选项
    - 更新类型选择器 UI
    - _Requirements: 3.1, 4.1, 5.1, 6.1, 8.1, 9.1_

  - [x] 3.2 动态渲染通知配置组件
    - 根据选择的类型渲染对应配置组件
    - 处理配置数据的保存和加载
    - _Requirements: 3.1-3.7, 4.1-4.6, 5.1-5.5, 6.1-6.4, 8.1-8.4, 9.1-9.4_

- [x] 4. 实现前端安全验证
  - [x] 4.1 创建 URL 安全验证工具函数
    - 创建 `GoodNewsRingWebPage/src/utils/securityValidation.ts`
    - 私有 IP 检测、端口检查、协议验证
    - _Requirements: 7.1, 7.2, 7.3, 7.4_

  - [x] 4.2 集成安全验证到配置组件
    - 在 URL 输入时进行前端预验证
    - 显示安全警告信息
    - _Requirements: 1.8, 3.6, 7.1, 7.2_

- [x] 5. Checkpoint - 前端功能验证
  - 确保所有前端组件正常渲染
  - 验证表单验证逻辑
  - 如有问题请告知

- [x] 6. 实现后端 HTML 采集调试 API
  - [x] 6.1 创建 HTML 采集处理器
    - 创建 `GoodNewsRingApiServer/internal/handlers/scraper_handler.go`
    - 实现 URL 获取、XPath/CSS 解析
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5_

  - [x] 6.2 实现安全验证中间件
    - 创建 `GoodNewsRingApiServer/internal/middleware/security.go`
    - SSRF 防护、私有 IP 检测、端口限制
    - _Requirements: 7.1, 7.2, 7.3, 7.4, 7.5, 7.6_

  - [x] 6.3 注册路由
    - 添加 `/api/scraper/debug` 端点
    - 添加 `/api/security/validate-url` 端点
    - _Requirements: 2.1, 7.1_

- [x] 7. 实现后端扩展通知发送服务
  - [x] 7.1 实现 WebHook 通知发送
    - 创建 `GoodNewsRingApiServer/internal/services/webhook_notifier.go`
    - HTTP 请求发送、模板变量替换
    - _Requirements: 3.2, 3.3, 3.4, 3.5_

  - [x] 7.2 实现邮件通知发送
    - 创建 `GoodNewsRingApiServer/internal/services/email_notifier.go`
    - SMTP 发送、多收件人支持
    - _Requirements: 4.2, 4.3, 4.4, 4.5_

  - [x] 7.3 实现 Telegram 通知发送
    - 创建 `GoodNewsRingApiServer/internal/services/telegram_notifier.go`
    - Telegram Bot API 调用
    - _Requirements: 5.2, 5.3, 5.4_

  - [x] 7.4 实现 Slack 通知发送
    - 创建 `GoodNewsRingApiServer/internal/services/slack_notifier.go`
    - Slack Webhook 调用
    - _Requirements: 6.2, 6.3, 6.4_

  - [x] 7.5 实现 Discord 通知发送
    - 创建 `GoodNewsRingApiServer/internal/services/discord_notifier.go`
    - Discord Webhook 调用、Embed 支持
    - _Requirements: 8.2, 8.3, 8.4_

- [x] 8. 更新后端通知分发逻辑
  - [x] 8.1 扩展通知类型枚举
    - 更新通知模型支持新类型
    - _Requirements: 3.1, 4.1, 5.1, 6.1, 8.1_

  - [x] 8.2 更新通知分发器
    - 根据类型调用对应的通知服务
    - _Requirements: 3.1-3.7, 4.1-4.6, 5.1-5.5, 6.1-6.4, 8.1-8.4_

- [x] 9. Final Checkpoint - 完整功能验证
  - 确保前后端集成正常
  - 验证所有通知类型可用
  - 验证安全检查生效
  - 如有问题请告知

## Notes

- 任务按前端 → 后端的顺序执行，便于逐步验证
- 安全检查是核心功能，需要在前后端都实现
- 浏览器推送仅需前端实现，使用 Web Notifications API
- 后端通知服务需要考虑重试机制和错误处理
