# Design Document

## Overview

This design addresses the internationalization of backend-generated activity messages in the GoodNewsRing application. The current implementation has hardcoded Chinese text in the backend Go code, which prevents proper localization. The solution follows the established pattern in the application: the backend sends translation keys, and the frontend translates them using the existing i18n infrastructure.

## Architecture

### Current Architecture

```
Backend (Go)                    Frontend (React)
┌─────────────────┐            ┌──────────────────┐
│ dashboard_      │            │ Dashboard.tsx    │
│ handler.go      │  JSON/API  │                  │
│                 │───────────>│ Displays         │
│ Hardcoded       │            │ Chinese text     │
│ Chinese text    │            │ directly         │
└─────────────────┘            └──────────────────┘
```

### Target Architecture

```
Backend (Go)                    Frontend (React)
┌─────────────────┐            ┌──────────────────┐
│ dashboard_      │            │ Dashboard.tsx    │
│ handler.go      │  JSON/API  │                  │
│                 │───────────>│ t(key)           │
│ Translation     │            │                  │
│ keys            │            │ i18n system      │
└─────────────────┘            └──────────────────┘
                                        │
                                        v
                               ┌──────────────────┐
                               │ zh-CN.json       │
                               │ en-US.json       │
                               └──────────────────┘
```

## Components and Interfaces

### Backend Changes (Go)

**File**: `GoodNewsRingApiServer/internal/handlers/dashboard_handler.go`

**Modified Function**: `getRecentActivity(userID uint) ([]RecentActivityItem, error)`

The function currently creates `RecentActivityItem` structs with hardcoded Chinese text in the `Title` field. This needs to be changed to translation keys.

**Current Implementation**:
```go
activities = append(activities, RecentActivityItem{
    ID:          product.ID,
    Type:        "product_created",
    Title:       "创建了新产品",  // Hardcoded Chinese
    Description: product.Description,
    ProductName: product.Name,
    CreatedAt:   product.CreatedAt,
})
```

**Target Implementation**:
```go
activities = append(activities, RecentActivityItem{
    ID:          product.ID,
    Type:        "product_created",
    Title:       "activity.productCreated",  // Translation key
    Description: product.Description,
    ProductName: product.Name,
    CreatedAt:   product.CreatedAt,
})
```

**Translation Key Mapping**:
- `"创建了新产品"` → `"activity.productCreated"`
- `"创建了新指标"` → `"activity.metricCreated"`
- `"上报了指标数据"` → `"activity.metricReported"`

### Frontend Changes (TypeScript/React)

**File**: `GoodNewsRingWebPage/src/pages/Dashboard.tsx`

**Current Implementation**:
```typescript
<List.Item.Meta
  title={
    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
      <span style={{ color: '#262626' }}>{item.title}</span>
      <Text className="activity-time">{formatTime(item.created_at)}</Text>
    </div>
  }
/>
```

**Target Implementation**:
```typescript
<List.Item.Meta
  title={
    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
      <span style={{ color: '#262626' }}>{t(item.title)}</span>
      <Text className="activity-time">{formatTime(item.created_at)}</Text>
    </div>
  }
/>
```

The change is minimal: wrap `item.title` with the `t()` function from `useTranslation` hook.

### Translation Files

**File**: `GoodNewsRingWebPage/src/i18n/locales/zh-CN.json`

Add new keys under the `dashboard` section:
```json
{
  "dashboard": {
    ...existing keys...,
    "activity": {
      "productCreated": "创建了新产品",
      "metricCreated": "创建了新指标",
      "metricReported": "上报了指标数据"
    }
  }
}
```

**File**: `GoodNewsRingWebPage/src/i18n/locales/en-US.json`

Add corresponding English translations:
```json
{
  "dashboard": {
    ...existing keys...,
    "activity": {
      "productCreated": "Created new product",
      "metricCreated": "Created new metric",
      "metricReported": "Reported metric data"
    }
  }
}
```

## Data Models

### RecentActivityItem Structure

The existing `RecentActivityItem` struct in the backend remains unchanged:

```go
type RecentActivityItem struct {
    ID          uint      `json:"id"`
    Type        string    `json:"type"`         // Activity type
    Title       string    `json:"title"`        // Now contains translation key
    Description string    `json:"description"`  // Activity description
    ProductName string    `json:"product_name"` // Associated product name
    CreatedAt   time.Time `json:"created_at"`   // Creation time
}
```

The only change is the semantic meaning of the `Title` field: it now contains a translation key instead of localized text.

### Frontend Interface

The TypeScript interface in Dashboard.tsx remains unchanged:

```typescript
interface RecentActivityItem {
  id: number;
  type: string;
  title: string;  // Now contains translation key
  description: string;
  product_name: string;
  created_at: string;
}
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Prework Analysis

Let me analyze each acceptance criterion for testability:

**Requirement 1.1**: WHEN the Backend generates an activity message for product creation, THE Backend SHALL set the Title field to the translation key "activity.productCreated"
  Thoughts: This is testing that for any product creation activity, the backend returns the correct translation key. We can test this by creating products and checking the API response.
  Testable: yes - property

**Requirement 1.2**: WHEN the Backend generates an activity message for metric creation, THE Backend SHALL set the Title field to the translation key "activity.metricCreated"
  Thoughts: Similar to 1.1, this tests that metric creation activities return the correct key.
  Testable: yes - property

**Requirement 1.3**: WHEN the Backend generates an activity message for metric reporting, THE Backend SHALL set the Title field to the translation key "activity.metricReported"
  Thoughts: Similar to 1.1 and 1.2, this tests metric reporting activities.
  Testable: yes - property

**Requirement 1.4**: THE Backend SHALL maintain the existing Activity_Message data structure without breaking changes
  Thoughts: This is testing that the JSON structure remains the same. We can verify all expected fields are present.
  Testable: yes - property

**Requirement 1.5**: THE Backend SHALL continue to include all existing fields
  Thoughts: This is redundant with 1.4 - both test that the structure is maintained.
  Testable: yes - property (redundant with 1.4)

**Requirement 2.1**: WHEN the Frontend receives an Activity_Message with a translation key, THE Frontend SHALL translate the Title field using the I18n_System
  Thoughts: This tests that the frontend correctly translates keys. We can test by rendering with different keys and checking the output.
  Testable: yes - property

**Requirement 2.2**: WHEN a translation key is not found in the locale files, THE Frontend SHALL display the key itself as fallback text
  Thoughts: This tests fallback behavior. We can test with non-existent keys.
  Testable: yes - example

**Requirement 2.3**: THE Frontend SHALL apply translations to all activity messages in the Recent Activity section
  Thoughts: This is testing that all messages get translated, which is covered by 2.1.
  Testable: yes - property (redundant with 2.1)

**Requirement 2.4**: WHEN the user switches languages, THE Frontend SHALL re-render activity messages with the new language
  Thoughts: This tests language switching behavior. We can test by switching languages and checking the rendered output.
  Testable: yes - property

**Requirement 3.1-3.8**: Translation content requirements
  Thoughts: These are testing that specific translations exist and return specific values. These are examples of correct translations.
  Testable: yes - example (for each)

**Requirement 4.1-4.3**: API compatibility requirements
  Thoughts: These are testing that the API structure remains unchanged, which is covered by 1.4.
  Testable: yes - property (redundant with 1.4)

**Requirement 5.1**: Translation key naming pattern
  Thoughts: This is a design guideline for future development, not a testable property of the current system.
  Testable: no

**Requirement 5.2**: CamelCase naming convention
  Thoughts: We can test that all activity translation keys follow camelCase pattern.
  Testable: yes - property

**Requirement 5.3**: No code changes for new keys
  Thoughts: This is a design goal, not a testable property.
  Testable: no

### Property Reflection

After reviewing the prework, I've identified the following redundancies:

1. Requirements 1.4 and 1.5 both test that the backend maintains the data structure - these can be combined
2. Requirements 1.4, 4.1, 4.2, and 4.3 all test API compatibility - these can be combined into one comprehensive property
3. Requirement 2.3 is redundant with 2.1 - if we translate all keys correctly, all messages will be translated
4. Requirements 1.1, 1.2, and 1.3 can be combined into one property that tests all activity types

After consolidation, here are the unique properties:

### Property 1: Backend Translation Key Generation

*For any* activity type (product_created, metric_created, metric_reported), when the backend generates an activity message, the Title field should contain the corresponding translation key in the format "activity.{activityType}CamelCase"

**Validates: Requirements 1.1, 1.2, 1.3**

### Property 2: API Structure Preservation

*For any* activity message returned by the backend, the JSON structure should contain all required fields (id, type, title, description, product_name, created_at) with correct types

**Validates: Requirements 1.4, 1.5, 4.1, 4.2, 4.3**

### Property 3: Frontend Translation Application

*For any* activity message with a translation key, when rendered in the frontend, the displayed text should be the translated value from the current locale

**Validates: Requirements 2.1, 2.3**

### Property 4: Translation Fallback Behavior

*For any* translation key that does not exist in the locale files, the frontend should display the key itself as fallback text

**Validates: Requirements 2.2**

### Property 5: Language Switching

*For any* activity message, when the user switches from one language to another, the displayed text should update to show the translation in the new language

**Validates: Requirements 2.4**

### Property 6: Translation Key Naming Convention

*For all* activity translation keys, the key name should follow the camelCase naming pattern

**Validates: Requirements 5.2**

## Error Handling

### Backend Error Handling

The backend changes are minimal and don't introduce new error conditions. The existing error handling in `getRecentActivity()` remains unchanged:

- Database query errors are already handled
- Empty result sets are handled gracefully
- The function returns an empty array if no activities are found

### Frontend Error Handling

The frontend changes leverage the existing i18n fallback mechanism:

**Missing Translation Keys**: If a translation key is not found, react-i18next will display the key itself. This provides a clear indication of missing translations without breaking the UI.

**API Errors**: Existing error handling in `fetchDashboardStats()` remains unchanged. If the API fails, the error message is displayed using the existing error handling pattern.

**Language Switching**: The i18n system handles language switching automatically. No additional error handling is needed.

## Testing Strategy

### Dual Testing Approach

This feature requires both unit tests and property-based tests to ensure comprehensive coverage:

**Unit Tests**: Verify specific examples and edge cases
- Test that specific activity types return expected translation keys
- Test that specific translations exist in locale files
- Test fallback behavior with missing keys
- Test language switching with specific examples

**Property Tests**: Verify universal properties across all inputs
- Test that all activity types follow the translation key pattern
- Test that all translation keys follow naming conventions
- Test that translation works for any valid key
- Test that language switching works for any locale

### Property-Based Testing Configuration

**Library Selection**: 
- Backend (Go): Use `gopter` for property-based testing
- Frontend (TypeScript): Use `fast-check` for property-based testing

**Test Configuration**:
- Minimum 100 iterations per property test
- Each property test must reference its design document property
- Tag format: **Feature: backend-activity-i18n, Property {number}: {property_text}**

### Test Coverage

**Backend Tests** (`dashboard_handler_test.go`):
1. Unit test: Verify product_created returns "activity.productCreated"
2. Unit test: Verify metric_created returns "activity.metricCreated"
3. Unit test: Verify metric_reported returns "activity.metricReported"
4. Property test: For all activity types, verify translation key format (Property 1)
5. Property test: For all activity messages, verify JSON structure (Property 2)

**Frontend Tests** (`Dashboard.test.tsx`):
1. Unit test: Verify translation of "activity.productCreated" in Chinese
2. Unit test: Verify translation of "activity.productCreated" in English
3. Unit test: Verify fallback behavior with missing key
4. Property test: For all valid translation keys, verify translation works (Property 3)
5. Property test: For all missing keys, verify fallback behavior (Property 4)
6. Property test: For all locales, verify language switching (Property 5)

**Translation Tests** (`i18n.test.ts`):
1. Unit test: Verify all activity keys exist in zh-CN.json
2. Unit test: Verify all activity keys exist in en-US.json
3. Unit test: Verify Chinese translations match expected values
4. Unit test: Verify English translations match expected values
5. Property test: For all activity keys, verify camelCase naming (Property 6)

### Integration Testing

**Manual Testing Checklist**:
1. Create a new product and verify activity message appears in Chinese
2. Switch to English and verify activity message updates
3. Create a new metric and verify activity message appears
4. Report metric data and verify activity message appears
5. Verify all three activity types display correctly in both languages
6. Verify activity messages update immediately when switching languages

**API Testing**:
1. Call `/api/dashboard/stats` and verify response structure
2. Verify Title fields contain translation keys, not Chinese text
3. Verify all other fields remain unchanged
4. Test with different user accounts and activity histories
