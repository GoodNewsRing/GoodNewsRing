# Design Document: i18n Support

## Overview

本设计文档描述了捷音坊前端应用的国际化实现方案。使用 react-i18next 作为核心库，支持中文和英文两种语言，并与 Ant Design 的国际化方案集成。

## Architecture

```
src/
├── i18n/
│   ├── index.ts          # i18n 配置和初始化
│   ├── locales/
│   │   ├── zh-CN.json    # 中文翻译
│   │   └── en-US.json    # 英文翻译
│   └── LanguageContext.tsx  # 语言上下文（可选）
├── components/
│   └── LanguageSwitcher.tsx  # 语言切换组件
└── App.tsx               # 集成 i18n Provider
```

## Components and Interfaces

### 1. i18n Configuration

```typescript
// src/i18n/index.ts
import i18n from 'i18next';
import { initReactI18next } from 'react-i18next';
import zhCN from './locales/zh-CN.json';
import enUS from './locales/en-US.json';

const resources = {
  'zh-CN': { translation: zhCN },
  'en-US': { translation: enUS },
};

i18n.use(initReactI18next).init({
  resources,
  lng: localStorage.getItem('language') || 'zh-CN',
  fallbackLng: 'zh-CN',
  interpolation: { escapeValue: false },
});

export default i18n;
```

### 2. Translation File Structure

```json
// zh-CN.json
{
  "common": {
    "save": "保存",
    "cancel": "取消",
    "delete": "删除",
    "edit": "编辑",
    "create": "创建",
    "search": "搜索",
    "loading": "加载中...",
    "success": "操作成功",
    "error": "操作失败"
  },
  "nav": {
    "dashboard": "仪表板",
    "products": "产品列表"
  },
  "login": {
    "title": "捷音坊",
    "subtitle": "战报喜报工具",
    "githubLogin": "GitHub 登录",
    "guestLogin": "游客体验",
    "terms": "服务条款",
    "privacy": "隐私政策",
    "agreement": "登录即表示同意"
  },
  "dashboard": {
    "title": "仪表板",
    "welcome": "欢迎来到捷音坊，让每一个产品增长都值得庆祝",
    "myProducts": "我的产品",
    "activeMetrics": "活跃指标",
    "teamMembers": "团队成员",
    "monthlyGrowth": "本月增长",
    "recentActivity": "最近活动",
    "quickActions": "快速操作",
    "createProduct": "创建新产品",
    "viewProducts": "查看产品",
    "teamCollaboration": "团队协作",
    "tip": "小贴士",
    "tipContent": "为产品配置通知推送，让团队第一时间收到好消息！"
  }
}
```

### 3. LanguageSwitcher Component

```typescript
// src/components/LanguageSwitcher.tsx
import React from 'react';
import { Dropdown, Button } from 'antd';
import { GlobalOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';

const languages = [
  { key: 'zh-CN', label: '中文' },
  { key: 'en-US', label: 'English' },
];

const LanguageSwitcher: React.FC = () => {
  const { i18n } = useTranslation();

  const handleChange = (key: string) => {
    i18n.changeLanguage(key);
    localStorage.setItem('language', key);
  };

  return (
    <Dropdown menu={{ items: languages, onClick: ({ key }) => handleChange(key) }}>
      <Button icon={<GlobalOutlined />} type="text" />
    </Dropdown>
  );
};
```

### 4. App Integration

```typescript
// App.tsx 修改
import { ConfigProvider } from 'antd';
import zhCN from 'antd/locale/zh_CN';
import enUS from 'antd/locale/en_US';
import { useTranslation } from 'react-i18next';
import './i18n';

const App: React.FC = () => {
  const { i18n } = useTranslation();
  const antdLocale = i18n.language === 'en-US' ? enUS : zhCN;

  return (
    <ConfigProvider locale={antdLocale}>
      {/* ... */}
    </ConfigProvider>
  );
};
```

## Data Models

### Language Configuration

| Field | Type | Description |
|-------|------|-------------|
| key | string | 语言代码 (zh-CN, en-US) |
| label | string | 显示名称 |
| antdLocale | Locale | Ant Design 语言包 |

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system.*

### Property 1: Language Persistence

*For any* language selection by the user, the selected language SHALL be persisted to localStorage and restored on page reload.

**Validates: Requirements 1.3, 1.4, 2.3**

### Property 2: Complete Translation Coverage

*For any* visible text element in the application, there SHALL exist a corresponding translation key in all supported language files.

**Validates: Requirements 3.1, 3.2, 3.3, 3.4**

### Property 3: Immediate Language Switch

*For any* language change action, all visible translated text SHALL update immediately without page reload.

**Validates: Requirements 2.2**

### Property 4: Fallback Behavior

*For any* missing translation key, the system SHALL display the fallback language translation or the key itself, never an empty string.

**Validates: Requirements 5.3**

## Error Handling

- Missing translation key: Display key name as fallback
- Invalid language code: Fall back to default language (zh-CN)
- localStorage unavailable: Use default language without persistence

## Testing Strategy

### Unit Tests
- Test language switching functionality
- Test localStorage persistence
- Test fallback behavior for missing keys

### Integration Tests
- Test Ant Design locale integration
- Test all pages render correctly in both languages
