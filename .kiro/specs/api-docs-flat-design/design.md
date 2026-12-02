# Design Document: API Docs Flat Design

## Overview

本设计文档描述了 API 文档页面的扁平化设计改造方案。扁平化设计（Flat Design）是一种简约的设计风格，强调：

- **简洁性**：去除不必要的装饰元素（阴影、渐变、3D效果）
- **清晰性**：使用清晰的排版和足够的留白
- **功能性**：设计服务于内容，而非装饰
- **一致性**：统一的视觉语言和交互模式

### 设计原则

1. **无阴影**：移除所有 box-shadow 效果
2. **无渐变**：使用纯色背景，移除所有 linear-gradient
3. **细边框**：使用 1px 细边框代替阴影来区分区域
4. **简洁动效**：仅保留必要的过渡效果，时长控制在 0.2s 以内
5. **清晰层次**：通过字体大小、粗细和颜色来建立视觉层次

## Architecture

### 组件层次结构

```
ApiDocs Page
├── Page Header (扁平头部)
├── Layout
│   ├── Navigation Sidebar (扁平导航)
│   └── Content
│       ├── Token Manager (扁平卡片)
│       └── Doc Tabs (扁平标签页)
│           ├── Overview Content
│           ├── Report Metric Content
│           ├── JavaScript Content
│           └── Python Content
│               └── Code Block (扁平代码块)
```

### 颜色系统

#### 浅色主题
| 用途 | 颜色值 | 说明 |
|------|--------|------|
| 页面背景 | #f7f8fa | 浅灰色背景 |
| 卡片背景 | #ffffff | 纯白色 |
| 边框颜色 | #e5e6eb | 浅灰边框 |
| 主文字 | #1d2129 | 深灰色 |
| 次要文字 | #86909c | 中灰色 |
| 主题色 | #1890ff | 蓝色 |
| 代码背景 | #f2f3f5 | 浅灰色 |

#### 深色主题
| 用途 | 颜色值 | 说明 |
|------|--------|------|
| 页面背景 | #17171a | 深色背景 |
| 卡片背景 | #232324 | 深灰色 |
| 边框颜色 | #3d3d3f | 深灰边框 |
| 主文字 | #f5f5f5 | 浅色文字 |
| 次要文字 | #8a8a8a | 中灰色 |
| 主题色 | #1890ff | 蓝色 |
| 代码背景 | #1e1e1e | 深色 |

## Components and Interfaces

### 1. Page Header

**设计要点：**
- 纯白色背景，无渐变
- 底部 1px 边框分隔
- 标题使用深色，副标题使用灰色
- 适当的内边距（24px）

### 2. Token Manager Card

**设计要点：**
- 白色背景，1px 边框
- 无阴影，无圆角或小圆角（4px）
- 按钮使用扁平样式
- 输入框使用细边框

### 3. Navigation Sidebar

**设计要点：**
- 白色背景，右侧 1px 边框
- 选中项使用浅蓝色背景
- 无阴影，无装饰性元素
- 简洁的文字和图标

### 4. Doc Tabs

**设计要点：**
- 底部线条指示器（2px）
- 无背景色变化，仅文字颜色变化
- 简洁的标签样式

### 5. Code Block

**设计要点：**
- 浅灰色背景（浅色主题）或深色背景（深色主题）
- 1px 边框，无阴影
- 移除装饰性圆点
- 简洁的头部，仅显示语言标签和复制按钮

### 6. Content Cards (Auth Cards, Info Lists, Tables)

**设计要点：**
- 白色背景，1px 边框
- 无左侧装饰条
- 简洁的分隔线
- 表格使用简单的行分隔

## Data Models

本功能为纯 CSS 样式改造，不涉及数据模型变更。

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

本功能为纯视觉样式改造，所有需求都是关于 CSS 样式的视觉呈现，不涉及可测试的功能性属性。样式的正确性将通过视觉检查来验证。

## Error Handling

本功能为纯 CSS 样式改造，不涉及错误处理逻辑。

## Testing Strategy

### 视觉测试

由于本功能是纯 CSS 样式改造，测试策略主要依赖于：

1. **手动视觉检查**：在浏览器中查看页面，确认：
   - 无阴影效果
   - 无渐变背景
   - 边框清晰可见
   - 颜色对比度适当
   - 响应式布局正常

2. **主题切换测试**：
   - 浅色主题下的视觉效果
   - 深色主题下的视觉效果
   - 主题切换时的过渡效果

3. **响应式测试**：
   - 桌面端（>992px）
   - 平板端（768px-992px）
   - 移动端（<768px）

### CSS 代码审查

确保 CSS 代码中：
- 不包含 `box-shadow` 属性（除非值为 `none`）
- 不包含 `linear-gradient` 或 `radial-gradient`
- 边框使用 1px 宽度
- 过渡时长不超过 0.2s
