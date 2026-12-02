# Requirements Document

## Introduction

为捷音坊（GoodNewsRing）前端应用添加国际化（i18n）支持，使应用能够支持多语言切换，初期支持中文和英文两种语言。

## Glossary

- **I18n_Service**: 国际化服务，负责管理语言资源和翻译
- **Language_Switcher**: 语言切换器，允许用户切换界面语言
- **Translation_Key**: 翻译键，用于标识需要翻译的文本
- **Locale**: 语言区域设置，如 zh-CN、en-US

## Requirements

### Requirement 1: 国际化基础设施

**User Story:** As a 开发者, I want 建立国际化基础设施, so that 应用可以支持多语言。

#### Acceptance Criteria

1. THE System SHALL use react-i18next library for internationalization
2. THE System SHALL support at least two languages: Chinese (zh-CN) and English (en-US)
3. THE System SHALL store language preference in localStorage
4. WHEN the application loads, THE System SHALL detect and apply the user's preferred language
5. THE System SHALL provide a default language (zh-CN) when no preference is set

### Requirement 2: 语言切换功能

**User Story:** As a 用户, I want 切换界面语言, so that 我可以使用我熟悉的语言。

#### Acceptance Criteria

1. THE Language_Switcher SHALL be accessible from the application header
2. WHEN a user selects a different language, THE System SHALL immediately update all visible text
3. WHEN a user changes language, THE System SHALL persist the preference to localStorage
4. THE Language_Switcher SHALL display the current language clearly

### Requirement 3: 页面文本国际化

**User Story:** As a 用户, I want 所有页面文本都支持多语言, so that 我可以完全使用我选择的语言。

#### Acceptance Criteria

1. THE System SHALL translate all static text in the following pages:
   - Login page
   - Dashboard page
   - Products list page
   - Product detail page
   - Terms page
   - Privacy page
   - All other existing pages
2. THE System SHALL translate all button labels, form labels, and placeholder text
3. THE System SHALL translate all error messages and success messages
4. THE System SHALL translate navigation menu items

### Requirement 4: Ant Design 组件国际化

**User Story:** As a 用户, I want Ant Design 组件也支持多语言, so that 日期选择器、分页等组件显示正确的语言。

#### Acceptance Criteria

1. THE System SHALL configure Ant Design's ConfigProvider with the correct locale
2. WHEN language changes, THE System SHALL update Ant Design component locale
3. THE System SHALL support Chinese and English locales for all Ant Design components

### Requirement 5: 动态内容处理

**User Story:** As a 开发者, I want 处理动态内容的国际化, so that 包含变量的文本也能正确翻译。

#### Acceptance Criteria

1. THE System SHALL support interpolation in translation strings (e.g., "Welcome, {{name}}")
2. THE System SHALL support pluralization rules for different languages
3. THE System SHALL handle missing translations gracefully by falling back to the key or default language
