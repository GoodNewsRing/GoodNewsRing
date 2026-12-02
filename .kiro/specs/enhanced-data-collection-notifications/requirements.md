# Requirements Document

## Introduction

本功能扩展指标采集方式和通知类型，增加 HTML 页面采集（支持 XPath/CSS 选择器和在线调试）以及更多通知渠道（WebHook、邮件、Telegram 等），同时加强安全检查机制。

## Glossary

- **HTML_Scraper**: HTML 页面数据采集器，从网页中提取指定元素的数值
- **XPath**: XML Path Language，用于在 HTML/XML 文档中定位元素的查询语言
- **CSS_Selector**: CSS 选择器，用于在 HTML 文档中选择元素的模式
- **Scraper_Debugger**: 在线调试工具，用于测试和验证采集配置
- **Notification_Channel**: 通知渠道，用于发送指标变化提醒的方式
- **WebHook**: 通过 HTTP 回调发送通知的方式
- **Security_Validator**: 安全验证器，用于检查 URL 和配置的安全性

## Requirements

### Requirement 1: HTML 页面采集方式

**User Story:** As a user, I want to collect metrics from HTML pages using XPath or CSS selectors, so that I can monitor data from any website.

#### Acceptance Criteria

1. WHEN a user selects "HTML页面采集" as the data collection method, THE System SHALL display HTML scraper configuration options
2. WHEN configuring HTML scraper, THE System SHALL allow users to input a target URL
3. WHEN configuring HTML scraper, THE System SHALL allow users to choose between XPath and CSS Selector extraction methods
4. WHEN XPath is selected, THE System SHALL provide an input field for XPath expression
5. WHEN CSS Selector is selected, THE System SHALL provide an input field for CSS selector expression
6. THE System SHALL validate that the target URL is a valid HTTP/HTTPS URL
7. THE System SHALL provide options for handling extracted text (trim, regex extraction, number parsing)
8. WHEN the URL points to a private IP range or localhost, THE System SHALL reject the configuration with a security warning

### Requirement 2: 在线调试功能

**User Story:** As a user, I want to test my HTML scraper configuration before saving, so that I can verify it works correctly.

#### Acceptance Criteria

1. WHEN a user clicks the "测试采集" button, THE Scraper_Debugger SHALL fetch the target URL and display results
2. THE Scraper_Debugger SHALL show the extracted value based on the configured selector
3. THE Scraper_Debugger SHALL display error messages if the selector doesn't match any elements
4. THE Scraper_Debugger SHALL show a preview of the matched HTML element
5. THE Scraper_Debugger SHALL display the response status code and timing information
6. IF the target URL is unreachable, THEN THE Scraper_Debugger SHALL display a clear error message

### Requirement 3: WebHook 通知类型

**User Story:** As a user, I want to send notifications via WebHook, so that I can integrate with custom systems.

#### Acceptance Criteria

1. WHEN a user selects "WebHook" as notification type, THE System SHALL display WebHook configuration options
2. THE System SHALL require a valid HTTPS URL for WebHook endpoint
3. THE System SHALL allow users to configure custom HTTP headers
4. THE System SHALL allow users to configure the request body template with variable placeholders
5. THE System SHALL support variable placeholders: {{metric_name}}, {{old_value}}, {{new_value}}, {{change}}, {{timestamp}}
6. THE System SHALL validate the WebHook URL does not point to private IP ranges
7. THE System SHALL allow users to test the WebHook configuration before saving

### Requirement 4: 邮件通知类型

**User Story:** As a user, I want to receive notifications via email, so that I can get alerts in my inbox.

#### Acceptance Criteria

1. WHEN a user selects "邮件" as notification type, THE System SHALL display email configuration options
2. THE System SHALL require valid email addresses for recipients
3. THE System SHALL allow multiple recipient email addresses
4. THE System SHALL allow users to customize email subject template
5. THE System SHALL allow users to customize email body template with variable placeholders
6. THE System SHALL validate email addresses format before saving

### Requirement 5: Telegram 通知类型

**User Story:** As a user, I want to receive notifications via Telegram, so that I can get instant mobile alerts.

#### Acceptance Criteria

1. WHEN a user selects "Telegram" as notification type, THE System SHALL display Telegram configuration options
2. THE System SHALL require a Telegram Bot Token
3. THE System SHALL require a Telegram Chat ID
4. THE System SHALL allow users to customize message template
5. THE System SHALL provide a test button to verify the configuration

### Requirement 6: Slack 通知类型

**User Story:** As a user, I want to receive notifications via Slack, so that I can get alerts in my team workspace.

#### Acceptance Criteria

1. WHEN a user selects "Slack" as notification type, THE System SHALL display Slack configuration options
2. THE System SHALL require a Slack Webhook URL
3. THE System SHALL allow users to customize the message format
4. THE System SHALL support Slack message formatting (bold, links, etc.)

### Requirement 7: 安全检查机制

**User Story:** As a system administrator, I want security checks on all external URLs, so that the system is protected from SSRF attacks.

#### Acceptance Criteria

1. WHEN a URL is submitted for HTML scraping or WebHook, THE Security_Validator SHALL check if it resolves to a private IP
2. IF the URL resolves to 127.0.0.0/8, 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, or ::1, THEN THE System SHALL reject it
3. THE System SHALL block URLs with non-standard ports (except 80, 443, 8080, 8443)
4. THE System SHALL enforce HTTPS for WebHook endpoints in production
5. THE System SHALL rate-limit URL validation requests to prevent abuse
6. THE System SHALL log all security validation failures for audit purposes

### Requirement 8: Discord 通知类型

**User Story:** As a user, I want to receive notifications via Discord, so that I can get alerts in my Discord server.

#### Acceptance Criteria

1. WHEN a user selects "Discord" as notification type, THE System SHALL display Discord configuration options
2. THE System SHALL require a Discord Webhook URL
3. THE System SHALL allow users to customize the embed message format
4. THE System SHALL support Discord embed features (color, title, fields)

### Requirement 9: 浏览器推送通知

**User Story:** As a user, I want to receive browser push notifications, so that I can get instant alerts on my desktop.

#### Acceptance Criteria

1. WHEN a user selects "浏览器推送" as notification type, THE System SHALL request browser notification permission
2. THE System SHALL display notifications using the Web Notifications API
3. THE System SHALL allow users to customize notification title and body
4. IF browser notifications are not supported, THEN THE System SHALL display a warning message
