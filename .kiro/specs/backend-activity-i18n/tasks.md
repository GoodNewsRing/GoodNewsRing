# Implementation Plan: Backend Activity I18n

## Overview

This implementation plan converts backend-generated activity messages from hardcoded Chinese text to translation keys, enabling proper internationalization through the frontend i18n system. The changes are minimal and focused on three main areas: backend translation key generation, frontend translation application, and translation file updates.

## Tasks

- [x] 1. Update backend to generate translation keys
  - [x] 1.1 Modify dashboard_handler.go to use translation keys
    - Replace hardcoded Chinese text with translation keys in getRecentActivity function
    - Update "创建了新产品" to "activity.productCreated" for product_created type
    - Update "创建了新指标" to "activity.metricCreated" for metric_created type
    - Update "上报了指标数据" to "activity.metricReported" for metric_reported type
    - _Requirements: 1.1, 1.2, 1.3_
  
  - [x] 1.2 Write unit tests for backend translation keys
    - Test that product_created activities return "activity.productCreated"
    - Test that metric_created activities return "activity.metricCreated"
    - Test that metric_reported activities return "activity.metricReported"
    - _Requirements: 1.1, 1.2, 1.3_
  
  - [x] 1.3 Write property test for translation key format
    - **Property 1: Backend Translation Key Generation**
    - **Validates: Requirements 1.1, 1.2, 1.3**
  
  - [x] 1.4 Write property test for API structure preservation
    - **Property 2: API Structure Preservation**
    - **Validates: Requirements 1.4, 1.5, 4.1, 4.2, 4.3**

- [x] 2. Add translation keys to locale files
  - [x] 2.1 Add activity translations to zh-CN.json
    - Add "activity" section under "dashboard" with three keys
    - Add "productCreated": "创建了新产品"
    - Add "metricCreated": "创建了新指标"
    - Add "metricReported": "上报了指标数据"
    - _Requirements: 3.1, 3.3, 3.5, 3.7_
  
  - [x] 2.2 Add activity translations to en-US.json
    - Add "activity" section under "dashboard" with three keys
    - Add "productCreated": "Created new product"
    - Add "metricCreated": "Created new metric"
    - Add "metricReported": "Reported metric data"
    - _Requirements: 3.2, 3.4, 3.6, 3.8_
  
  - [x] 2.3 Write unit tests for translation content
    - Test that all activity keys exist in zh-CN.json
    - Test that all activity keys exist in en-US.json
    - Test that Chinese translations match expected values
    - Test that English translations match expected values
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.7, 3.8_
  
  - [x] 2.4 Write property test for translation key naming convention
    - **Property 6: Translation Key Naming Convention**
    - **Validates: Requirements 5.2**

- [x] 3. Checkpoint - Verify backend and translations
  - Ensure backend tests pass
  - Ensure translation files are valid JSON
  - Manually test API endpoint returns translation keys
  - Ask the user if questions arise

- [x] 4. Update frontend to translate activity messages
  - [x] 4.1 Modify Dashboard.tsx to translate activity titles
    - Wrap item.title with t() function in List.Item.Meta title rendering
    - Ensure useTranslation hook is already imported (it is)
    - No other changes needed to Dashboard.tsx
    - _Requirements: 2.1, 2.3_
  
  - [ ]* 4.2 Write unit tests for frontend translation
    - Test translation of "activity.productCreated" in Chinese locale
    - Test translation of "activity.productCreated" in English locale
    - Test translation of "activity.metricCreated" in both locales
    - Test translation of "activity.metricReported" in both locales
    - _Requirements: 2.1, 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.7, 3.8_
  
  - [ ]* 4.3 Write unit test for translation fallback behavior
    - Test that missing translation keys display the key itself
    - _Requirements: 2.2_
  
  - [ ]* 4.4 Write property test for frontend translation application
    - **Property 3: Frontend Translation Application**
    - **Validates: Requirements 2.1, 2.3**
  
  - [ ]* 4.5 Write property test for translation fallback
    - **Property 4: Translation Fallback Behavior**
    - **Validates: Requirements 2.2**
  
  - [ ]* 4.6 Write property test for language switching
    - **Property 5: Language Switching**
    - **Validates: Requirements 2.4**

- [x] 5. Final checkpoint - Integration testing
  - Ensure all tests pass (backend and frontend)
  - Manually test the complete flow:
    - Create a product and verify activity appears with correct translation
    - Switch language and verify activity message updates
    - Create a metric and verify activity appears
    - Report metric data and verify activity appears
    - Verify all activity types work in both Chinese and English
  - Ask the user if questions arise

## Notes

- Tasks marked with `*` are optional and can be skipped for faster MVP
- The implementation is straightforward with minimal code changes
- Most complexity is in comprehensive testing to ensure correctness
- Backend changes are isolated to one function in dashboard_handler.go
- Frontend changes are a single line modification in Dashboard.tsx
- Translation files just need three new keys added to existing structure
- No database migrations or API contract changes required
- Backward compatibility is maintained throughout
