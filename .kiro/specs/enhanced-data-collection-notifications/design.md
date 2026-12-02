# Design Document

## Overview

本设计扩展 GoodNewsRing 的指标采集和通知功能，增加 HTML 页面采集（支持 XPath/CSS 选择器和在线调试）以及多种通知渠道（WebHook、邮件、Telegram、Slack、Discord、浏览器推送），同时实现完善的安全检查机制。

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                      Frontend (React)                        │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────────┐  ┌─────────────────┐                   │
│  │ HtmlScraperConfig│  │NotificationConfig│                  │
│  │  - URL Input     │  │  - Type Selector │                  │
│  │  - Selector Type │  │  - WebHook       │                  │
│  │  - XPath/CSS     │  │  - Email         │                  │
│  │  - Debug Panel   │  │  - Telegram      │                  │
│  └─────────────────┘  │  - Slack/Discord │                  │
│                       └─────────────────┘                   │
├─────────────────────────────────────────────────────────────┤
│                      Backend (Go/Gin)                        │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────────┐  ┌─────────────────┐                   │
│  │ HTML Scraper    │  │ Notification    │                   │
│  │  - URL Fetcher  │  │  - WebHook      │                   │
│  │  - XPath Parser │  │  - Email SMTP   │                   │
│  │  - CSS Selector │  │  - Telegram API │                   │
│  │  - Security     │  │  - Slack API    │                   │
│  └─────────────────┘  └─────────────────┘                   │
│  ┌─────────────────────────────────────────┐                │
│  │         Security Validator              │                │
│  │  - SSRF Protection                      │                │
│  │  - URL Validation                       │                │
│  │  - Rate Limiting                        │                │
│  └─────────────────────────────────────────┘                │
└─────────────────────────────────────────────────────────────┘
```

## Components and Interfaces

### Frontend Components

#### 1. HtmlScraperConfig Component
```typescript
interface HtmlScraperConfigProps {
  onConfigChange?: (config: HtmlScraperConfig) => void;
}

interface HtmlScraperConfig {
  url: string;
  selectorType: 'xpath' | 'css';
  selector: string;
  textProcessing: 'raw' | 'trim' | 'number' | 'regex';
  regexPattern?: string;
  timeout?: number;
}

interface DebugResult {
  success: boolean;
  extractedValue?: string;
  matchedHtml?: string;
  statusCode?: number;
  responseTime?: number;
  error?: string;
}
```

#### 2. Extended Notification Types
```typescript
type NotificationType = 
  | 'work_wechat' 
  | 'dingtalk' 
  | 'feishu' 
  | 'serverchan'
  | 'webhook'      // 新增
  | 'email'        // 新增
  | 'telegram'     // 新增
  | 'slack'        // 新增
  | 'discord'      // 新增
  | 'browser_push'; // 新增

interface WebHookConfig {
  url: string;
  method: 'POST' | 'GET';
  headers?: Record<string, string>;
  bodyTemplate: string;
}

interface EmailConfig {
  recipients: string[];
  subjectTemplate: string;
  bodyTemplate: string;
}

interface TelegramConfig {
  botToken: string;
  chatId: string;
  messageTemplate: string;
}

interface SlackConfig {
  webhookUrl: string;
  messageTemplate: string;
}

interface DiscordConfig {
  webhookUrl: string;
  embedTitle?: string;
  embedColor?: string;
  messageTemplate: string;
}
```

### Backend APIs

#### HTML Scraper Debug API
```
POST /api/scraper/debug
Request:
{
  "url": "https://example.com",
  "selector_type": "xpath" | "css",
  "selector": "//div[@class='count']",
  "text_processing": "number"
}

Response:
{
  "success": true,
  "extracted_value": "1234",
  "matched_html": "<div class='count'>1,234</div>",
  "status_code": 200,
  "response_time_ms": 150
}
```

#### Security Validation API
```
POST /api/security/validate-url
Request:
{
  "url": "https://example.com/webhook"
}

Response:
{
  "valid": true,
  "warnings": []
}
// or
{
  "valid": false,
  "error": "URL resolves to private IP address"
}
```

## Data Models

### Extended Metric Config (for HTML Scraper)
```go
type HtmlScraperConfig struct {
    URL            string `json:"url"`
    SelectorType   string `json:"selector_type"` // "xpath" or "css"
    Selector       string `json:"selector"`
    TextProcessing string `json:"text_processing"` // "raw", "trim", "number", "regex"
    RegexPattern   string `json:"regex_pattern,omitempty"`
    Timeout        int    `json:"timeout"` // seconds
    PullInterval   string `json:"pull_interval"`
}
```

### Extended Notification Config
```go
type NotificationConfig struct {
    Type string `json:"type"`
    
    // WebHook specific
    WebhookURL     string            `json:"webhook_url,omitempty"`
    WebhookMethod  string            `json:"webhook_method,omitempty"`
    WebhookHeaders map[string]string `json:"webhook_headers,omitempty"`
    BodyTemplate   string            `json:"body_template,omitempty"`
    
    // Email specific
    EmailRecipients   []string `json:"email_recipients,omitempty"`
    EmailSubject      string   `json:"email_subject,omitempty"`
    
    // Telegram specific
    TelegramBotToken string `json:"telegram_bot_token,omitempty"`
    TelegramChatID   string `json:"telegram_chat_id,omitempty"`
    
    // Slack specific
    SlackWebhookURL string `json:"slack_webhook_url,omitempty"`
    
    // Discord specific
    DiscordWebhookURL string `json:"discord_webhook_url,omitempty"`
    DiscordEmbedColor string `json:"discord_embed_color,omitempty"`
    
    // Common
    MessageTemplate string `json:"message_template,omitempty"`
}
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system.*

### Property 1: URL Security Validation
*For any* URL submitted for HTML scraping or WebHook configuration, the Security_Validator SHALL reject URLs that resolve to private IP ranges (127.0.0.0/8, 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, ::1).
**Validates: Requirements 7.1, 7.2**

### Property 2: Selector Extraction Consistency
*For any* valid HTML document and valid XPath/CSS selector, the scraper SHALL return the same extracted value when executed multiple times with identical inputs.
**Validates: Requirements 1.4, 1.5**

### Property 3: Notification Template Variable Substitution
*For any* notification template containing valid placeholders ({{metric_name}}, {{old_value}}, {{new_value}}, {{change}}, {{timestamp}}), the System SHALL correctly substitute all placeholders with actual values.
**Validates: Requirements 3.5**

### Property 4: Email Address Validation
*For any* string submitted as an email recipient, the System SHALL accept only strings matching the standard email format (RFC 5322).
**Validates: Requirements 4.2, 4.6**

## Error Handling

1. **Network Errors**: Display user-friendly messages for connection timeouts, DNS failures
2. **Selector Errors**: Show specific error when XPath/CSS selector is invalid or matches nothing
3. **Security Errors**: Clear messages explaining why a URL was rejected
4. **Rate Limiting**: Inform users when they've exceeded debug request limits
5. **Notification Failures**: Log failures and provide retry mechanisms

## Testing Strategy

### Unit Tests
- URL validation functions
- XPath/CSS selector parsing
- Template variable substitution
- Email format validation

### Integration Tests
- HTML scraper debug endpoint
- Notification sending for each channel
- Security validation pipeline

### Property-Based Tests
- URL security validation across various IP formats
- Template substitution with random valid/invalid placeholders
