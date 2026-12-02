# Requirements Document

## Introduction

This specification addresses the completion of internationalization (i18n) implementation for the GoodNewsRing web application. While Phases 1-3 have internationalized many pages, critical issues remain: missing translation keys causing i18n keys to display instead of translated text, incomplete page coverage (notably ProductMetrics and all admin pages), and the need for systematic verification across all components. This feature will conduct a comprehensive audit and fix all remaining i18n issues to ensure a fully bilingual application.

## Glossary

- **i18n**: Internationalization - the process of designing software to support multiple languages
- **Translation_Key**: A unique identifier used to retrieve translated text (e.g., "apiDocs.title")
- **Locale_File**: JSON files containing translations for each language (zh-CN.json, en-US.json)
- **Hardcoded_Text**: Text written directly in source code rather than retrieved from translation files
- **Namespace**: A grouping of related translation keys (e.g., "productMetrics", "adminDashboard")
- **useTranslation_Hook**: React hook from react-i18next that provides translation function
- **Translation_Function**: The `t()` function that retrieves translated text for a given key
- **Page_Component**: A React component representing a full page in the application
- **Admin_Page**: Pages under /admin route requiring administrator privileges

## Requirements

### Requirement 1: Complete ProductMetrics Page Internationalization

**User Story:** As a user, I want the ProductMetrics page to display in my selected language, so that I can understand all metrics information regardless of language preference.

#### Acceptance Criteria

1. WHEN viewing the ProductMetrics page, THE System SHALL display all page titles in the selected language
2. WHEN viewing the ProductMetrics page, THE System SHALL display all table column headers in the selected language
3. WHEN viewing the ProductMetrics page, THE System SHALL display all button labels in the selected language
4. WHEN viewing the ProductMetrics page, THE System SHALL display all status messages in the selected language
5. WHEN viewing the ProductMetrics page, THE System SHALL display all metric type tags in the selected language
6. WHEN viewing the ProductMetrics page, THE System SHALL display all statistic card titles in the selected language
7. WHEN viewing the ProductMetrics page, THE System SHALL display all tooltip text in the selected language
8. WHEN viewing the ProductMetrics page, THE System SHALL display all confirmation dialog text in the selected language

### Requirement 2: Complete Admin Pages Internationalization

**User Story:** As an administrator, I want all admin pages to display in my selected language, so that I can manage the system effectively in my preferred language.

#### Acceptance Criteria

1. WHEN viewing AdminDashboard page, THE System SHALL display all text content in the selected language
2. WHEN viewing UserManagement page, THE System SHALL display all text content in the selected language
3. WHEN viewing ScheduledTaskManagement page, THE System SHALL display all text content in the selected language
4. WHEN viewing ScheduledTaskDetail page, THE System SHALL display all text content in the selected language
5. WHEN viewing GitHubTaskHistory page, THE System SHALL display all text content in the selected language

### Requirement 3: Fix Missing Translation Keys

**User Story:** As a user, I want to see properly translated text instead of translation keys, so that the application appears professional and usable.

#### Acceptance Criteria

1. WHEN a translation key is referenced in code, THE System SHALL ensure the key exists in both zh-CN.json and en-US.json
2. WHEN a translation key is missing from a locale file, THE System SHALL be identified during audit
3. WHEN displaying any page, THE System SHALL never show raw translation keys (e.g., "apiDocs.title") to users
4. WHEN adding new translation keys, THE System SHALL add them to both language files simultaneously

### Requirement 4: Systematic Audit of All Pages

**User Story:** As a developer, I want a comprehensive audit of all pages and components, so that I can ensure complete i18n coverage.

#### Acceptance Criteria

1. WHEN conducting the audit, THE System SHALL identify all pages with hardcoded Chinese text
2. WHEN conducting the audit, THE System SHALL identify all pages missing useTranslation hook
3. WHEN conducting the audit, THE System SHALL verify all translation keys exist in both locale files
4. WHEN conducting the audit, THE System SHALL create a checklist of all pages requiring fixes
5. WHEN conducting the audit, THE System SHALL verify breadcrumb translations are working correctly

### Requirement 5: Ensure Translation Key Consistency

**User Story:** As a developer, I want consistent translation key naming and structure, so that the codebase is maintainable and scalable.

#### Acceptance Criteria

1. WHEN creating translation keys, THE System SHALL follow the namespace.key naming convention
2. WHEN creating translation keys, THE System SHALL group related keys under appropriate namespaces
3. WHEN creating translation keys, THE System SHALL use descriptive key names that indicate their purpose
4. WHEN creating translation keys for similar content across pages, THE System SHALL reuse common keys where appropriate

### Requirement 6: Verify Language Switching Functionality

**User Story:** As a user, I want language switching to work correctly on all pages, so that I can seamlessly switch between Chinese and English.

#### Acceptance Criteria

1. WHEN switching language on any page, THE System SHALL update all text content to the selected language
2. WHEN switching language, THE System SHALL persist the language preference
3. WHEN switching language, THE System SHALL update dynamic content (table data, messages) in the selected language
4. WHEN switching language, THE System SHALL update all form labels and placeholders in the selected language

### Requirement 7: Maintain Existing Functionality

**User Story:** As a developer, I want all existing functionality to remain intact after i18n fixes, so that no regressions are introduced.

#### Acceptance Criteria

1. WHEN i18n changes are applied, THE System SHALL maintain all existing page functionality
2. WHEN i18n changes are applied, THE System SHALL pass all existing property-based tests
3. WHEN i18n changes are applied, THE System SHALL maintain all existing API integrations
4. WHEN i18n changes are applied, THE System SHALL maintain all existing routing and navigation

### Requirement 8: Translation Completeness

**User Story:** As a user, I want complete translations for all UI elements, so that I have a fully localized experience.

#### Acceptance Criteria

1. THE Locale_Files SHALL contain translations for all page titles and descriptions
2. THE Locale_Files SHALL contain translations for all form labels and placeholders
3. THE Locale_Files SHALL contain translations for all button labels and action text
4. THE Locale_Files SHALL contain translations for all error messages and success notifications
5. THE Locale_Files SHALL contain translations for all table column headers and empty states
6. THE Locale_Files SHALL contain translations for all status labels and tags
7. THE Locale_Files SHALL contain translations for all tooltip and help text
8. THE Locale_Files SHALL contain translations for all confirmation dialog text
