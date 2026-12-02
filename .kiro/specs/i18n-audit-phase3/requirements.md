# Requirements Document

## Introduction

本文档定义了对 GoodNewsRingWebPage 前端项目进行第三阶段 i18n（国际化）审计和修复的需求。前两阶段已完成 Messages、Metric 相关页面的 i18n 改造，本阶段将继续完成剩余页面和组件的国际化工作，包括 AlertCreate、AlertEdit、ProductDashboard、ProductNotifications、TeamManagement、GitHubApiTokens、PinnedProductsManagement 等页面，以及 CurlImporter、DurationInput、所有通知配置组件（BrowserPushConfig、EmailConfig、SlackConfig、DiscordConfig、TelegramConfig、WebHookConfig）等。

## Glossary

- **i18n**: 国际化（Internationalization）的缩写，指软件支持多语言的能力
- **t函数**: react-i18next 提供的翻译函数，用于获取当前语言的翻译文本
- **翻译键**: 在翻译文件中定义的唯一标识符，用于映射到具体的翻译文本
- **硬编码文案**: 直接写在代码中的中文或英文字符串，未通过 i18n 系统管理

## Requirements

### Requirement 1

**User Story:** As a user, I want all alert configuration pages to display text in my preferred language, so that I can configure alerts comfortably.

#### Acceptance Criteria

1. WHEN the AlertCreate page is loaded THEN the system SHALL display all text using i18n translations
2. WHEN the AlertEdit page is loaded THEN the system SHALL display all text using i18n translations
3. WHEN alert form validation fails THEN the system SHALL display validation messages in the user's selected language
4. WHEN alert operations succeed or fail THEN the system SHALL display messages in the user's selected language

### Requirement 2

**User Story:** As a user, I want the ProductDashboard page to display text in my preferred language, so that I can monitor products effectively.

#### Acceptance Criteria

1. WHEN the ProductDashboard page is loaded THEN the system SHALL display all text using i18n translations
2. WHEN WebSocket connection status changes THEN the system SHALL display status messages in the user's selected language
3. WHEN voice synthesis features are used THEN the system SHALL display related messages in the user's selected language
4. WHEN user settings are saved or loaded THEN the system SHALL display messages in the user's selected language

### Requirement 3

**User Story:** As a user, I want the ProductNotifications page to display text in my preferred language, so that I can configure notifications easily.

#### Acceptance Criteria

1. WHEN the ProductNotifications page is loaded THEN the system SHALL display all text using i18n translations
2. WHEN notification type labels are displayed THEN the system SHALL show them in the user's selected language
3. WHEN notification operations succeed or fail THEN the system SHALL display messages in the user's selected language
4. WHEN notification records are viewed THEN the system SHALL display status labels in the user's selected language

### Requirement 4

**User Story:** As a user, I want the TeamManagement page to display text in my preferred language, so that I can manage team members easily.

#### Acceptance Criteria

1. WHEN the TeamManagement page is loaded THEN the system SHALL display all text using i18n translations
2. WHEN role labels are displayed THEN the system SHALL show them in the user's selected language
3. WHEN invitation status is displayed THEN the system SHALL show it in the user's selected language
4. WHEN team operations succeed or fail THEN the system SHALL display messages in the user's selected language

### Requirement 5

**User Story:** As a user, I want the GitHubApiTokens page to display text in my preferred language, so that I can manage tokens easily.

#### Acceptance Criteria

1. WHEN the GitHubApiTokens page is loaded THEN the system SHALL display all text using i18n translations
2. WHEN token status is displayed THEN the system SHALL show it in the user's selected language
3. WHEN token operations succeed or fail THEN the system SHALL display messages in the user's selected language

### Requirement 6

**User Story:** As a user, I want all notification configuration components to display text in my preferred language, so that I can configure notifications easily.

#### Acceptance Criteria

1. WHEN the BrowserPushConfig component is rendered THEN the system SHALL display all text using i18n translations
2. WHEN the EmailConfig component is rendered THEN the system SHALL display all text using i18n translations
3. WHEN the SlackConfig component is rendered THEN the system SHALL display all text using i18n translations
4. WHEN the DiscordConfig component is rendered THEN the system SHALL display all text using i18n translations
5. WHEN the TelegramConfig component is rendered THEN the system SHALL display all text using i18n translations
6. WHEN the WebHookConfig component is rendered THEN the system SHALL display all text using i18n translations
7. WHEN permission status messages are shown THEN the system SHALL display them in the user's selected language

### Requirement 7

**User Story:** As a user, I want the CurlImporter component to display text in my preferred language, so that I can import curl commands easily.

#### Acceptance Criteria

1. WHEN the CurlImporter modal is opened THEN the system SHALL display all text using i18n translations
2. WHEN curl import succeeds or fails THEN the system SHALL display messages in the user's selected language
3. WHEN curl format help is displayed THEN the system SHALL show it in the user's selected language

### Requirement 8

**User Story:** As a developer, I want all new translation keys to follow the existing namespace structure, so that translations remain maintainable.

#### Acceptance Criteria

1. WHEN adding new translation keys THEN the system SHALL follow the existing namespace structure
2. WHEN a translation key is added to zh-CN.json THEN the system SHALL also add the corresponding key to en-US.json
3. WHEN translation keys are organized THEN the system SHALL group them by page or component namespace

### Requirement 9

**User Story:** As a user, I want the PinnedProductsManagement page to display text in my preferred language, so that I can manage pinned products easily.

#### Acceptance Criteria

1. WHEN the PinnedProductsManagement page is loaded THEN the system SHALL display all text using i18n translations
2. WHEN product order is updated THEN the system SHALL display messages in the user's selected language
3. WHEN product is unpinned THEN the system SHALL display messages in the user's selected language

### Requirement 10

**User Story:** As a user, I want the DurationInput component to display text in my preferred language, so that I can configure time durations easily.

#### Acceptance Criteria

1. WHEN the DurationInput component is rendered THEN the system SHALL display all text using i18n translations
2. WHEN validation messages are shown THEN the system SHALL display them in the user's selected language
