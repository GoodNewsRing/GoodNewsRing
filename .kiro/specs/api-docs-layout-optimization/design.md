# Design Document: API 文档页面布局优化

## Overview

本设计文档描述了 API 文档页面（/api-docs）的布局和交互优化方案。主要目标是提升文档的可读性、导航便捷性和代码示例的展示效果。采用现代化的双栏布局设计，配合语法高亮、响应式适配等功能，为开发者提供专业的 API 文档阅读体验。

## Architecture

### 页面布局架构

```
┌─────────────────────────────────────────────────────────────────┐
│                         Header (面包屑导航)                       │
├──────────────┬──────────────────────────────────────────────────┤
│              │                                                   │
│   Sidebar    │              Main Content Area                    │
│   (固定)     │                                                   │
│              │  ┌─────────────────────────────────────────────┐ │
│  - 概览      │  │  API Token 管理卡片                          │ │
│  - 上报指标   │  └─────────────────────────────────────────────┘ │
│  - JS示例    │                                                   │
│  - Python    │  ┌─────────────────────────────────────────────┐ │
│  - Go示例    │  │  Tab Panel (代码示例)                        │ │
│              │  │  ┌─────┬─────┬─────┬─────┐                  │ │
│              │  │  │概览 │上报 │ JS  │Python│                  │ │
│              │  │  └─────┴─────┴─────┴─────┘                  │ │
│              │  │                                              │ │
│              │  │  [代码块 + 语法高亮]                          │ │
│              │  │                                              │ │
│              │  └─────────────────────────────────────────────┘ │
│              │                                                   │
└──────────────┴──────────────────────────────────────────────────┘
```

### 组件层次结构

```
ApiDocs (页面组件)
├── Breadcrumb (面包屑导航)
├── PageHeader (页面标题)
├── Layout
│   ├── Sider (侧边导航)
│   │   └── NavigationMenu (导航菜单)
│   └── Content (主内容区)
│       ├── TokenManager (Token 管理卡片)
│       └── DocTabs (文档标签页)
│           ├── OverviewTab (概览)
│           ├── ReportMetricTab (上报指标)
│           ├── JavaScriptTab (JS 示例)
│           ├── PythonTab (Python 示例)
│           └── GoTab (Go 示例)
└── MobileNavigation (移动端底部导航)
```

## Components and Interfaces

### 1. NavigationSidebar 组件

```typescript
interface NavigationItem {
  key: string;
  label: string;
  icon?: React.ReactNode;
  children?: NavigationItem[];
}

interface NavigationSidebarProps {
  items: NavigationItem[];
  activeKey: string;
  onSelect: (key: string) => void;
  collapsed?: boolean;
}

const NavigationSidebar: React.FC<NavigationSidebarProps> = ({
  items,
  activeKey,
  onSelect,
  collapsed = false
}) => {
  // 使用 Ant Design Menu 组件
  // 支持展开/折叠子菜单
  // 高亮当前选中项
};
```

### 2. CodeBlock 组件

```typescript
interface CodeBlockProps {
  code: string;
  language: 'javascript' | 'typescript' | 'python' | 'go' | 'bash' | 'json';
  showLineNumbers?: boolean;
  title?: string;
  highlightLines?: number[];
}

const CodeBlock: React.FC<CodeBlockProps> = ({
  code,
  language,
  showLineNumbers = true,
  title,
  highlightLines = []
}) => {
  // 使用 Prism.js 或 highlight.js 进行语法高亮
  // 显示语言标签
  // 提供复制按钮
  // 支持行号显示
};
```

### 3. TokenManager 组件

```typescript
interface TokenManagerProps {
  token: string;
  onRegenerate: () => Promise<void>;
  loading?: boolean;
}

const TokenManager: React.FC<TokenManagerProps> = ({
  token,
  onRegenerate,
  loading = false
}) => {
  const [visible, setVisible] = useState(false);
  
  // Token 掩码显示/切换
  // 复制功能
  // 重新生成确认对话框
};
```

### 4. DocTabs 组件

```typescript
interface DocTabsProps {
  defaultActiveKey?: string;
  onTabChange?: (key: string) => void;
}

const DocTabs: React.FC<DocTabsProps> = ({
  defaultActiveKey = 'overview',
  onTabChange
}) => {
  // 从 URL hash 读取初始标签
  // 切换时更新 URL hash
  // 保存到 localStorage
};
```

## Data Models

### 导航菜单数据结构

```typescript
const navigationItems: NavigationItem[] = [
  {
    key: 'overview',
    label: 'API 概览',
    icon: <BookOutlined />
  },
  {
    key: 'authentication',
    label: '认证方式',
    icon: <KeyOutlined />,
    children: [
      { key: 'jwt-auth', label: 'JWT Token' },
      { key: 'api-token-auth', label: 'API Token' }
    ]
  },
  {
    key: 'endpoints',
    label: 'API 端点',
    icon: <ApiOutlined />,
    children: [
      { key: 'report-metric', label: '上报指标' },
      { key: 'get-products', label: '获取产品' },
      { key: 'get-metrics', label: '获取指标' }
    ]
  },
  {
    key: 'examples',
    label: '代码示例',
    icon: <CodeOutlined />,
    children: [
      { key: 'javascript', label: 'JavaScript' },
      { key: 'python', label: 'Python' },
      { key: 'go', label: 'Go' }
    ]
  }
];
```

### HTTP 方法颜色映射

```typescript
const HTTP_METHOD_COLORS: Record<string, string> = {
  GET: '#52c41a',     // 绿色
  POST: '#1890ff',    // 蓝色
  PUT: '#faad14',     // 橙色
  DELETE: '#ff4d4f',  // 红色
  PATCH: '#722ed1'    // 紫色
};
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: 代码块复制功能正确性

*For any* 代码块组件和其包含的代码内容，当用户点击复制按钮时，剪贴板中的内容应该与代码块显示的原始代码完全一致。

**Validates: Requirements 3.3**

### Property 2: Token 显示/隐藏状态切换

*For any* Token 管理组件的初始状态（隐藏），连续点击显示/隐藏按钮 N 次后，Token 的可见状态应该等于 N % 2 === 1（奇数次点击为显示，偶数次为隐藏）。

**Validates: Requirements 4.2**

### Property 3: 标签页状态持久化与 URL 同步

*For any* 标签页切换操作，切换到标签 X 后：
1. URL hash 应该更新为 #X
2. 刷新页面后，当前激活的标签应该仍然是 X
3. 直接访问带有 #X hash 的 URL，应该自动激活标签 X

**Validates: Requirements 5.2, 5.3**

### Property 4: HTTP 方法颜色区分

*For any* API 端点列表中的 HTTP 方法标签，不同的 HTTP 方法（GET、POST、PUT、DELETE）应该使用不同的颜色，且相同的 HTTP 方法在整个页面中应该使用一致的颜色。

**Validates: Requirements 7.2**

### Property 5: 主题切换响应

*For any* 系统主题设置（深色或浅色），API 文档页面的背景色、文字颜色和代码块样式应该相应地切换为对应主题的配色方案。

**Validates: Requirements 7.4**

## Error Handling

### 网络错误处理

```typescript
// Token 重新生成失败
const handleRegenerateError = (error: Error) => {
  if (error.message.includes('401')) {
    message.error('登录已过期，请重新登录');
    navigate('/login');
  } else if (error.message.includes('network')) {
    message.error('网络连接失败，请检查网络后重试');
  } else {
    message.error('重新生成 Token 失败，请稍后重试');
  }
};
```

### 剪贴板 API 兼容性处理

```typescript
const copyToClipboard = async (text: string) => {
  try {
    if (navigator.clipboard && navigator.clipboard.writeText) {
      await navigator.clipboard.writeText(text);
    } else {
      // 降级方案：使用 execCommand
      const textarea = document.createElement('textarea');
      textarea.value = text;
      document.body.appendChild(textarea);
      textarea.select();
      document.execCommand('copy');
      document.body.removeChild(textarea);
    }
    message.success('已复制到剪贴板');
  } catch (error) {
    message.error('复制失败，请手动复制');
  }
};
```

## Testing Strategy

### 单元测试

使用 Vitest 进行单元测试，覆盖以下场景：

1. **CodeBlock 组件测试**
   - 验证语法高亮正确应用
   - 验证行号显示
   - 验证复制功能

2. **TokenManager 组件测试**
   - 验证初始状态为隐藏
   - 验证显示/隐藏切换
   - 验证确认对话框显示

3. **NavigationSidebar 组件测试**
   - 验证菜单项渲染
   - 验证点击事件触发
   - 验证高亮状态

### 属性测试

使用 fast-check 进行属性测试，每个属性测试运行至少 100 次迭代：

1. **Property 1 测试**: 生成随机代码字符串，验证复制后内容一致
2. **Property 2 测试**: 生成随机点击次数，验证状态切换正确
3. **Property 3 测试**: 生成随机标签 key，验证 URL 和状态同步
4. **Property 4 测试**: 生成随机 HTTP 方法列表，验证颜色映射一致
5. **Property 5 测试**: 切换主题，验证样式变量正确应用

### 测试配置

```typescript
// vitest.config.ts
export default defineConfig({
  test: {
    environment: 'jsdom',
    globals: true,
    setupFiles: ['./src/test/setup.ts'],
  },
});
```
