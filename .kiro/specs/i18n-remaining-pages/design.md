# Design Document

## Overview

This design addresses the internationalization of six remaining pages in the GoodNewsRing application that still contain hardcoded Chinese text. The pages are:

1. **MetricCreate.tsx** - Create new metric page
2. **MetricEdit.tsx** - Edit metric page  
3. **AlertCreate.tsx** - Create alert page
4. **AlertEdit.tsx** - Edit alert page
5. **ProductCreate.tsx** - Create product page
6. **ProductEdit.tsx** - Edit product page

The design follows the established i18n pattern used in previous phases, leveraging the existing react-i18next infrastructure. All pages already import `useTranslation` hook but contain hardcoded Chinese strings that need to be replaced with translation keys.

## Architecture

### Existing i18n Infrastructure

The application uses:
- **react-i18next** for translation management
- **i18next** as the core i18n framework
- JSON files for translation storage (`zh-CN.json`, `en-US.json`)
- `useTranslation` hook for accessing translations in components

### Translation Key Namespace Strategy

Following the existing pattern, translation keys will be organized by page:

```
pages.{pageName}.{category}.{key}
```

Examples:
- `pages.metricCreate.form.name` - Form field label
- `pages.metricCreate.button.create` - Button text
- `pages.metricCreate.message.success` - Success message

Common translations (used across multiple pages) will use the `common` namespace:
- `common.back` - Back button
- `common.cancel` - Cancel button
- `common.save` - Save button

## Components and Interfaces

### Target Pages Analysis

#### MetricCreate.tsx
**Hardcoded Chinese Text:**
- Page title: "创建新指标"
- Form labels: "指标名称", "指标描述", "数据采集方式", "单位"
- Placeholders: "请输入指标名称", "例如：GitHub Stars", "描述这个指标的用途和意义", "选择数据采集方式", "例如：个、次、人"
- Validation messages: "请输入指标名称", "指标名称至少2个字符", "指标名称不能超过100个字符", "指标描述不能超过500个字符", "请选择数据采集方式"
- Buttons: "返回", "取消", "创建指标"
- Dropdown options: "HTML 页面采集", "自定义"
- Messages: Login required, fetch failed, create success/failed

#### MetricEdit.tsx
**Hardcoded Chinese Text:**
- Page title: "编辑指标"
- Loading text: "加载指标信息中..."
- Form labels: Same as MetricCreate
- Buttons: "返回", "取消", "保存更改"
- Messages: Login required, fetch failed, update success/failed
- Console errors: "获取产品信息失败", "获取指标信息失败", "更新指标失败"

#### AlertCreate.tsx
**Hardcoded Chinese Text:**
- Extensive form with many labels and messages
- Template system with preview text
- Voice type selection
- Audio configuration options
- Variable insertion system
- Trigger condition configuration

#### AlertEdit.tsx
**Hardcoded Chinese Text:**
- Similar to AlertCreate with edit-specific messages

#### ProductCreate.tsx
**Hardcoded Chinese Text:**
- Page title: "创建新产品" (already translated as `products.createNew`)
- Form labels: Already using translation keys
- Buttons: Already using translation keys
- Most text already internationalized

#### ProductEdit.tsx
**Hardcoded Chinese Text:**
- Page title: "编辑产品信息" (already translated as `products.editInfo`)
- Loading text: Already using translation keys
- Form labels: Already using translation keys
- Most text already internationalized

### Translation Key Structure

#### MetricCreate/MetricEdit Keys

```typescript
{
  "pages": {
    "metricCreate": {
      "pageTitle": "Create New Metric",
      "form": {
        "name": "Metric Name",
        "namePlaceholder": "e.g., GitHub Stars",
        "nameRequired": "Please enter metric name",
        "nameMinLength": "Metric name must be at least 2 characters",
        "nameMaxLength": "Metric name cannot exceed 100 characters",
        "description": "Metric Description",
        "descriptionPlaceholder": "Describe the purpose and meaning of this metric",
        "descriptionMaxLength": "Metric description cannot exceed 500 characters",
        "dataCollectionMethod": "Data Collection Method",
        "dataCollectionPlaceholder": "Select data collection method",
        "dataCollectionRequired": "Please select data collection method",
        "unit": "Unit",
        "unitPlaceholder": "e.g., count, times, people"
      },
      "options": {
        "htmlScraper": "HTML Page Scraping",
        "custom": "Custom"
      },
      "button": {
        "back": "Back",
        "cancel": "Cancel",
        "create": "Create Metric"
      },
      "message": {
        "loginRequired": "Please login first",
        "fetchProductFailed": "Failed to fetch product information",
        "createSuccess": "Metric created successfully",
        "createFailed": "Failed to create metric"
      }
    },
    "metricEdit": {
      "pageTitle": "Edit Metric",
      "loadingText": "Loading metric information...",
      "button": {
        "saveChanges": "Save Changes"
      },
      "message": {
        "loginRequired": "Please login first",
        "fetchProductFailed": "Failed to fetch product information",
        "fetchMetricFailed": "Failed to fetch metric information",
        "updateSuccess": "Metric updated successfully",
        "updateFailed": "Failed to update metric"
      }
    }
  }
}
```

#### AlertCreate/AlertEdit Keys

```typescript
{
  "pages": {
    "alertCreate": {
      "pageTitle": "Create Alert Configuration",
      "createFor": "Create alert for metric: {{metricName}}",
      "back": "Back",
      "alertName": "Alert Name",
      "alertNamePlaceholder": "Enter alert name",
      "alertNameRequired": "Please enter alert name",
      "enabledStatus": "Enabled Status",
      "enabled": "Enabled",
      "disabled": "Disabled",
      "triggerCondition": "Trigger Condition",
      "triggerType": "Trigger Type",
      "triggerTypeRequired": "Please select trigger type",
      "triggerAny": "Trigger on any data update",
      "triggerAbsolute": "Trigger when value reaches {{threshold}}",
      "triggerRelative": "Trigger when value changes by {{threshold}}%",
      "threshold": "Threshold",
      "thresholdPlaceholder": "Enter threshold value",
      "thresholdRequired": "Please enter threshold",
      "thresholdUnit": "units",
      "percentageThreshold": "Percentage Threshold",
      "percentageRequired": "Please enter percentage",
      "percentagePlaceholder": "Enter percentage change",
      "alertMethod": "Alert Method",
      "alertType": "Alert Type",
      "alertTypeRequired": "Please select alert type",
      "speechBroadcast": "Speech Broadcast",
      "audioPlayback": "Audio Playback",
      "speechText": "Speech Text",
      "speechTextPlaceholder": "Enter speech broadcast content, supports variables like ${metric_name}",
      "speechTextRequired": "Please enter speech text",
      "templateLabel": "Quick Templates",
      "template": "Template",
      "preview": "Preview",
      "noTemplates": "No templates available",
      "supportedVariables": "Supported Variables",
      "voiceType": "Voice Type",
      "voiceTypePlaceholder": "Select voice type",
      "previewVoice": "Preview Voice",
      "audioType": "Audio Type",
      "builtinAudio": "Built-in Audio",
      "customAudio": "Custom Audio",
      "selectAudio": "Select Audio",
      "selectAudioPlaceholder": "Select built-in audio",
      "audioFile": "Audio File",
      "audioFileRequired": "Please select audio file",
      "audioFilePlaceholder": "Upload custom audio file",
      "uploadAudioRequired": "Please upload audio file",
      "upload": "Upload",
      "alertNote": "Note",
      "alertNoteContent": "Alert will be triggered based on the configured conditions. Speech broadcast uses browser TTS, audio playback uses uploaded or built-in audio files.",
      "cancel": "Cancel",
      "createAlert": "Create Alert",
      "enterTextFirst": "Please enter speech text first",
      "browserNotSupported": "Your browser does not support speech synthesis",
      "fileSizeLimit": "File size cannot exceed 10MB",
      "uploadSuccess": "File uploaded successfully",
      "uploadFailed": "File upload failed",
      "loginRequired": "Please login first",
      "fetchMetricFailed": "Failed to fetch metric information",
      "createSuccess": "Alert created successfully",
      "createFailed": "Failed to create alert",
      "sampleMetric": "Sample Metric",
      "sampleProduct": "Sample Product",
      "sampleRepo": "sample/repository",
      "variables": {
        "metricName": "Metric Name",
        "productName": "Product Name",
        "currentValue": "Current Value",
        "changeValue": "Change Value",
        "repoName": "Repository Name",
        "timestamp": "Timestamp"
      }
    },
    "alertEdit": {
      "pageTitle": "Edit Alert Configuration",
      "editFor": "Edit alert for metric: {{metricName}}",
      "loadingText": "Loading alert information...",
      "button": {
        "saveChanges": "Save Changes"
      },
      "message": {
        "loginRequired": "Please login first",
        "fetchAlertFailed": "Failed to fetch alert information",
        "updateSuccess": "Alert updated successfully",
        "updateFailed": "Failed to update alert"
      }
    }
  }
}
```

## Data Models

### Translation File Structure

The translation files follow this structure:

```typescript
interface TranslationFile {
  common: CommonTranslations;
  pages: {
    [pageName: string]: PageTranslations;
  };
  // ... other namespaces
}

interface PageTranslations {
  pageTitle?: string;
  form?: {
    [fieldName: string]: string;
  };
  button?: {
    [buttonName: string]: string;
  };
  message?: {
    [messageName: string]: string;
  };
  options?: {
    [optionName: string]: string;
  };
  // ... other categories
}
```

### Component Translation Usage Pattern

```typescript
const MyComponent: React.FC = () => {
  const { t } = useTranslation();
  
  return (
    <div>
      <Title>{t('pages.myPage.pageTitle')}</Title>
      <Form.Item label={t('pages.myPage.form.name')}>
        <Input placeholder={t('pages.myPage.form.namePlaceholder')} />
      </Form.Item>
      <Button>{t('pages.myPage.button.submit')}</Button>
    </div>
  );
};
```


## Correctness Properties

A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.

### Property 1: Complete UI Translation Coverage

*For any* target page (MetricCreate, MetricEdit, AlertCreate, AlertEdit, ProductCreate, ProductEdit) and any supported language (zh-CN, en-US), when the page is rendered in that language, all visible UI elements (labels, buttons, placeholders, titles, messages) should display text in the selected language with zero hardcoded Chinese characters in the rendered output.

**Validates: Requirements 1.1, 1.2, 2.1, 2.2, 3.1, 3.2**

### Property 2: Validation Message Translation

*For any* target page and any form field with validation rules, when validation is triggered (required field, format error, length error) in a selected language, the validation error message should display in that language.

**Validates: Requirements 1.3, 2.3, 3.3, 7.1, 7.2, 7.3**

### Property 3: Success Message Translation

*For any* target page and any successful operation (create, update), when the operation completes successfully in a selected language, the success message should display in that language.

**Validates: Requirements 1.4, 2.4, 3.4**

### Property 4: Dropdown Option Translation

*For any* dropdown component in target pages (data collection methods, units, alert conditions, voice types, audio types) and any supported language, all dropdown options should display in the selected language.

**Validates: Requirements 1.5, 2.5**

### Property 5: Translation Key Completeness

*For any* translation key used in target pages, both language files (zh-CN.json and en-US.json) should contain that key with a non-empty translation value.

**Validates: Requirements 4.1, 4.3**

### Property 6: No Hardcoded Chinese Text

*For any* target page source file, when parsed for JSX content, the file should contain zero instances of hardcoded Chinese characters (Unicode range \u4e00-\u9fff) outside of comments.

**Validates: Requirements 4.2**

### Property 7: Reactive Language Switching

*For any* target page, when the language setting is changed while the page is displayed, all visible text should update to reflect the new language without requiring page reload or navigation.

**Validates: Requirements 5.2**

### Property 8: Form State Preservation During Language Switch

*For any* target page with form inputs, when a user enters data into form fields and then switches languages, all form field values should remain unchanged after the language switch.

**Validates: Requirements 5.3**

### Property 9: Translation Key Naming Convention

*For any* new translation key added for target pages, the key should follow the namespaced pattern `pages.{pageName}.{category}.{keyName}` or reuse existing common keys like `common.cancel`, `common.save`.

**Validates: Requirements 6.1, 6.2**

### Property 10: Backward Compatibility Preservation

*For any* target page, after internationalization changes are applied, all existing functionality (form submission, navigation, validation rules, API calls) should continue to work identically to the pre-internationalization behavior.

**Validates: Requirements 8.1, 8.2, 8.3, 8.4**

## Error Handling

### Missing Translation Keys

When a translation key is missing from a language file:
- react-i18next will display the key itself (e.g., "pages.metricCreate.form.name")
- No runtime errors will occur
- Console warnings will be logged in development mode
- This provides graceful degradation and makes missing translations visible during testing

### Invalid Language Selection

When an invalid language code is selected:
- The system will fall back to the default language (zh-CN)
- No errors will be thrown
- The language selector will show the default language

### Malformed Translation Values

When a translation value contains syntax errors (e.g., invalid interpolation):
- react-i18next will display the raw translation string
- Console warnings will be logged
- The application will continue to function

### API Error Messages

API error messages from the backend:
- Will be displayed as-is if they come from the server
- Client-side error handling messages will be translated
- Network errors will use translated error messages

## Testing Strategy

### Dual Testing Approach

This feature requires both unit tests and property-based tests to ensure comprehensive coverage:

**Unit Tests** focus on:
- Specific examples of translation key usage
- Edge cases like empty strings, special characters
- Integration between components and i18n system
- Specific validation scenarios

**Property-Based Tests** focus on:
- Universal properties that hold across all inputs
- Translation completeness across all pages
- Language switching behavior
- Form state preservation

### Property-Based Testing Configuration

**Library**: fast-check (JavaScript/TypeScript property-based testing library)

**Configuration**:
- Minimum 100 iterations per property test
- Each test tagged with: `Feature: i18n-remaining-pages, Property {number}: {property_text}`
- Tests will generate random:
  - Language selections (zh-CN, en-US)
  - Form input values
  - Page navigation sequences
  - Translation key lookups

**Property Test Examples**:

```typescript
// Property 1: Complete UI Translation Coverage
test('Feature: i18n-remaining-pages, Property 1: Complete UI Translation Coverage', () => {
  fc.assert(
    fc.property(
      fc.constantFrom('metricCreate', 'metricEdit', 'alertCreate', 'alertEdit', 'productCreate', 'productEdit'),
      fc.constantFrom('zh-CN', 'en-US'),
      (pageName, language) => {
        // Render page in specified language
        const { container } = renderPageInLanguage(pageName, language);
        
        // Check for hardcoded Chinese characters
        const chineseRegex = /[\u4e00-\u9fff]/;
        const textContent = container.textContent || '';
        
        return !chineseRegex.test(textContent);
      }
    ),
    { numRuns: 100 }
  );
});

// Property 5: Translation Key Completeness
test('Feature: i18n-remaining-pages, Property 5: Translation Key Completeness', () => {
  fc.assert(
    fc.property(
      fc.constantFrom(...getAllTranslationKeysFromPages()),
      (translationKey) => {
        const zhTranslation = getTranslation('zh-CN', translationKey);
        const enTranslation = getTranslation('en-US', translationKey);
        
        return zhTranslation !== '' && 
               enTranslation !== '' && 
               zhTranslation !== translationKey && 
               enTranslation !== translationKey;
      }
    ),
    { numRuns: 100 }
  );
});

// Property 8: Form State Preservation During Language Switch
test('Feature: i18n-remaining-pages, Property 8: Form State Preservation', () => {
  fc.assert(
    fc.property(
      fc.constantFrom('metricCreate', 'alertCreate', 'productCreate'),
      fc.record({
        name: fc.string({ minLength: 2, maxLength: 100 }),
        description: fc.string({ maxLength: 500 })
      }),
      fc.constantFrom('zh-CN', 'en-US'),
      (pageName, formData, targetLanguage) => {
        // Render page and fill form
        const { getByLabelText } = renderPage(pageName);
        fillForm(formData);
        
        // Get form values before language switch
        const valuesBefore = getFormValues();
        
        // Switch language
        changeLanguage(targetLanguage);
        
        // Get form values after language switch
        const valuesAfter = getFormValues();
        
        // Values should be identical
        return JSON.stringify(valuesBefore) === JSON.stringify(valuesAfter);
      }
    ),
    { numRuns: 100 }
  );
});
```

### Unit Test Examples

```typescript
// Test specific validation message translation
test('MetricCreate shows translated required field error', () => {
  const { getByText, getByRole } = render(<MetricCreate />, { language: 'en-US' });
  
  // Submit form without filling required field
  fireEvent.click(getByRole('button', { name: /create metric/i }));
  
  // Check for English error message
  expect(getByText('Please enter metric name')).toBeInTheDocument();
});

// Test dropdown option translation
test('MetricCreate shows translated dropdown options', () => {
  const { getByText } = render(<MetricCreate />, { language: 'en-US' });
  
  // Open data collection method dropdown
  fireEvent.click(getByText('Select data collection method'));
  
  // Check for English options
  expect(getByText('HTML Page Scraping')).toBeInTheDocument();
  expect(getByText('Custom')).toBeInTheDocument();
});

// Test success message translation
test('MetricCreate shows translated success message', async () => {
  mockApiSuccess();
  const { getByRole } = render(<MetricCreate />, { language: 'en-US' });
  
  // Fill and submit form
  fillMetricForm();
  fireEvent.click(getByRole('button', { name: /create metric/i }));
  
  // Check for English success message
  await waitFor(() => {
    expect(message.success).toHaveBeenCalledWith('Metric created successfully');
  });
});
```

### Test Coverage Goals

- **Translation Key Coverage**: 100% of visible text uses translation keys
- **Language Coverage**: All tests run for both zh-CN and en-US
- **Page Coverage**: All six target pages tested
- **Functionality Coverage**: All form submissions, validations, and navigation tested
- **Property Test Coverage**: All 10 correctness properties implemented as property tests

### Testing Tools

- **Jest**: Test runner and assertion library
- **React Testing Library**: Component rendering and interaction
- **fast-check**: Property-based testing library
- **i18next-testing**: Utilities for testing i18n components

### Continuous Integration

- All tests must pass before merging
- Property tests run with 100 iterations in CI
- Translation file validation runs on every commit
- Automated checks for hardcoded Chinese text in source files
