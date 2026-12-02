# Implementation Plan: i18n-remaining-pages

## Overview

This implementation plan addresses the internationalization of six remaining pages with hardcoded Chinese text: MetricCreate, MetricEdit, AlertCreate, AlertEdit, ProductCreate, and ProductEdit. The work will be done incrementally, starting with translation key additions, then page refactoring, and finally comprehensive testing.

## Tasks

- [x] 1. Add translation keys for Metric management pages
  - Add all required translation keys to zh-CN.json and en-US.json for MetricCreate and MetricEdit pages
  - Include form labels, placeholders, validation messages, button text, and system messages
  - Follow naming convention: `pages.metricCreate.*` and `pages.metricEdit.*`
  - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 4.1, 4.3, 6.1_

- [x] 1.1 Write property test for translation key completeness
  - **Property 5: Translation Key Completeness**
  - **Validates: Requirements 4.1, 4.3**

- [x] 2. Refactor MetricCreate.tsx to use translation keys
  - Replace all hardcoded Chinese text with t() function calls
  - Update page title, form labels, placeholders, validation messages, and buttons
  - Update dropdown options for data collection methods
  - Update success/error messages
  - Ensure all console.error messages use translated text or English
  - _Requirements: 1.1, 1.3, 1.4, 1.5, 4.2, 8.1, 8.2, 8.3, 8.4_

- [x] 2.1 Write property test for MetricCreate UI translation coverage
  - **Property 1: Complete UI Translation Coverage (MetricCreate)**
  - **Validates: Requirements 1.1**

- [x] 2.2 Write unit tests for MetricCreate validation messages
  - Test required field validation message in both languages
  - Test min/max length validation messages
  - Test dropdown selection validation
  - _Requirements: 1.3, 7.1, 7.2, 7.3_

- [x] 2.3 Write unit tests for MetricCreate success/error messages
  - Test create success message translation
  - Test create failure message translation
  - Test login required message translation
  - _Requirements: 1.4_

- [x] 3. Refactor MetricEdit.tsx to use translation keys
  - Replace all hardcoded Chinese text with t() function calls
  - Update page title, loading text, form labels, and buttons
  - Update success/error messages
  - Ensure all console.error messages use translated text or English
  - _Requirements: 1.2, 1.3, 1.4, 1.5, 4.2, 8.1, 8.2, 8.3, 8.4_

- [x] 3.1 Write property test for MetricEdit UI translation coverage
  - **Property 1: Complete UI Translation Coverage (MetricEdit)**
  - **Validates: Requirements 1.2**

- [x] 3.2 Write unit tests for MetricEdit backward compatibility
  - Test form submission still works after i18n changes
  - Test navigation still works after i18n changes
  - Test validation rules still apply after i18n changes
  - _Requirements: 8.1, 8.2, 8.3, 8.4_

- [x] 4. Checkpoint - Ensure metric pages work correctly
  - Manually test MetricCreate and MetricEdit in both languages
  - Verify no hardcoded Chinese text remains
  - Verify all functionality works as before
  - Ask user if questions arise

- [x] 5. Add translation keys for Alert management pages
  - Add all required translation keys to zh-CN.json and en-US.json for AlertCreate and AlertEdit pages
  - Include extensive form labels, placeholders, validation messages, template text, variable labels
  - Include voice type labels, audio type labels, trigger condition labels
  - Follow naming convention: `pages.alertCreate.*` and `pages.alertEdit.*`
  - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5, 4.1, 4.3, 6.1_

- [x] 6. Refactor AlertCreate.tsx to use translation keys
  - Replace all hardcoded Chinese text with t() function calls
  - Update page title, form labels, placeholders, and buttons
  - Update trigger condition labels and descriptions
  - Update alert type labels (speech/audio)
  - Update voice type selection labels
  - Update template system text
  - Update variable labels
  - Update all success/error messages
  - Ensure all console.error messages use translated text or English
  - _Requirements: 2.1, 2.3, 2.4, 2.5, 4.2, 8.1, 8.2, 8.3, 8.4_

- [x] 6.1 Write property test for AlertCreate UI translation coverage
  - **Property 1: Complete UI Translation Coverage (AlertCreate)**
  - **Validates: Requirements 2.1**

- [x] 6.2 Write property test for AlertCreate dropdown translations
  - **Property 4: Dropdown Option Translation**
  - **Validates: Requirements 2.5**

- [x] 6.3 Write unit tests for AlertCreate validation messages
  - Test required field validation in both languages
  - Test threshold validation messages
  - Test audio file validation messages
  - _Requirements: 2.3, 7.1, 7.2, 7.3_

- [x] 7. Refactor AlertEdit.tsx to use translation keys
  - Replace all hardcoded Chinese text with t() function calls
  - Update page title, loading text, form labels, and buttons
  - Update success/error messages
  - Ensure consistency with AlertCreate translations
  - _Requirements: 2.2, 2.3, 2.4, 2.5, 4.2, 8.1, 8.2, 8.3, 8.4_

- [x] 7.1 Write property test for AlertEdit UI translation coverage
  - **Property 1: Complete UI Translation Coverage (AlertEdit)**
  - **Validates: Requirements 2.2**

- [x] 8. Checkpoint - Ensure alert pages work correctly
  - Manually test AlertCreate and AlertEdit in both languages
  - Verify no hardcoded Chinese text remains
  - Verify all functionality works as before
  - Ask user if questions arise

- [x] 9. Add translation keys for Product management pages
  - Review existing translation keys in zh-CN.json and en-US.json
  - Add any missing translation keys for ProductCreate and ProductEdit
  - Most keys already exist, verify completeness
  - _Requirements: 3.1, 3.2, 3.3, 3.4, 4.1, 4.3, 6.1_

- [x] 10. Refactor ProductCreate.tsx to use translation keys
  - Review current implementation (mostly already translated)
  - Replace any remaining hardcoded Chinese text with t() function calls
  - Verify all console.error messages use translated text or English
  - _Requirements: 3.1, 3.3, 3.4, 4.2, 8.1, 8.2, 8.3, 8.4_

- [x] 10.1 Write property test for ProductCreate UI translation coverage
  - **Property 1: Complete UI Translation Coverage (ProductCreate)**
  - **Validates: Requirements 3.1**

- [x] 11. Refactor ProductEdit.tsx to use translation keys
  - Review current implementation (mostly already translated)
  - Replace any remaining hardcoded Chinese text with t() function calls
  - Verify all console.error messages use translated text or English
  - _Requirements: 3.2, 3.3, 3.4, 4.2, 8.1, 8.2, 8.3, 8.4_

- [x] 11.1 Write property test for ProductEdit UI translation coverage
  - **Property 1: Complete UI Translation Coverage (ProductEdit)**
  - **Validates: Requirements 3.2**

- [x] 12. Checkpoint - Ensure product pages work correctly
  - Manually test ProductCreate and ProductEdit in both languages
  - Verify no hardcoded Chinese text remains
  - Verify all functionality works as before
  - Ask user if questions arise

- [x] 13. Write property test for no hardcoded Chinese text
  - **Property 6: No Hardcoded Chinese Text**
  - Parse all six target page source files
  - Check for Chinese characters in JSX (excluding comments)
  - **Validates: Requirements 4.2**

- [x] 14. Write property test for reactive language switching
  - **Property 7: Reactive Language Switching**
  - Test language switching on all six pages
  - Verify text updates without page reload
  - **Validates: Requirements 5.2**

- [x] 15. Write property test for form state preservation
  - **Property 8: Form State Preservation During Language Switch**
  - Test on MetricCreate, AlertCreate, ProductCreate
  - Fill form, switch language, verify values unchanged
  - **Validates: Requirements 5.3**

- [x] 16. Write property test for translation key naming convention
  - **Property 9: Translation Key Naming Convention**
  - Parse translation files
  - Verify all new keys follow `pages.{pageName}.*` pattern
  - Verify common keys are reused appropriately
  - **Validates: Requirements 6.1, 6.2**

- [x] 17. Write property test for backward compatibility
  - **Property 10: Backward Compatibility Preservation**
  - Test form submission on all pages
  - Test navigation on all pages
  - Test validation rules on all pages
  - Test API calls are unchanged
  - **Validates: Requirements 8.1, 8.2, 8.3, 8.4**

- [x] 18. Final verification and cleanup
  - Run all tests and ensure they pass
  - Manually test all six pages in both languages
  - Verify language switching works smoothly
  - Verify no console errors or warnings
  - Update any documentation if needed
  - _Requirements: All_

## Notes

- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation
- Property tests validate universal correctness properties
- Unit tests validate specific examples and edge cases
- The implementation follows the established i18n pattern from previous phases
- All pages already have `useTranslation` hook imported, simplifying refactoring
- Translation keys should follow the existing namespace structure
- Common translations (back, cancel, save) should reuse existing `common.*` keys
