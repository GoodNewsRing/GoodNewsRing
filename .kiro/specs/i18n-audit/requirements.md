# Requirements Document

## Introduction

本文档定义了对 GoodNewsRingWebPage 前端项目进行全面 i18n（国际化）审计和修复的需求。目标是确保所有页面、组件中的用户可见文案都通过 i18n 系统进行管理，支持中英文切换。

## Glossary

- **i18n**: 国际化（Internationalization）的缩写，指软件支持多语言的能力
- **t函数**: react-i18next 提供的翻译函数，用于获取当前语言的翻译文本
- **翻译键**: 在翻译文件中定义的唯一标识符，用于映射到具体的翻译文本
- **硬编码文案**: 直接写在代码中的中文或英文字符串，未通过 i18n 系统管理

## Requirements

### Requirement 1

**User Story:** As a user, I want all UI text to be displayed in my preferred language, so that I can use the application comfortably regardless of my language preference.

#### Acceptance Criteria

1. WHEN a user switches language THEN the system SHALL display all visible text in the selected language
2. WHEN the Messages page is loaded THEN the system SHALL display all text using i18n translations
3. WHEN any page contains hardcoded Chinese text THEN the system SHALL replace it with i18n translation calls

### Requirement 2

**User Story:** As a developer, I want consistent i18n key naming conventions, so that translations are easy to maintain and extend.

#### Acceptance Criteria

1. WHEN adding new translation keys THEN the system SHALL follow the existing namespace structure (e.g., `messages.title`, `messages.markAsRead`)
2. WHEN a translation key is added to zh-CN.json THEN the system SHALL also add the corresponding key to en-US.json
3. WHEN translation keys are organized THEN the system SHALL group them by page or component namespace

### Requirement 3

**User Story:** As a user, I want error messages and success notifications to be displayed in my preferred language, so that I can understand system feedback.

#### Acceptance Criteria

1. WHEN an error occurs THEN the system SHALL display the error message in the user's selected language
2. WHEN an operation succeeds THEN the system SHALL display the success message in the user's selected language
3. WHEN a confirmation dialog appears THEN the system SHALL display all dialog text in the user's selected language

### Requirement 4

**User Story:** As a user, I want all form labels, placeholders, and validation messages to be in my preferred language, so that I can fill out forms correctly.

#### Acceptance Criteria

1. WHEN a form is displayed THEN the system SHALL show all labels in the user's selected language
2. WHEN a form field has a placeholder THEN the system SHALL display the placeholder in the user's selected language
3. WHEN form validation fails THEN the system SHALL display validation messages in the user's selected language

### Requirement 5

**User Story:** As a user, I want all page titles, section headers, and navigation items to be in my preferred language, so that I can navigate the application easily.

#### Acceptance Criteria

1. WHEN a page is loaded THEN the system SHALL display the page title in the user's selected language
2. WHEN a card or section has a title THEN the system SHALL display it in the user's selected language
3. WHEN pagination information is shown THEN the system SHALL display it in the user's selected language
