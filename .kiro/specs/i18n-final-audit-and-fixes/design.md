# Design Document: i18n Final Audit and Fixes

## Overview

This design addresses the completion of internationalization (i18n) for the GoodNewsRing web application. The system currently has partial i18n coverage from Phases 1-3, but critical gaps remain: ProductMetrics page has extensive hardcoded Chinese text, all admin pages lack i18n implementation, and some pages display translation keys instead of actual translated text.

The solution involves a systematic three-phase approach:
1. **Audit Phase**: Comprehensive scan of all pages to identify hardcoded text and missing translation keys
2. **Translation Phase**: Add all missing translation keys to both zh-CN.json and en-US.json locale files
3. **Implementation Phase**: Refactor identified pages to use the useTranslation hook and replace hardcoded text with translation function calls

This design ensures complete bilingual support across the entire application while maintaining existing functionality and test coverage.

## Architecture

### Component Structure

```
GoodNewsRingWebPage/
├── src/
│   ├── i18n/
│   │   ├── locales/
│   │   │   ├── zh-CN.json    # Chinese translations (extended)
│   │   │   └── en-US.json    # English translations (extended)
│   │   └── index.ts          # i18n configuration (unchanged)
│   ├── pages/
│   │   ├── ProductMetrics.tsx         # Needs full i18n
│   │   └── admin/
│   │       ├── AdminDashboard.tsx     # Needs full i18n
│   │       ├── UserManagement.tsx     # Needs full i18n
│   │       ├── ScheduledTaskManagement.tsx  # Needs full i18n
│   │       ├── ScheduledTaskDetail.tsx      # Needs full i18n
│   │       └── GitHubTaskHistory.tsx        # Needs full i18n
│   └── components/
│       └── [existing components]      # Verify i18n coverage
```

### Translation Key Organization

Translation keys will be organized by namespace following the pattern: `namespace.key`

**New Namespaces:**
- `productMetrics`: All ProductMetrics page translations
- `adminDashboard`: AdminDashboard page translations
- `userManagement`: UserManagement page translations
- `scheduledTasks`: ScheduledTaskManagement and ScheduledTaskDetail translations
- `githubTaskHistory`: GitHubTaskHistory page translations

**Existing Namespaces to Verify:**
- `common`: Shared translations (buttons, actions, status)
- `nav`: Navigation menu items
- `apiDocs`: API documentation page
- `productDashboard`: Product dashboard page
- All other namespaces from Phases 1-3

## Components and Interfaces

### Translation Key Structure

Each locale file (zh-CN.json, en-US.json) follows this structure:

```typescript
interface LocaleFile {
  common: CommonTranslations;
  nav: NavigationTranslations;
  productMetrics: ProductMetricsTranslations;
  adminDashboard: AdminDashboardTranslations;
  userManagement: UserManagementTranslations;
  scheduledTasks: ScheduledTasksTranslations;
  githubTaskHistory: GitHubTaskHistoryTranslations;
  // ... other namespaces
}

interface ProductMetricsTranslations {
  title: string;
  description: string;
  createButton: string;
  table: {
    name: string;
    type: string;
    unit: string;
    status: string;
    createdAt: string;
    actions: string;
  };
  stats: {
    total: string;
    enabled: string;
    disabled: string;
  };
  types: {
    githubStar: string;
    githubFork: string;
    githubWatch: string;
    githubIssue: string;
    githubPr: string;
    httpApi: string;
    custom: string;
  };
  actions: {
    view: string;
    edit: string;
    delete: string;
    configure: string;
  };
  messages: {
    deleteConfirm: string;
    deleteDescription: string;
    deleteSuccess: string;
    deleteFailed: string;
    statusUpdateSuccess: string;
    statusUpdateFailed: string;
    fetchFailed: string;
  };
  status: {
    enabled: string;
    disabled: string;
  };
  empty: string;
  totalRecords: string;
}

interface AdminDashboardTranslations {
  title: string;
  welcome: string;
  quickActions: {
    users: {
      title: string;
      description: string;
      stats: string;
    };
    tasks: {
      title: string;
      description: string;
      stats: string;
    };
  };
  stats: {
    totalUsers: string;
    activeUsers: string;
    bannedUsers: string;
    adminUsers: string;
    totalTasks: string;
    activeTasks: string;
    errorTasks: string;
    todayExecutions: string;
  };
  messages: {
    fetchFailed: string;
  };
}

interface UserManagementTranslations {
  title: string;
  search: string;
  statusFilter: {
    all: string;
    active: string;
    banned: string;
    admin: string;
  };
  table: {
    username: string;
    email: string;
    role: string;
    status: string;
    lastLogin: string;
    createdAt: string;
    actions: string;
  };
  roles: {
    admin: string;
    user: string;
  };
  status: {
    active: string;
    banned: string;
  };
  actions: {
    ban: string;
    unban: string;
    makeAdmin: string;
    removeAdmin: string;
    refresh: string;
  };
  stats: {
    totalUsers: string;
    activeUsers: string;
    bannedUsers: string;
    adminUsers: string;
  };
  messages: {
    banConfirm: string;
    unbanConfirm: string;
    makeAdminConfirm: string;
    removeAdminConfirm: string;
    banSuccess: string;
    unbanSuccess: string;
    makeAdminSuccess: string;
    removeAdminSuccess: string;
    operationFailed: string;
    fetchFailed: string;
  };
}

interface ScheduledTasksTranslations {
  title: string;
  management: {
    title: string;
    statusFilter: {
      all: string;
      active: string;
      inactive: string;
      error: string;
    };
    typeFilter: {
      all: string;
      github: string;
      custom: string;
    };
  };
  detail: {
    title: string;
    basicInfo: string;
    executionStats: string;
    recentLogs: string;
  };
  table: {
    name: string;
    type: string;
    status: string;
    cronExpr: string;
    lastRun: string;
    nextRun: string;
    successRate: string;
    actions: string;
  };
  types: {
    github: string;
    custom: string;
  };
  status: {
    active: string;
    inactive: string;
    error: string;
    success: string;
    failed: string;
    running: string;
  };
  actions: {
    view: string;
    edit: string;
    run: string;
    pause: string;
    resume: string;
    delete: string;
    viewLogs: string;
    refresh: string;
  };
  stats: {
    totalTasks: string;
    activeTasks: string;
    errorTasks: string;
    todayExecutions: string;
    todaySuccesses: string;
    totalExecutions: string;
    successCount: string;
    errorCount: string;
  };
  fields: {
    name: string;
    type: string;
    description: string;
    cronExpr: string;
    status: string;
    config: string;
    lastRun: string;
    nextRun: string;
    createdAt: string;
    updatedAt: string;
  };
  messages: {
    runConfirm: string;
    pauseConfirm: string;
    resumeConfirm: string;
    deleteConfirm: string;
    runSuccess: string;
    pauseSuccess: string;
    resumeSuccess: string;
    deleteSuccess: string;
    operationFailed: string;
    fetchFailed: string;
    noLogs: string;
  };
  logs: {
    title: string;
    status: string;
    startTime: string;
    endTime: string;
    duration: string;
    output: string;
    error: string;
    viewDetails: string;
  };
}

interface GitHubTaskHistoryTranslations {
  title: string;
  description: string;
  table: {
    taskName: string;
    status: string;
    startTime: string;
    endTime: string;
    duration: string;
    actions: string;
  };
  status: {
    success: string;
    failed: string;
    running: string;
  };
  actions: {
    viewDetails: string;
    delete: string;
    refresh: string;
    back: string;
  };
  stats: {
    totalExecutions: string;
    successCount: string;
    errorCount: string;
    successRate: string;
  };
  details: {
    title: string;
    basicInfo: string;
    output: string;
    error: string;
    noOutput: string;
    noError: string;
  };
  messages: {
    deleteConfirm: string;
    deleteSuccess: string;
    deleteFailed: string;
    fetchFailed: string;
  };
}
```

### Page Component Pattern

All pages follow this pattern for i18n integration:

```typescript
import React from 'react';
import { useTranslation } from 'react-i18next';

const PageComponent: React.FC = () => {
  const { t } = useTranslation();
  
  return (
    <div>
      <h1>{t('namespace.title')}</h1>
      <p>{t('namespace.description')}</p>
      {/* Replace all hardcoded text with t() calls */}
    </div>
  );
};
```

## Data Models

### Audit Checklist Model

The audit process will track pages using this structure:

```typescript
interface PageAuditItem {
  path: string;                    // File path relative to src/
  pageName: string;                // Human-readable page name
  hasUseTranslation: boolean;      // Whether page imports useTranslation
  hardcodedTextCount: number;      // Estimated count of hardcoded Chinese text
  missingKeys: string[];           // Translation keys that don't exist in locale files
  status: 'not_started' | 'in_progress' | 'completed';
  priority: 'high' | 'medium' | 'low';
}

interface AuditReport {
  totalPages: number;
  pagesNeedingWork: number;
  pagesCompleted: number;
  items: PageAuditItem[];
  generatedAt: Date;
}
```

### Translation Key Validation Model

```typescript
interface TranslationKeyValidation {
  key: string;                     // Full key path (e.g., "productMetrics.title")
  existsInZhCN: boolean;          // Whether key exists in zh-CN.json
  existsInEnUS: boolean;          // Whether key exists in en-US.json
  usedInFiles: string[];          // Files that reference this key
  status: 'valid' | 'missing_zh' | 'missing_en' | 'missing_both';
}

interface ValidationReport {
  totalKeys: number;
  validKeys: number;
  invalidKeys: number;
  keys: TranslationKeyValidation[];
  generatedAt: Date;
}
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*


### Property 1: Translation Key Parity

*For any* translation key referenced in the codebase, that key must exist in both zh-CN.json and en-US.json locale files with non-empty string values.

**Validates: Requirements 3.1, 4.3, 8.1, 8.2, 8.3, 8.4, 8.5, 8.6, 8.7, 8.8**

### Property 2: No Raw Translation Keys Displayed

*For any* page component and any translation key reference, the rendered output must not contain the raw translation key pattern (e.g., "namespace.key") but instead must contain the translated text.

**Validates: Requirements 3.3**

### Property 3: Translation Key Naming Convention

*For any* translation key in the locale files, the key must follow the namespace.key naming convention where namespace and key are separated by a dot and contain only alphanumeric characters and underscores.

**Validates: Requirements 5.1**

### Property 4: Language Switching Completeness

*For any* page component, when the language is switched from one language to another, all text content in the rendered output must change to reflect the new language selection.

**Validates: Requirements 6.1, 6.3, 6.4**

### Property 5: Language Preference Persistence

*For any* language selection, after switching the language and reloading the application, the system must display content in the previously selected language.

**Validates: Requirements 6.2**

### Property 6: Breadcrumb Translation Correctness

*For any* page with breadcrumbs, the breadcrumb text must be displayed in the currently selected language and must not contain raw translation keys.

**Validates: Requirements 4.5**

## Error Handling

### Missing Translation Keys

**Scenario**: A component references a translation key that doesn't exist in the locale file.

**Handling**:
1. The i18next library will return the key itself as fallback (e.g., "productMetrics.title")
2. This makes missing keys visible during development and testing
3. Property 2 (No Raw Translation Keys Displayed) will catch these issues in tests

**Prevention**:
- Add all translation keys to both locale files before refactoring components
- Use TypeScript interfaces to define translation structure
- Run validation tests before deployment

### Language Switching Failures

**Scenario**: Language switching doesn't update all text on a page.

**Handling**:
1. Identify components not using the useTranslation hook
2. Identify hardcoded text that wasn't replaced with t() calls
3. Property 4 (Language Switching Completeness) will catch these issues

**Prevention**:
- Systematic audit of all pages before implementation
- Code review to ensure all text uses t() function
- Manual testing of language switching on each page

### Inconsistent Translations

**Scenario**: Same concept has different translations across pages.

**Handling**:
1. Use common namespace for shared translations
2. Reuse translation keys where appropriate (e.g., common.save, common.cancel)
3. Document translation conventions in locale files

**Prevention**:
- Review existing translations before adding new ones
- Use descriptive key names that indicate purpose
- Maintain translation glossary for consistency

### Locale File Parsing Errors

**Scenario**: JSON syntax error in locale file prevents loading.

**Handling**:
1. Application will fail to load translations
2. Development server will show error in console
3. Build process will fail with JSON parsing error

**Prevention**:
- Use JSON linter in development
- Validate JSON structure in CI/CD pipeline
- Use TypeScript interfaces to catch structure mismatches

## Testing Strategy

### Dual Testing Approach

This feature requires both unit tests and property-based tests to ensure comprehensive coverage:

**Unit Tests**: Focus on specific examples and edge cases
- Test specific translation keys exist in both locale files
- Test specific pages render with correct translations
- Test language switching on specific pages
- Test breadcrumb rendering with translations
- Test error messages and notifications are translated

**Property-Based Tests**: Verify universal properties across all inputs
- Property 1: Translation key parity across all keys
- Property 2: No raw keys displayed across all pages
- Property 3: Key naming convention across all keys
- Property 4: Language switching completeness across all pages
- Property 5: Language preference persistence
- Property 6: Breadcrumb translation correctness

### Property-Based Testing Configuration

**Library**: fast-check (already used in the project)

**Configuration**:
- Minimum 100 iterations per property test
- Each test tagged with: `Feature: i18n-final-audit-and-fixes, Property {number}: {property_text}`

**Test Implementation Pattern**:

```typescript
import { describe, it, expect } from 'vitest';
import fc from 'fast-check';

describe('Feature: i18n-final-audit-and-fixes', () => {
  it('Property 1: Translation key parity', () => {
    // Feature: i18n-final-audit-and-fixes, Property 1: Translation Key Parity
    fc.assert(
      fc.property(
        fc.constantFrom(...allTranslationKeys),
        (key) => {
          const zhCN = getTranslation('zh-CN', key);
          const enUS = getTranslation('en-US', key);
          
          expect(zhCN).toBeDefined();
          expect(enUS).toBeDefined();
          expect(zhCN).not.toBe('');
          expect(enUS).not.toBe('');
        }
      ),
      { numRuns: 100 }
    );
  });
});
```

### Unit Test Coverage

**Translation Key Tests**:
- Verify ProductMetrics namespace exists in both locale files
- Verify all admin page namespaces exist in both locale files
- Verify specific keys like "productMetrics.title" have translations
- Verify nested keys like "productMetrics.table.name" work correctly

**Component Rendering Tests**:
- Render ProductMetrics page and verify no Chinese text appears in English mode
- Render admin pages and verify translations are applied
- Test language switching updates page content
- Test breadcrumbs display translated text

**Integration Tests**:
- Test complete user flow with language switching
- Test navigation between pages maintains language selection
- Test form submission with translated error messages
- Test table rendering with translated column headers

### Manual Testing Checklist

After implementation, manually verify:
- [ ] ProductMetrics page displays correctly in both languages
- [ ] All admin pages display correctly in both languages
- [ ] Language switcher updates all pages immediately
- [ ] No translation keys visible in UI (no "namespace.key" text)
- [ ] Breadcrumbs show translated text
- [ ] Form validation messages are translated
- [ ] Success/error notifications are translated
- [ ] Table empty states are translated
- [ ] Tooltips and help text are translated
- [ ] Confirmation dialogs are translated

### Regression Testing

Ensure existing functionality remains intact:
- [ ] All existing property-based tests pass
- [ ] All existing unit tests pass
- [ ] API integrations work correctly
- [ ] Routing and navigation work correctly
- [ ] User authentication works correctly
- [ ] Data fetching and display work correctly
