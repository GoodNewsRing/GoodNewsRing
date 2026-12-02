# Requirements Document

## Introduction

本文档定义了对 GoodNewsRingWebPage 前端项目进行第二阶段 i18n（国际化）审计和修复的需求。第一阶段已完成 Messages 页面和部分组件的 i18n 改造，本阶段将继续完成剩余页面和组件的国际化工作。

## Glossary

- **i18n**: 国际化（Internationalization）的缩写，指软件支持多语言的能力
- **t函数**: react-i18next 提供的翻译函数，用于获取当前语言的翻译文本
- **翻译键**: 在翻译文件中定义的唯一标识符，用于映射到具体的翻译文本
- **硬编码文案**: 直接写在代码中的中文或英文字符串，未通过 i18n 系统管理

## Requirements

### Requirement 1

**User Story:** As a user, I want all metric-related pages to display text in my preferred language, so that I can manage metrics comfortably.

#### Acceptance Criteria

1. WHEN the MetricCreate page is loaded THEN the system SHALL display all text using i18n translations
2. WHEN the MetricEdit page is loaded THEN the system SHALL display all text using i18n translations
3. WHEN the MetricAlerts page is loaded THEN the system SHALL display all text using i18n translations
4. WHEN the MetricDetail page is loaded THEN the system SHALL display all text using i18n translations

### Requirement 2

**User Story:** As a user, I want all alert-related pages to display text in my preferred language, so that I can configure alerts easily.

#### Acceptance Criteria

1. WHEN the AlertCreate page is loaded THEN the system SHALL display all text using i18n translations
2. WHEN the AlertEdit page is loaded THEN the system SHALL display all text using i18n translations
3. WHEN alert success/error messages are shown THEN the system SHALL display them in the user's selected language

### Requirement 3

**User Story:** As a user, I want the ProductDashboard page to display text in my preferred language, so that I can monitor products effectively.

#### Acceptance Criteria

1. WHEN the ProductDashboard page is loaded THEN the system SHALL display all text using i18n translations
2. WHEN WebSocket connection status changes THEN the system SHALL display status messages in the user's selected language
3. WHEN voice synthesis features are used THEN the system SHALL display related messages in the user's selected language

### Requirement 4

**User Story:** As a user, I want the ProductNotifications page to display text in my preferred language, so that I can configure notifications easily.

#### Acceptance Criteria

1. WHEN the ProductNotifications page is loaded THEN the system SHALL display all text using i18n translations
2. WHEN notification operations succeed or fail THEN the system SHALL display messages in the user's selected language

### Requirement 5

**User Story:** As a developer, I want all new translation keys to follow the existing namespace structure, so that translations remain maintainable.

#### Acceptance Criteria

1. WHEN adding new translation keys THEN the system SHALL follow the existing namespace structure
2. WHEN a translation key is added to zh-CN.json THEN the system SHALL also add the corresponding key to en-US.json
