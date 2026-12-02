# Requirements Document

## Introduction

This specification addresses the internationalization of backend-generated activity messages in the GoodNewsRing application. Currently, the backend generates activity messages with hardcoded Chinese text, which prevents proper localization. This feature will enable the frontend to translate activity messages using the existing i18n infrastructure.

## Glossary

- **Backend**: The Go-based API server (GoodNewsRingApiServer)
- **Frontend**: The React-based web application (GoodNewsRingWebPage)
- **Activity_Message**: A data structure containing information about user actions displayed in the Recent Activity section
- **Translation_Key**: A string identifier used to look up localized text (e.g., "activity.productCreated")
- **Dashboard_Handler**: The Go module responsible for generating dashboard statistics and activity data
- **I18n_System**: The frontend internationalization infrastructure using react-i18next

## Requirements

### Requirement 1: Backend Translation Key Generation

**User Story:** As a backend developer, I want the system to generate translation keys instead of hardcoded text, so that the frontend can properly localize activity messages.

#### Acceptance Criteria

1. WHEN the Backend generates an activity message for product creation, THE Backend SHALL set the Title field to the translation key "activity.productCreated"
2. WHEN the Backend generates an activity message for metric creation, THE Backend SHALL set the Title field to the translation key "activity.metricCreated"
3. WHEN the Backend generates an activity message for metric reporting, THE Backend SHALL set the Title field to the translation key "activity.metricReported"
4. THE Backend SHALL maintain the existing Activity_Message data structure without breaking changes
5. THE Backend SHALL continue to include all existing fields (ID, Type, Title, Description, Timestamp, UserID, UserName)

### Requirement 2: Frontend Translation Integration

**User Story:** As a frontend developer, I want to translate activity message keys using the i18n system, so that users see messages in their preferred language.

#### Acceptance Criteria

1. WHEN the Frontend receives an Activity_Message with a translation key, THE Frontend SHALL translate the Title field using the I18n_System
2. WHEN a translation key is not found in the locale files, THE Frontend SHALL display the key itself as fallback text
3. THE Frontend SHALL apply translations to all activity messages in the Recent Activity section
4. WHEN the user switches languages, THE Frontend SHALL re-render activity messages with the new language

### Requirement 3: Translation Content Provision

**User Story:** As a user, I want to see activity messages in my preferred language, so that I can understand what actions have occurred.

#### Acceptance Criteria

1. THE I18n_System SHALL provide Chinese translations for all activity message keys in zh-CN.json
2. THE I18n_System SHALL provide English translations for all activity message keys in en-US.json
3. WHEN displaying "activity.productCreated" in Chinese, THE I18n_System SHALL return "创建了新产品"
4. WHEN displaying "activity.productCreated" in English, THE I18n_System SHALL return "Created new product"
5. WHEN displaying "activity.metricCreated" in Chinese, THE I18n_System SHALL return "创建了新指标"
6. WHEN displaying "activity.metricCreated" in English, THE I18n_System SHALL return "Created new metric"
7. WHEN displaying "activity.metricReported" in Chinese, THE I18n_System SHALL return "上报了指标数据"
8. WHEN displaying "activity.metricReported" in English, THE I18n_System SHALL return "Reported metric data"

### Requirement 4: API Compatibility

**User Story:** As a system integrator, I want the API changes to be backward compatible, so that the transition does not break existing functionality.

#### Acceptance Criteria

1. THE Backend SHALL maintain the same API endpoint structure (/api/dashboard/stats)
2. THE Backend SHALL maintain the same JSON response structure for activity items
3. THE Backend SHALL maintain the same field names in the Activity_Message structure
4. WHEN the Frontend receives activity data, THE Frontend SHALL successfully parse the response without errors

### Requirement 5: Extensibility

**User Story:** As a developer, I want the solution to be extensible for future activity types, so that adding new activity messages is straightforward.

#### Acceptance Criteria

1. WHEN a new activity type is added to the Backend, THE Backend SHALL follow the translation key naming pattern "activity.{activityType}"
2. THE translation key naming pattern SHALL use camelCase for consistency
3. THE solution SHALL not require code changes to support new translation keys, only locale file updates
