# Implementation Plan: i18n Final Audit and Fixes

## Overview

This implementation plan completes the internationalization (i18n) of the GoodNewsRing web application by addressing remaining gaps from Phases 1-3. The approach follows three phases: audit all pages to identify issues, add missing translation keys to locale files, and refactor pages to use translations. Priority is given to ProductMetrics page and admin pages which have extensive hardcoded Chinese text.

## Tasks

- [x] 1. Conduct comprehensive i18n audit
  - Scan all page components to identify hardcoded Chinese text
  - Identify pages missing useTranslation hook
  - Create audit report documenting all issues
  - _Requirements: 4.1, 4.2, 4.4_

- [x] 2. Add translation keys for ProductMetrics page
  - [x] 2.1 Add productMetrics namespace to locale files
    - Add Chinese translations for page title, description, buttons
    - Add table column headers (name, type, unit, status, createdAt, actions)
    - Add statistic card titles (total, enabled, disabled)
    - Add metric type labels (githubStar, githubFork, githubWatch, githubIssue, githubPr, httpApi, custom)
    - Add action labels (view, edit, delete, configure)
    - Add status labels (enabled, disabled)
    - Add messages (deleteConfirm, deleteDescription, deleteSuccess, deleteFailed, statusUpdateSuccess, statusUpdateFailed, fetchFailed)
    - Add empty state text and pagination text
    - Add corresponding English translations
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 1.6, 1.7, 1.8, 8.1, 8.2, 8.3, 8.4, 8.5, 8.6, 8.7, 8.8_

- [x] 3. Refactor ProductMetrics page to use i18n
  - [x] 3.1 Import useTranslation hook in ProductMetrics.tsx
    - Add import statement for useTranslation from react-i18next
    - Initialize translation function with const { t } = useTranslation()
    - _Requirements: 1.1_
  
  - [x] 3.2 Replace hardcoded text with translation calls
    - Replace page title and description
    - Replace button labels (创建指标)
    - Replace table column headers
    - Replace statistic card titles
    - Replace metric type tag text
    - Replace action button tooltips
    - Replace confirmation dialog text
    - Replace status labels (启用/禁用)
    - Replace all message.error() and message.success() calls
    - Replace pagination text and empty state text
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 1.6, 1.7, 1.8_

- [x] 3.3 Write property test for ProductMetrics translation completeness
  - **Property 1: Translation Key Parity**
  - **Validates: Requirements 3.1, 4.3, 8.1, 8.2, 8.3, 8.4, 8.5, 8.6, 8.7, 8.8**

- [x] 4. Checkpoint - Verify ProductMetrics page
  - Ensure ProductMetrics page displays correctly in both languages
  - Ensure no hardcoded Chinese text remains
  - Ensure all tests pass, ask the user if questions arise

- [x] 5. Add translation keys for AdminDashboard page
  - [x] 5.1 Add adminDashboard namespace to locale files
    - Add Chinese translations for page title and welcome message
    - Add quick action cards (users, tasks) with titles, descriptions, and stats
    - Add statistic labels (totalUsers, activeUsers, bannedUsers, adminUsers, totalTasks, activeTasks, errorTasks, todayExecutions)
    - Add error messages
    - Add corresponding English translations
    - _Requirements: 2.1, 8.1, 8.2, 8.3, 8.4, 8.5, 8.6, 8.7, 8.8_

- [x] 6. Refactor AdminDashboard page to use i18n
  - [x] 6.1 Import useTranslation hook and replace all hardcoded text
    - Add useTranslation import and initialization
    - Replace page title and welcome message
    - Replace quick action card text
    - Replace statistic labels
    - Replace error messages
    - _Requirements: 2.1_

- [x] 7. Add translation keys for UserManagement page
  - [x] 7.1 Add userManagement namespace to locale files
    - Add Chinese translations for page title and search placeholder
    - Add status filter options (all, active, banned, admin)
    - Add table column headers (username, email, role, status, lastLogin, createdAt, actions)
    - Add role labels (admin, user)
    - Add status labels (active, banned)
    - Add action labels (ban, unban, makeAdmin, removeAdmin, refresh)
    - Add statistic labels (totalUsers, activeUsers, bannedUsers, adminUsers)
    - Add confirmation messages and success/error messages
    - Add corresponding English translations
    - _Requirements: 2.2, 8.1, 8.2, 8.3, 8.4, 8.5, 8.6, 8.7, 8.8_

- [x] 8. Refactor UserManagement page to use i18n
  - [x] 8.1 Import useTranslation hook and replace all hardcoded text
    - Add useTranslation import and initialization
    - Replace page title and search placeholder
    - Replace status filter options
    - Replace table column headers
    - Replace role and status labels
    - Replace action button labels
    - Replace statistic labels
    - Replace all confirmation dialogs and messages
    - _Requirements: 2.2_

- [x] 9. Add translation keys for ScheduledTaskManagement and ScheduledTaskDetail pages
  - [x] 9.1 Add scheduledTasks namespace to locale files
    - Add Chinese translations for management page (title, filters, table headers)
    - Add detail page translations (title, sections, fields)
    - Add task type labels (github, custom)
    - Add status labels (active, inactive, error, success, failed, running)
    - Add action labels (view, edit, run, pause, resume, delete, viewLogs, refresh)
    - Add statistic labels (totalTasks, activeTasks, errorTasks, todayExecutions, todaySuccesses, totalExecutions, successCount, errorCount)
    - Add field labels (name, type, description, cronExpr, status, config, lastRun, nextRun, createdAt, updatedAt)
    - Add confirmation messages and success/error messages
    - Add log-related translations (title, status, startTime, endTime, duration, output, error, viewDetails)
    - Add corresponding English translations
    - _Requirements: 2.3, 2.4, 8.1, 8.2, 8.3, 8.4, 8.5, 8.6, 8.7, 8.8_

- [x] 10. Refactor ScheduledTaskManagement page to use i18n
  - [x] 10.1 Import useTranslation hook and replace all hardcoded text
    - Add useTranslation import and initialization
    - Replace page title and filter labels
    - Replace table column headers
    - Replace task type and status labels
    - Replace action button labels
    - Replace statistic labels
    - Replace all confirmation dialogs and messages
    - _Requirements: 2.3_

- [x] 11. Refactor ScheduledTaskDetail page to use i18n
  - [x] 11.1 Import useTranslation hook and replace all hardcoded text
    - Add useTranslation import and initialization
    - Replace page title and section headers
    - Replace field labels in descriptions
    - Replace action button labels
    - Replace log table headers
    - Replace all messages
    - _Requirements: 2.4_

- [x] 12. Checkpoint - Verify admin pages
  - Ensure all admin pages display correctly in both languages
  - Ensure no hardcoded Chinese text remains
  - Ensure all tests pass, ask the user if questions arise

- [x] 13. Add translation keys for GitHubTaskHistory page
  - [x] 13.1 Add githubTaskHistory namespace to locale files
    - Add Chinese translations for page title and description
    - Add table column headers (taskName, status, startTime, endTime, duration, actions)
    - Add status labels (success, failed, running)
    - Add action labels (viewDetails, delete, refresh, back)
    - Add statistic labels (totalExecutions, successCount, errorCount, successRate)
    - Add detail modal translations (title, basicInfo, output, error, noOutput, noError)
    - Add confirmation messages and success/error messages
    - Add corresponding English translations
    - _Requirements: 2.5, 8.1, 8.2, 8.3, 8.4, 8.5, 8.6, 8.7, 8.8_

- [x] 14. Refactor GitHubTaskHistory page to use i18n
  - [x] 14.1 Import useTranslation hook and replace all hardcoded text
    - Add useTranslation import and initialization
    - Replace page title and description
    - Replace table column headers
    - Replace status labels
    - Replace action button labels
    - Replace statistic labels
    - Replace detail modal content
    - Replace all confirmation dialogs and messages
    - _Requirements: 2.5_

- [x] 14.2 Write property test for admin pages translation completeness
  - **Property 1: Translation Key Parity**
  - **Validates: Requirements 3.1, 4.3, 8.1, 8.2, 8.3, 8.4, 8.5, 8.6, 8.7, 8.8**

- [x] 15. Verify and fix missing translation keys across all pages
  - [x] 15.1 Scan all pages for translation key references
    - Use grep to find all t('...') calls in the codebase
    - Extract all translation keys being used
    - _Requirements: 3.1, 4.3_
  
  - [x] 15.2 Validate all keys exist in both locale files
    - Check each key exists in zh-CN.json
    - Check each key exists in en-US.json
    - Document any missing keys
    - _Requirements: 3.1, 4.3_
  
  - [x] 15.3 Add any missing translation keys
    - Add missing keys to zh-CN.json with Chinese translations
    - Add missing keys to en-US.json with English translations
    - _Requirements: 3.1, 3.4_

- [x] 15.4 Write property test for no raw translation keys displayed
  - **Property 2: No Raw Translation Keys Displayed**
  - **Validates: Requirements 3.3**

- [x] 15.5 Write property test for translation key naming convention
  - **Property 3: Translation Key Naming Convention**
  - **Validates: Requirements 5.1**

- [x] 16. Verify breadcrumb translations
  - [x] 16.1 Check breadcrumb component implementation
    - Verify Breadcrumb component uses translation function
    - Verify all breadcrumb labels are translated
    - _Requirements: 4.5_
  
  - [x] 16.2 Test breadcrumbs on all pages
    - Manually test breadcrumbs display correctly in Chinese
    - Manually test breadcrumbs display correctly in English
    - Verify no raw translation keys appear
    - _Requirements: 4.5_

- [x] 16.3 Write property test for breadcrumb translation correctness
  - **Property 6: Breadcrumb Translation Correctness**
  - **Validates: Requirements 4.5**

- [x] 17. Implement and test language switching functionality
  - [x] 17.1 Verify language switcher component
    - Ensure language switcher is accessible on all pages
    - Verify it updates i18n language setting
    - _Requirements: 6.1_
  
  - [x] 17.2 Write property test for language switching completeness
    - **Property 4: Language Switching Completeness**
    - **Validates: Requirements 6.1, 6.3, 6.4**
  
  - [x] 17.3 Write property test for language preference persistence
    - **Property 5: Language Preference Persistence**
    - **Validates: Requirements 6.2**

- [x] 18. Final comprehensive testing
  - [x] 18.1 Run all property-based tests
    - Execute all property tests with 100+ iterations
    - Verify all properties pass
    - _Requirements: 7.2_
  
  - [x] 18.2 Run all existing unit tests
    - Execute full test suite
    - Verify no regressions introduced
    - _Requirements: 7.1, 7.2, 7.3, 7.4_
  
  - [x] 18.3 Manual testing of all pages
    - Test ProductMetrics page in both languages
    - Test all admin pages in both languages
    - Test language switching on each page
    - Verify no translation keys visible in UI
    - Verify all dynamic content is translated
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 1.6, 1.7, 1.8, 2.1, 2.2, 2.3, 2.4, 2.5, 3.3, 6.1_

- [x] 19. Final checkpoint - Ensure all tests pass
  - Ensure all property-based tests pass
  - Ensure all unit tests pass
  - Ensure no hardcoded Chinese text remains in any page
  - Ensure language switching works correctly on all pages
  - Ask the user if questions arise

## Notes

- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation
- Property tests validate universal correctness properties
- Unit tests validate specific examples and edge cases
- The audit phase (task 1) informs all subsequent implementation tasks
- Translation keys should be added before refactoring components to avoid displaying raw keys
- All admin pages require administrator authentication to test
