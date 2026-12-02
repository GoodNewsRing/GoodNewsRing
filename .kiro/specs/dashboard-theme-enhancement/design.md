# Design Document: Dashboard Theme Enhancement

## Overview

本设计文档描述大屏监控主题系统的增强方案。主要目标是扩展主题数量、优化主题配色质量、增加主题分类和搜索功能，以及提供主题预览和收藏功能。

## Architecture

### 系统架构

```
┌─────────────────────────────────────────────────────────────┐
│                    ProductDashboard                          │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────┐ │
│  │  ThemeProvider  │  │  SettingsModal  │  │ PreviewBar  │ │
│  └────────┬────────┘  └────────┬────────┘  └──────┬──────┘ │
│           │                    │                   │        │
│  ┌────────▼────────────────────▼───────────────────▼──────┐ │
│  │                    ThemeContext                         │ │
│  │  - currentTheme                                         │ │
│  │  - previewTheme                                         │ │
│  │  - isPreviewMode                                        │ │
│  │  - favorites                                            │ │
│  └────────┬────────────────────────────────────────────────┘ │
│           │                                                  │
│  ┌────────▼────────────────────────────────────────────────┐ │
│  │                  ThemeSelector                           │ │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌────────────┐  │ │
│  │  │ Search   │ │ Category │ │ Favorites│ │ ThemeCards │  │ │
│  │  │ Input    │ │ Tabs     │ │ Section  │ │ Grid       │  │ │
│  │  └──────────┘ └──────────┘ └──────────┘ └────────────┘  │ │
│  └─────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

### 数据流

```
User Action → ThemeSelector → ThemeContext → Dashboard CSS Variables
                    ↓
              UserSettings API (persist)
```

## Components and Interfaces

### ThemeConfig 接口扩展

```typescript
interface ThemeConfig {
  id: string;
  name: string;
  displayName: string;
  description: string;
  category: ThemeCategory; // 新增：主题分类
  colors: ThemeColors;
  styles: ThemeStyles;
}

type ThemeCategory = 'tech' | 'nature' | 'minimal' | 'vibrant';

interface ThemeCategoryInfo {
  id: ThemeCategory;
  name: string;
  displayName: string;
  icon: string;
}
```

### ThemeContext 扩展

```typescript
interface ThemeContextType {
  currentTheme: ThemeConfig;
  previewTheme: ThemeConfig | null;
  isPreviewMode: boolean;
  availableThemes: ThemeConfig[];
  favorites: string[];
  searchQuery: string;
  selectedCategory: ThemeCategory | 'all';
  
  // Actions
  switchTheme: (themeId: string) => void;
  startPreview: (themeId: string) => void;
  confirmPreview: () => void;
  cancelPreview: () => void;
  toggleFavorite: (themeId: string) => void;
  setSearchQuery: (query: string) => void;
  setSelectedCategory: (category: ThemeCategory | 'all') => void;
  getFilteredThemes: () => ThemeConfig[];
}
```

### ThemeSelector 组件

```typescript
interface ThemeSelectorProps {
  onThemeChange?: (themeId: string) => void;
  showTitle?: boolean;
  compact?: boolean;
  showSearch?: boolean;
  showCategories?: boolean;
  showFavorites?: boolean;
}
```

### PreviewBar 组件

```typescript
interface PreviewBarProps {
  themeName: string;
  onConfirm: () => void;
  onCancel: () => void;
}
```

## Data Models

### 主题分类定义

```typescript
const THEME_CATEGORIES: ThemeCategoryInfo[] = [
  { id: 'tech', name: 'tech', displayName: '科技风', icon: 'RocketOutlined' },
  { id: 'nature', name: 'nature', displayName: '自然风', icon: 'CloudOutlined' },
  { id: 'minimal', name: 'minimal', displayName: '极简风', icon: 'BorderOutlined' },
  { id: 'vibrant', name: 'vibrant', displayName: '炫彩风', icon: 'StarOutlined' },
];
```

### 现有主题分类映射

| 主题ID | 分类 |
|--------|------|
| tech-blue | tech |
| dark-green | tech |
| cyberpunk | vibrant |
| minimal-black | minimal |
| quantum-orange | vibrant |
| neon-tech | tech |
| deep-ocean | nature |
| forest-green | nature |
| magic-purple | vibrant |
| charcoal-black | minimal |
| amber | nature |
| jade-green | nature |
| starry-purple | vibrant |
| aurora-green | nature |
| sakura-pink | vibrant |
| coral-red | vibrant |
| midnight-blue | tech |

### 新增主题配置

```typescript
// 8个新主题
const NEW_THEMES: ThemeConfig[] = [
  {
    id: 'glacier-blue',
    displayName: '冰川蓝',
    category: 'nature',
    description: '清冷纯净的冰川蓝，如北极冰川般清澈透明',
    // ... colors and styles
  },
  {
    id: 'sunset-orange',
    displayName: '日落橙',
    category: 'nature',
    description: '温暖绚丽的日落橙，如黄昏天际般浪漫',
    // ... colors and styles
  },
  {
    id: 'lavender-purple',
    displayName: '薰衣草紫',
    category: 'nature',
    description: '柔和浪漫的薰衣草紫，如普罗旺斯花田般梦幻',
    // ... colors and styles
  },
  {
    id: 'ocean-deep',
    displayName: '海洋深蓝',
    category: 'nature',
    description: '深邃神秘的海洋深蓝，如深海般宁静',
    // ... colors and styles
  },
  {
    id: 'metallic-silver',
    displayName: '金属银',
    category: 'minimal',
    description: '冷峻现代的金属银，科技感与质感并存',
    // ... colors and styles
  },
  {
    id: 'rose-gold',
    displayName: '玫瑰金',
    category: 'vibrant',
    description: '优雅奢华的玫瑰金，温柔中透着高贵',
    // ... colors and styles
  },
  {
    id: 'polar-night',
    displayName: '极夜黑',
    category: 'minimal',
    description: '深邃纯粹的极夜黑，如极地长夜般静谧',
    // ... colors and styles
  },
  {
    id: 'dawn-white',
    displayName: '晨曦白',
    category: 'minimal',
    description: '清新明亮的晨曦白，如破晓时分般清透',
    // ... colors and styles
  },
];
```

### 用户设置扩展

```typescript
interface ProductDashboardUserSettings {
  // 现有字段
  theme_id: string;
  voice_enabled: boolean;
  voice_speed: number;
  voice_volume: number;
  auto_refresh: boolean;
  refresh_interval: number;
  
  // 新增字段
  favorite_themes: string[];
}
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Theme Structure Validity

*For any* theme in the theme system, it SHALL have all required properties including id, name, displayName, description, category, colors, and styles with correct types.

**Validates: Requirements 1.1, 4.3**

### Property 2: Category Filter Correctness

*For any* category selection, all themes returned by the filter function SHALL belong to the selected category.

**Validates: Requirements 1.4**

### Property 3: Preview Mode State Isolation

*For any* theme preview operation, the preview theme SHALL be applied visually but SHALL NOT be persisted to user settings until confirmed.

**Validates: Requirements 2.3**

### Property 4: Preview Cancel Reversion

*For any* preview cancellation, the dashboard SHALL revert to the exact previous theme state.

**Validates: Requirements 2.5**

### Property 5: WCAG Contrast Compliance

*For any* theme, the contrast ratio between text colors and background colors SHALL meet WCAG AA standard (minimum 4.5:1 for normal text).

**Validates: Requirements 3.2**

### Property 6: Status Color Distinction

*For any* theme, the increase and decrease status colors SHALL have a perceptual color difference (Delta E) of at least 30.

**Validates: Requirements 3.3**

### Property 7: Theme Visual Distinctness

*For any* pair of themes, the primary color difference (Delta E) SHALL be at least 15 to ensure visual distinctness.

**Validates: Requirements 4.4**

### Property 8: Favorites Toggle Correctness

*For any* favorite toggle operation, if a theme is not in favorites, adding it SHALL result in it being in favorites; if it is in favorites, removing it SHALL result in it not being in favorites.

**Validates: Requirements 5.1, 5.3**

### Property 9: Favorites Persistence Round-Trip

*For any* favorites list, saving to user settings and then loading SHALL produce an equivalent list.

**Validates: Requirements 5.4**

### Property 10: Search Filter Correctness

*For any* search query, all returned themes SHALL have the query string (case-insensitive) in either their displayName or description.

**Validates: Requirements 6.2, 6.3**

## Error Handling

### 主题加载失败

- 如果主题配置加载失败，使用默认主题（tech-blue）
- 显示错误提示但不阻塞用户操作

### 用户设置同步失败

- 本地状态优先更新，后台异步同步
- 同步失败时显示警告，允许重试
- 使用 localStorage 作为备份存储

### 无效主题ID

- 如果用户设置中的主题ID不存在，回退到默认主题
- 记录警告日志

## Testing Strategy

### 单元测试

- 测试主题过滤函数的正确性
- 测试收藏功能的添加/删除逻辑
- 测试搜索功能的匹配逻辑
- 测试颜色对比度计算函数

### 属性测试

使用 fast-check 进行属性测试：

1. **Theme Structure Property Test**: 生成随机主题配置，验证结构完整性
2. **Category Filter Property Test**: 生成随机分类选择，验证过滤结果
3. **Search Filter Property Test**: 生成随机搜索词，验证搜索结果
4. **Favorites Toggle Property Test**: 生成随机收藏操作序列，验证状态一致性
5. **Color Contrast Property Test**: 验证所有主题的颜色对比度

### 集成测试

- 测试主题切换的完整流程
- 测试预览模式的状态管理
- 测试用户设置的持久化

### 视觉测试

- 使用 Storybook 进行组件视觉测试
- 截图对比确保主题渲染正确
