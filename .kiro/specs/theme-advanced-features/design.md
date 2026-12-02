# Design Document: Theme Advanced Features

## Overview

本设计文档描述大屏监控主题系统的高级功能实现方案。在已完成的基础主题功能（分类、搜索、预览、收藏）之上，增加自定义主题创建、主题导入导出、主题定时切换、主题特效、快捷键支持、使用统计和主题推荐等高级功能。

## Architecture

### 系统架构

```
┌─────────────────────────────────────────────────────────────────────────┐
│                         ProductDashboard                                 │
├─────────────────────────────────────────────────────────────────────────┤
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────────────┐  │
│  │  ThemeProvider  │  │  SettingsModal  │  │  ThemeEffectsLayer     │  │
│  └────────┬────────┘  └────────┬────────┘  └───────────┬─────────────┘  │
│           │                    │                       │                │
│  ┌────────▼────────────────────▼───────────────────────▼──────────────┐ │
│  │                       ThemeContext (Extended)                       │ │
│  │  - currentTheme, customThemes, schedules                           │ │
│  │  - usageStats, recommendations                                      │ │
│  │  - effectSettings, keyboardShortcuts                               │ │
│  └────────┬───────────────────────────────────────────────────────────┘ │
│           │                                                             │
│  ┌────────▼───────────────────────────────────────────────────────────┐ │
│  │                       ThemeSelector (Extended)                      │ │
│  │  ┌──────────────┐ ┌──────────────┐ ┌──────────────┐ ┌────────────┐ │ │
│  │  │ ThemeEditor  │ │ ImportExport │ │ Scheduler    │ │ Statistics │ │ │
│  │  │ (New)        │ │ (New)        │ │ (New)        │ │ (New)      │ │ │
│  │  └──────────────┘ └──────────────┘ └──────────────┘ └────────────┘ │ │
│  └────────────────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────────────┘
```

### 数据流

```
User Action → ThemeSelector/ThemeEditor → ThemeContext → Dashboard
                         ↓                      ↓
                   Validation            ScheduleManager
                         ↓                      ↓
                   UserSettings API      EffectsRenderer
```

## Components and Interfaces

### ThemeConfig 接口扩展

```typescript
interface ThemeConfig {
  // 现有字段
  id: string;
  name: string;
  displayName: string;
  description: string;
  category: ThemeCategory;
  colors: ThemeColors;
  styles: ThemeStyles;
  
  // 新增字段
  isCustom?: boolean;           // 是否为自定义主题
  basedOn?: string;             // 基于哪个主题创建（克隆时）
  createdAt?: string;           // 创建时间
  effects?: ThemeEffects;       // 主题特效配置
}

interface ThemeEffects {
  particleEnabled: boolean;     // 是否启用粒子效果
  particleDensity: number;      // 粒子密度 (1-100)
  particleSpeed: number;        // 粒子速度 (1-100)
  particleType: 'dots' | 'lines' | 'stars' | 'snow';
  gradientAnimation: boolean;   // 是否启用渐变动画
  animationSpeed: number;       // 动画速度 (1-100)
}
```

### ThemeSchedule 接口

```typescript
interface ThemeSchedule {
  id: string;
  name: string;
  themeId: string;
  startTime: string;            // HH:mm 格式
  endTime: string;              // HH:mm 格式
  enabled: boolean;
  createdAt: string;
  type: 'custom' | 'daynight';  // 自定义时间或日夜模式
  daylightThemeId?: string;     // 日间主题（日夜模式）
  nightThemeId?: string;        // 夜间主题（日夜模式）
}
```

### ThemeUsageStats 接口

```typescript
interface ThemeUsageStats {
  themeId: string;
  totalDuration: number;        // 总使用时长（毫秒）
  lastUsed: string;             // 最后使用时间
  usageCount: number;           // 使用次数
}
```

### ThemeContext 扩展

```typescript
interface ThemeContextType {
  // 现有功能
  currentTheme: ThemeConfig;
  availableThemes: ThemeConfig[];
  switchTheme: (themeId: string) => void;
  // ... 其他现有功能
  
  // 自定义主题
  customThemes: ThemeConfig[];
  createCustomTheme: (theme: Partial<ThemeConfig>) => ThemeConfig;
  updateCustomTheme: (themeId: string, updates: Partial<ThemeConfig>) => void;
  deleteCustomTheme: (themeId: string) => void;
  cloneTheme: (themeId: string) => ThemeConfig;
  
  // 导入导出
  exportTheme: (themeId: string) => string;  // 返回 JSON 字符串
  importTheme: (json: string) => { success: boolean; theme?: ThemeConfig; error?: string };
  
  // 主题调度
  schedules: ThemeSchedule[];
  createSchedule: (schedule: Omit<ThemeSchedule, 'id' | 'createdAt'>) => ThemeSchedule;
  updateSchedule: (scheduleId: string, updates: Partial<ThemeSchedule>) => void;
  deleteSchedule: (scheduleId: string) => void;
  getActiveSchedule: () => ThemeSchedule | null;
  
  // 主题特效
  effectSettings: ThemeEffects;
  updateEffectSettings: (settings: Partial<ThemeEffects>) => void;
  disableAllEffects: () => void;
  
  // 使用统计
  usageStats: ThemeUsageStats[];
  getMostUsedThemes: (limit: number) => ThemeConfig[];
  getRecentlyUsedThemes: (limit: number) => ThemeConfig[];
  formatUsageDuration: (ms: number) => string;
  
  // 主题推荐
  getRecommendedThemes: () => { theme: ThemeConfig; reason: string }[];
}
```

### ThemeEditor 组件

```typescript
interface ThemeEditorProps {
  initialTheme?: ThemeConfig;   // 编辑现有主题或克隆时传入
  onSave: (theme: ThemeConfig) => void;
  onCancel: () => void;
}

interface ColorPickerField {
  key: string;
  label: string;
  path: string[];              // 颜色在 ThemeConfig 中的路径
}
```

### ThemeScheduler 组件

```typescript
interface ThemeSchedulerProps {
  schedules: ThemeSchedule[];
  onCreateSchedule: (schedule: Omit<ThemeSchedule, 'id' | 'createdAt'>) => void;
  onUpdateSchedule: (scheduleId: string, updates: Partial<ThemeSchedule>) => void;
  onDeleteSchedule: (scheduleId: string) => void;
}
```

### ThemeEffectsLayer 组件

```typescript
interface ThemeEffectsLayerProps {
  effects: ThemeEffects;
  themeColors: ThemeColors;
}
```

## Data Models

### 自定义主题存储

```typescript
// localStorage key: 'dashboard-custom-themes'
interface CustomThemesStorage {
  themes: ThemeConfig[];
  version: number;
}
```

### 主题调度存储

```typescript
// localStorage key: 'dashboard-theme-schedules'
interface SchedulesStorage {
  schedules: ThemeSchedule[];
  version: number;
}
```

### 使用统计存储

```typescript
// localStorage key: 'dashboard-theme-usage-stats'
interface UsageStatsStorage {
  stats: ThemeUsageStats[];
  currentSession: {
    themeId: string;
    startTime: number;
  } | null;
  version: number;
}
```

### 主题导出格式

```typescript
interface ThemeExportFormat {
  version: '1.0';
  exportedAt: string;
  theme: {
    name: string;
    displayName: string;
    description: string;
    category: ThemeCategory;
    colors: ThemeColors;
    styles: ThemeStyles;
    effects?: ThemeEffects;
  };
}
```

### 主题验证规则

```typescript
interface ThemeValidationResult {
  valid: boolean;
  errors: {
    field: string;
    message: string;
  }[];
}

// 验证规则
const VALIDATION_RULES = {
  name: { required: true, maxLength: 50, pattern: /^[a-z0-9-]+$/ },
  displayName: { required: true, maxLength: 100 },
  description: { required: false, maxLength: 500 },
  colors: {
    // 所有颜色必须是有效的 CSS 颜色值
    pattern: /^#[0-9A-Fa-f]{6}$|^rgba?\([^)]+\)$|^linear-gradient\([^)]+\)$/
  }
};
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Theme Validation Correctness

*For any* theme configuration, the validation function SHALL correctly identify valid themes (all required fields present with correct types and formats) and invalid themes (missing fields, invalid color formats, or constraint violations).

**Validates: Requirements 1.4, 1.7**

### Property 2: Custom Theme Persistence Round-Trip

*For any* custom theme created and saved, retrieving it from storage SHALL produce an equivalent theme configuration with the same id, colors, and all other properties.

**Validates: Requirements 1.5**

### Property 3: Theme Clone Preservation

*For any* theme that is cloned, the resulting theme SHALL have identical color values and style configurations as the original, with only the id, name, and basedOn fields being different.

**Validates: Requirements 2.2, 2.3**

### Property 4: Theme Export/Import Round-Trip

*For any* valid theme, exporting to JSON and then importing SHALL produce an equivalent theme configuration. Additionally, importing invalid JSON SHALL always return an error result.

**Validates: Requirements 3.2, 3.4, 3.5, 3.6**

### Property 5: Schedule Resolution Correctness

*For any* set of schedules and any given time, the schedule resolver SHALL return the correct active schedule based on: (1) time range matching, (2) enabled status, and (3) most recently created schedule wins for overlaps.

**Validates: Requirements 4.3, 4.4, 4.5**

### Property 6: Schedule Persistence Round-Trip

*For any* schedule configuration saved, retrieving it from storage SHALL produce an equivalent schedule with all properties preserved.

**Validates: Requirements 4.6**

### Property 7: Effects Disable Completeness

*For any* effects configuration, calling disableAllEffects SHALL result in all effect-related properties being set to their disabled state (particleEnabled: false, gradientAnimation: false).

**Validates: Requirements 5.5**

### Property 8: Particle Color Matching

*For any* theme with particle effects enabled, the particle colors SHALL be derived from the theme's color palette (primary, secondary, or accent colors).

**Validates: Requirements 5.2**

### Property 9: Keyboard Shortcut Theme Switching

*For any* list of favorite themes with N items (where N ≤ 9), pressing number key K (1 ≤ K ≤ N) SHALL switch to the K-th favorite theme.

**Validates: Requirements 6.3**

### Property 10: Usage Statistics Tracking

*For any* theme usage session, the usage duration SHALL be correctly accumulated to the theme's total duration, and the lastUsed timestamp SHALL be updated.

**Validates: Requirements 7.1, 7.4**

### Property 11: Usage Sorting Correctness

*For any* set of usage statistics, getMostUsedThemes SHALL return themes sorted by totalDuration in descending order, and getRecentlyUsedThemes SHALL return themes sorted by lastUsed in descending order.

**Validates: Requirements 7.3**

### Property 12: Duration Formatting

*For any* duration in milliseconds, formatUsageDuration SHALL produce a human-readable string (e.g., "2h 30m", "45m", "< 1m") that accurately represents the duration.

**Validates: Requirements 7.5**

### Property 13: Recommendation Algorithm

*For any* user with favorite themes and usage history, the recommendation algorithm SHALL prioritize themes that: (1) have similar color palettes to favorites (measured by color distance), and (2) belong to frequently used categories.

**Validates: Requirements 8.1, 8.3, 8.4**

## Error Handling

### 主题验证错误

- 显示具体的字段错误信息
- 高亮错误字段
- 阻止保存直到所有错误修复

### 导入错误

- JSON 解析失败：显示 "无效的 JSON 格式"
- 结构验证失败：显示具体缺失或无效的字段
- 版本不兼容：提示升级或降级

### 调度冲突

- 检测到重叠时显示警告
- 说明哪个调度将生效
- 允许用户调整或确认

### 特效性能问题

- 检测帧率下降时自动降低粒子密度
- 提供手动禁用选项
- 在低性能设备上默认禁用特效

## Testing Strategy

### 单元测试

- 主题验证函数测试
- 颜色格式验证测试
- 调度时间解析测试
- 使用时长格式化测试
- 颜色相似度计算测试

### 属性测试

使用 fast-check 进行属性测试：

1. **Theme Validation Property Test**: 生成随机主题配置，验证验证函数正确性
2. **Export/Import Round-Trip Test**: 生成随机有效主题，验证导出导入一致性
3. **Schedule Resolution Test**: 生成随机调度配置和时间点，验证调度解析正确性
4. **Usage Stats Sorting Test**: 生成随机使用统计，验证排序正确性
5. **Duration Formatting Test**: 生成随机毫秒数，验证格式化输出正确性
6. **Recommendation Algorithm Test**: 生成随机收藏和使用历史，验证推荐逻辑

### 集成测试

- 自定义主题创建完整流程
- 主题导入导出完整流程
- 调度自动切换测试
- 快捷键功能测试

### 视觉测试

- ThemeEditor 组件渲染测试
- 粒子效果渲染测试
- 渐变动画测试

