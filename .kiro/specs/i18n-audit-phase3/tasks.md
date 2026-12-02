# Implementation Plan

- [x] 1. Add translation keys for AlertCreate and AlertEdit pages
  - [x] 1.1 Add alertCreate namespace to locale files
    - Add Chinese translations for AlertCreate page messages
    - Include trigger descriptions, voice settings, form labels, operation messages
    - Add corresponding English translations
    - _Requirements: 1.1, 1.3, 1.4, 8.1, 8.2_
  - [x] 1.2 Add alertEdit namespace to locale files
    - Add Chinese translations for AlertEdit page messages
    - Add corresponding English translations
    - _Requirements: 1.2, 8.1, 8.2_

- [x] 2. Refactor AlertCreate and AlertEdit pages to use i18n
  - [x] 2.1 Refactor AlertCreate.tsx
    - Import useTranslation hook
    - Replace all hardcoded Chinese strings with t() calls
    - _Requirements: 1.1, 1.3, 1.4_
  - [x] 2.2 Refactor AlertEdit.tsx
    - Import useTranslation hook
    - Replace all hardcoded Chinese strings with t() calls
    - _Requirements: 1.2_
  - [x] 2.3 Write property test for translation key parity
    - **Property 1: Translation Key Parity**
    - **Validates: Requirements 8.2**

- [x] 3. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 4. Add translation keys for ProductDashboard page
  - [x] 4.1 Add productDashboard namespace to locale files
    - Add Chinese translations for ProductDashboard page messages
    - Include voice synthesis, settings, data loading messages
    - Add corresponding English translations
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 8.1, 8.2_

- [x] 5. Refactor ProductDashboard page to use i18n
  - [x] 5.1 Refactor ProductDashboard.tsx
    - Import useTranslation hook
    - Replace all hardcoded Chinese strings with t() calls
    - _Requirements: 2.1, 2.2, 2.3, 2.4_

- [x] 6. Add translation keys for ProductNotifications page
  - [x] 6.1 Add productNotifications namespace to locale files
    - Add Chinese translations for notification types (企业微信, 钉钉群, etc.)
    - Add trigger type labels (任意变化, 绝对阈值, 相对阈值)
    - Add status labels (待发送, 成功, 失败, 重试中)
    - Add corresponding English translations
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 8.1, 8.2_

- [x] 7. Refactor ProductNotifications page to use i18n
  - [x] 7.1 Refactor ProductNotifications.tsx
    - Import useTranslation hook
    - Replace all hardcoded Chinese strings with t() calls
    - _Requirements: 3.1, 3.2, 3.3, 3.4_

- [x] 8. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 9. Add translation keys for TeamManagement page
  - [x] 9.1 Add teamManagement namespace to locale files
    - Add Chinese translations for role labels (所有者, 管理员, 成员)
    - Add invitation status labels (待处理, 已接受, 已拒绝, 已过期, 已取消)
    - Add table column titles and operation messages
    - Add corresponding English translations
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 8.1, 8.2_

- [x] 10. Refactor TeamManagement page to use i18n
  - [x] 10.1 Refactor TeamManagement.tsx
    - Import useTranslation hook
    - Replace all hardcoded Chinese strings with t() calls
    - _Requirements: 4.1, 4.2, 4.3, 4.4_

- [x] 11. Add translation keys for GitHubApiTokens page
  - [x] 11.1 Add githubApiTokens namespace to locale files
    - Add Chinese translations for token status labels (有效, 失效, 测试中, 未测试)
    - Add statistic card titles and usage instructions
    - Add operation messages
    - Add corresponding English translations
    - _Requirements: 5.1, 5.2, 5.3, 8.1, 8.2_

- [x] 12. Refactor GitHubApiTokens page to use i18n
  - [x] 12.1 Refactor GitHubApiTokens.tsx
    - Import useTranslation hook
    - Replace all hardcoded Chinese strings with t() calls
    - _Requirements: 5.1, 5.2, 5.3_

- [x] 13. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 14. Add translation keys for notification config components
  - [x] 14.1 Add browserPushConfig namespace to locale files
    - Add Chinese translations for permission status messages
    - Add form labels and variable placeholders
    - Add corresponding English translations
    - _Requirements: 6.1, 6.7, 8.1, 8.2_
  - [x] 14.2 Add emailConfig namespace to locale files
    - Add Chinese translations for form labels and variable placeholders
    - Add corresponding English translations
    - _Requirements: 6.2, 8.1, 8.2_
  - [x] 14.3 Add slackConfig namespace to locale files
    - Add Chinese translations for Webhook URL help text
    - Add form labels and variable placeholders
    - Add corresponding English translations
    - _Requirements: 6.3, 8.1, 8.2_
  - [x] 14.4 Add discordConfig namespace to locale files
    - Add Chinese translations for Webhook URL help text
    - Add Embed title and color configuration labels
    - Add form labels and variable placeholders
    - Add corresponding English translations
    - _Requirements: 6.4, 8.1, 8.2_
  - [x] 14.5 Add telegramConfig namespace to locale files
    - Add Chinese translations for Bot Token and Chat ID help text
    - Add form labels and variable placeholders
    - Add corresponding English translations
    - _Requirements: 6.5, 8.1, 8.2_
  - [x] 14.6 Add webhookConfig namespace to locale files
    - Add Chinese translations for security tips
    - Add HTTP method labels and custom header configuration
    - Add form labels and variable placeholders
    - Add corresponding English translations
    - _Requirements: 6.6, 8.1, 8.2_

- [x] 15. Refactor notification config components to use i18n
  - [x] 15.1 Refactor BrowserPushConfig.tsx
    - Import useTranslation hook
    - Replace all hardcoded Chinese strings with t() calls
    - _Requirements: 6.1, 6.7_
  - [x] 15.2 Refactor EmailConfig.tsx
    - Import useTranslation hook
    - Replace all hardcoded Chinese strings with t() calls
    - _Requirements: 6.2_
  - [x] 15.3 Refactor SlackConfig.tsx
    - Import useTranslation hook
    - Replace all hardcoded Chinese strings with t() calls
    - _Requirements: 6.3_
  - [x] 15.4 Refactor DiscordConfig.tsx
    - Import useTranslation hook
    - Replace all hardcoded Chinese strings with t() calls
    - _Requirements: 6.4_
  - [x] 15.5 Refactor TelegramConfig.tsx
    - Import useTranslation hook
    - Replace all hardcoded Chinese strings with t() calls
    - _Requirements: 6.5_
  - [x] 15.6 Refactor WebHookConfig.tsx
    - Import useTranslation hook
    - Replace all hardcoded Chinese strings with t() calls
    - _Requirements: 6.6_

- [x] 16. Add translation keys for CurlImporter component
  - [x] 16.1 Add curlImporter namespace to locale files
    - Add Chinese translations for button text, modal content, help text
    - Add operation messages
    - Add corresponding English translations
    - _Requirements: 7.1, 7.2, 7.3, 8.1, 8.2_

- [x] 17. Refactor CurlImporter component to use i18n
  - [x] 17.1 Refactor CurlImporter.tsx
    - Import useTranslation hook
    - Replace all hardcoded Chinese strings with t() calls
    - _Requirements: 7.1, 7.2, 7.3_

- [x] 18. Add translation keys for PinnedProductsManagement page
  - [x] 18.1 Add pinnedProducts namespace to locale files
    - Add Chinese translations for page title and description
    - Add empty state messages and button text
    - Add tooltips and operation messages
    - Add corresponding English translations
    - _Requirements: 9.1, 9.2, 9.3, 8.1, 8.2_

- [x] 19. Refactor PinnedProductsManagement page to use i18n
  - [x] 19.1 Refactor PinnedProductsManagement.tsx
    - Import useTranslation hook
    - Replace all hardcoded Chinese strings with t() calls
    - _Requirements: 9.1, 9.2, 9.3_

- [x] 20. Add translation keys for DurationInput component
  - [x] 20.1 Add durationInput namespace to locale files
    - Add Chinese translations for validation messages
    - Add corresponding English translations
    - _Requirements: 10.1, 10.2, 8.1, 8.2_

- [x] 21. Refactor DurationInput component to use i18n
  - [x] 21.1 Refactor DurationInput.tsx
    - Import useTranslation hook
    - Replace all hardcoded Chinese strings with t() calls
    - _Requirements: 10.1, 10.2_

- [x] 22. Final Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.
