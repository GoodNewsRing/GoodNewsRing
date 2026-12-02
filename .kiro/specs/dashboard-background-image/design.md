# Design Document: Dashboard Background Image

## Overview

本设计文档描述了为产品大屏监控页面添加自定义背景图片功能的技术实现方案。该功能允许用户为每个项目设置独立的背景图片，支持图片上传和URL配置两种方式，并提供透明度调节以确保UI元素的可读性。

## Architecture

### 系统架构图

```mermaid
graph TB
    subgraph Frontend["前端 (React)"]
        UI[SettingsModal]
        BG[BackgroundImageUploader]
        PD[ProductDashboard]
        SVC[productDashboardUserSettingsService]
    end
    
    subgraph Backend["后端 (Go)"]
        H[Handler]
        S[Service]
        DB[(Database)]
        FS[File Storage]
    end
    
    UI --> BG
    BG --> SVC
    SVC --> H
    H --> S
    S --> DB
    S --> FS
    PD --> SVC
```

### 数据流

1. 用户在设置弹窗中上传图片或输入URL
2. 前端验证图片格式和大小
3. 如果是上传，调用后端上传API存储图片
4. 保存背景图片设置到数据库
5. ProductDashboard加载设置并应用背景图片

## Components and Interfaces

### 1. 后端数据模型扩展

扩展 `ProductDashboardUserSettings` 模型，添加背景图片相关字段：

```go
// ProductDashboardUserSettings 产品大屏用户设置
type ProductDashboardUserSettings struct {
    // ... 现有字段 ...
    
    // 背景图片设置
    BackgroundImageURL     string  `json:"background_image_url" gorm:"type:text"`
    BackgroundImageEnabled bool    `json:"background_image_enabled" gorm:"default:false"`
    BackgroundOpacity      float32 `json:"background_opacity" gorm:"default:0.3"`
}
```

### 2. 后端API接口

#### 2.1 图片上传接口

```go
// POST /api/products/:id/dashboard/background-image
// 上传背景图片
func (h *ProductDashboardUserSettingsHandler) UploadBackgroundImage(c *gin.Context)

// DELETE /api/products/:id/dashboard/background-image
// 删除背景图片
func (h *ProductDashboardUserSettingsHandler) DeleteBackgroundImage(c *gin.Context)
```

#### 2.2 请求/响应结构

```go
// ProductDashboardUserSettingsRequest 扩展
type ProductDashboardUserSettingsRequest struct {
    // ... 现有字段 ...
    BackgroundImageURL     *string  `json:"background_image_url,omitempty"`
    BackgroundImageEnabled *bool    `json:"background_image_enabled,omitempty"`
    BackgroundOpacity      *float32 `json:"background_opacity,omitempty"`
}

// ProductDashboardUserSettingsResponse 扩展
type ProductDashboardUserSettingsResponse struct {
    // ... 现有字段 ...
    BackgroundImageURL     string  `json:"background_image_url"`
    BackgroundImageEnabled bool    `json:"background_image_enabled"`
    BackgroundOpacity      float32 `json:"background_opacity"`
}
```

### 3. 前端组件

#### 3.1 BackgroundImageUploader 组件

```typescript
interface BackgroundImageUploaderProps {
  imageUrl: string;
  enabled: boolean;
  opacity: number;
  onImageChange: (url: string) => void;
  onEnabledChange: (enabled: boolean) => void;
  onOpacityChange: (opacity: number) => void;
  onRemove: () => void;
  productId: number;
}
```

#### 3.2 前端服务扩展

```typescript
// ProductDashboardUserSettings 接口扩展
export interface ProductDashboardUserSettings {
  // ... 现有字段 ...
  background_image_url: string;
  background_image_enabled: boolean;
  background_opacity: number;
}

// 新增方法
async uploadBackgroundImage(productId: number, file: File): Promise<{ url: string }>;
async deleteBackgroundImage(productId: number): Promise<void>;
```

### 4. 图片验证器

```typescript
interface ImageValidationResult {
  valid: boolean;
  error?: string;
}

const ALLOWED_FORMATS = ['image/jpeg', 'image/png', 'image/webp'];
const MAX_FILE_SIZE = 5 * 1024 * 1024; // 5MB

function validateImage(file: File): ImageValidationResult;
function validateImageUrl(url: string): Promise<ImageValidationResult>;
```

## Data Models

### 数据库表结构变更

```sql
ALTER TABLE product_dashboard_user_settings
ADD COLUMN background_image_url TEXT DEFAULT '',
ADD COLUMN background_image_enabled BOOLEAN DEFAULT FALSE,
ADD COLUMN background_opacity DECIMAL(3,2) DEFAULT 0.30;
```

### 文件存储

上传的背景图片存储在服务器的 `uploads/dashboard-backgrounds/` 目录下，文件命名格式：
```
{product_id}_{user_id}_{timestamp}.{extension}
```



## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Background Settings Data Model Completeness

*For any* ProductDashboardUserSettings object, it SHALL contain valid background_image_url (string), background_image_enabled (boolean), and background_opacity (float between 0.0 and 1.0) fields.

**Validates: Requirements 1.1, 1.2, 1.3**

### Property 2: Background Settings Round-Trip Consistency

*For any* valid background image settings (URL, enabled state, opacity), saving the settings and then retrieving them SHALL return equivalent values.

**Validates: Requirements 1.4, 1.5**

### Property 3: Image Format Validation

*For any* file with a MIME type, the Image_Validator SHALL accept only files with types in ['image/jpeg', 'image/png', 'image/webp'] and reject all others.

**Validates: Requirements 2.1**

### Property 4: Image Size Validation

*For any* file, the Image_Validator SHALL accept files with size ≤ 5MB and reject files with size > 5MB.

**Validates: Requirements 2.2**

### Property 5: URL Format Validation

*For any* string input, the Image_Validator SHALL accept only strings that match a valid HTTP/HTTPS URL pattern and reject invalid URL formats.

**Validates: Requirements 3.2**

### Property 6: Theme Change Preserves Background Settings

*For any* ProductDashboard with background image settings, changing the theme SHALL NOT modify the background_image_url, background_image_enabled, or background_opacity values.

**Validates: Requirements 6.3**

## Error Handling

### 前端错误处理

| 错误场景 | 错误消息 | 处理方式 |
|---------|---------|---------|
| 图片格式不支持 | "仅支持 JPEG、PNG、WebP 格式的图片" | 显示错误提示，不上传 |
| 图片大小超限 | "图片大小不能超过 5MB" | 显示错误提示，不上传 |
| URL格式无效 | "请输入有效的图片URL" | 显示错误提示 |
| 图片加载失败 | "无法加载图片，请检查URL是否正确" | 显示错误提示 |
| 上传失败 | "图片上传失败，请重试" | 显示错误提示，允许重试 |
| 保存设置失败 | "保存设置失败" | 显示错误提示，回滚状态 |

### 后端错误处理

| 错误场景 | HTTP状态码 | 错误响应 |
|---------|-----------|---------|
| 未授权访问 | 401 | `{"error": "未授权"}` |
| 无权限访问产品 | 403 | `{"error": "无权限访问该产品"}` |
| 产品不存在 | 404 | `{"error": "产品不存在"}` |
| 文件格式无效 | 400 | `{"error": "不支持的图片格式"}` |
| 文件大小超限 | 400 | `{"error": "图片大小超过限制"}` |
| 服务器存储失败 | 500 | `{"error": "图片存储失败"}` |

## Testing Strategy

### 单元测试

1. **图片验证器测试**
   - 测试各种文件格式的验证
   - 测试文件大小边界值
   - 测试URL格式验证

2. **数据模型测试**
   - 测试字段默认值
   - 测试透明度范围约束

### 属性测试

使用 Go 的 `testing/quick` 或 `gopter` 进行属性测试：

1. **Property 1**: 生成随机设置对象，验证字段完整性
2. **Property 2**: 生成随机设置，保存后读取验证一致性
3. **Property 3**: 生成随机MIME类型，验证格式过滤
4. **Property 4**: 生成随机文件大小，验证大小限制
5. **Property 5**: 生成随机字符串，验证URL格式检测
6. **Property 6**: 生成随机主题切换序列，验证背景设置不变

### 集成测试

1. 完整的图片上传流程测试
2. 设置保存和加载流程测试
3. 前后端API交互测试

### 测试配置

- 属性测试最少运行 100 次迭代
- 每个属性测试需标注对应的设计文档属性编号
- 标签格式: **Feature: dashboard-background-image, Property {number}: {property_text}**
