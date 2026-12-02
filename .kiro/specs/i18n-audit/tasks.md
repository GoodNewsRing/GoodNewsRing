# Implementation Plan

- [x] 1. Add Messages page translation keys to locale files
  - [x] 1.1 Add messages namespace to zh-CN.json
    - Add all Chinese translations for Messages page
    - Include page title, buttons, status tags, dialogs, pagination
    - _Requirements: 1.2, 2.1, 2.3_
  - [x] 1.2 Add messages namespace to en-US.json
    - Add corresponding English translations
    - Ensure all keys match zh-CN.json
    - _Requirements: 2.2_
  - [x] 1.3 Write property test for translation key parity
    - **Property 1: Translation Key Parity**
    - **Validates: Requirements 2.2**

- [x] 2. Refactor Messages.tsx to use i18n
  - [x] 2.1 Import useTranslation hook and replace hardcoded text
    - Replace all hardcoded Chinese strings with t() calls
    - Use interpolation for dynamic values (pagination)
    - _Requirements: 1.2, 1.3, 3.1, 3.2, 3.3, 5.1, 5.3_
  - [x] 2.2 Write property test for language switch consistency
    - **Property 2: Language Switch Consistency**
    - **Validates: Requirements 1.1**

- [x] 3. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 4. Audit and fix other pages with hardcoded text
  - [x] 4.1 Audit remaining pages for hardcoded Chinese text
    - Scan all .tsx files in src/pages and src/components
    - Document any hardcoded text found
    - _Requirements: 1.3_
  - [x] 4.2 Add missing translation keys and refactor identified pages
    - Add translation keys for any hardcoded text found
    - Refactor components to use t() function
    - _Requirements: 1.1, 2.1, 2.2, 2.3_
  - [x] 4.3 Write property test for namespace structure compliance
    - **Property 3: Namespace Structure Compliance**
    - **Validates: Requirements 2.1, 2.3**

- [x] 5. Final Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.
