# Implementation Plan: Dashboard Background Image

## Overview

本实现计划将大屏背景图片功能分解为后端数据模型扩展、API开发、前端组件开发和集成测试四个主要阶段。采用增量开发方式，确保每个步骤都可验证。

## Tasks

- [x] 1. 扩展后端数据模型
  - [x] 1.1 更新 ProductDashboardUserSettings 模型添加背景图片字段
    - 添加 `BackgroundImageURL` (string)
    - 添加 `BackgroundImageEnabled` (bool, default: false)
    - 添加 `BackgroundOpacity` (float32, default: 0.3)
    - _Requirements: 1.1, 1.2, 1.3_
  - [x] 1.2 更新 Request 和 Response 结构体
    - 扩展 `ProductDashboardUserSettingsRequest`
    - 扩展 `ProductDashboardUserSettingsResponse`
    - _Requirements: 1.4, 1.5_
  - [x] 1.3 创建数据库迁移脚本
    - 添加新字段到 product_dashboard_user_settings 表
    - _Requirements: 1.1, 1.2, 1.3_

- [x] 2. 实现后端设置服务扩展
  - [x] 2.1 更新 GetUserSettings 方法支持背景图片字段
    - 返回背景图片相关设置
    - _Requirements: 1.5_
  - [x] 2.2 更新 UpdateUserSettings 方法支持背景图片字段
    - 处理背景图片URL、启用状态、透明度的更新
    - _Requirements: 1.4_
  - [x] 2.3 编写属性测试：设置保存/读取一致性
    - **Property 2: Background Settings Round-Trip Consistency**
    - **Validates: Requirements 1.4, 1.5**

- [x] 3. 实现后端图片上传功能
  - [x] 3.1 创建图片验证器
    - 验证文件格式 (JPEG, PNG, WebP)
    - 验证文件大小 (≤5MB)
    - _Requirements: 2.1, 2.2_
  - [x] 3.2 实现图片上传 Handler
    - POST /api/products/:id/dashboard/background-image
    - 保存图片到 uploads/dashboard-backgrounds/
    - 返回图片URL
    - _Requirements: 2.3_
  - [x] 3.3 实现图片删除 Handler
    - DELETE /api/products/:id/dashboard/background-image
    - 删除服务器上的图片文件
    - 清空数据库中的URL字段
    - _Requirements: 5.6_
  - [x] 3.4 注册新路由
    - 在 routes.go 中添加图片上传和删除路由
    - _Requirements: 2.3_
  - [x] 3.5 编写属性测试：图片格式验证
    - **Property 3: Image Format Validation**
    - **Validates: Requirements 2.1**
  - [x] 3.6 编写属性测试：图片大小验证
    - **Property 4: Image Size Validation**
    - **Validates: Requirements 2.2**

- [x] 4. Checkpoint - 后端功能验证
  - 确保所有后端测试通过
  - 使用 Postman 或 curl 测试 API
  - 如有问题请询问用户

- [x] 5. 扩展前端服务层
  - [x] 5.1 更新 ProductDashboardUserSettings 接口
    - 添加 background_image_url、background_image_enabled、background_opacity 字段
    - _Requirements: 1.1, 1.2, 1.3_
  - [x] 5.2 更新 UpdateProductDashboardUserSettingsRequest 接口
    - 添加背景图片相关可选字段
    - _Requirements: 1.4_
  - [x] 5.3 添加图片上传和删除方法
    - uploadBackgroundImage(productId, file)
    - deleteBackgroundImage(productId)
    - _Requirements: 2.3, 5.6_

- [x] 6. 创建前端图片验证工具
  - [x] 6.1 实现图片格式验证函数
    - 检查 MIME 类型是否为 image/jpeg, image/png, image/webp
    - _Requirements: 2.1_
  - [x] 6.2 实现图片大小验证函数
    - 检查文件大小是否 ≤ 5MB
    - _Requirements: 2.2_
  - [x] 6.3 实现 URL 格式验证函数
    - 验证 HTTP/HTTPS URL 格式
    - _Requirements: 3.2_
  - [x] 6.4 编写属性测试：URL格式验证
    - **Property 5: URL Format Validation**
    - **Validates: Requirements 3.2**

- [x] 7. 创建 BackgroundImageUploader 组件
  - [x] 7.1 创建组件基础结构
    - 创建 components/BackgroundImageUploader/BackgroundImageUploader.tsx
    - 创建 components/BackgroundImageUploader/BackgroundImageUploader.css
    - 创建 components/BackgroundImageUploader/index.ts
    - _Requirements: 5.1_
  - [x] 7.2 实现启用/禁用开关
    - Switch 组件控制 background_image_enabled
    - _Requirements: 5.2_
  - [x] 7.3 实现透明度滑块
    - Slider 组件控制 background_opacity (0-100%)
    - _Requirements: 5.3_
  - [x] 7.4 实现图片上传功能
    - Upload 组件支持拖拽和点击上传
    - 上传前验证格式和大小
    - 显示上传进度和预览
    - _Requirements: 2.1, 2.2, 2.6, 5.4_
  - [x] 7.5 实现 URL 输入功能
    - Input 组件输入图片 URL
    - 验证 URL 格式
    - 加载并预览图片
    - _Requirements: 3.1, 3.2, 3.3, 5.4_
  - [x] 7.6 实现删除背景图片功能
    - 删除按钮清除当前背景图片
    - _Requirements: 5.6_
  - [x] 7.7 实现错误提示
    - 显示格式错误、大小错误、URL错误等提示
    - _Requirements: 2.4, 2.5, 3.4_

- [x] 8. 扩展 SettingsModal 组件
  - [x] 8.1 添加背景图片设置 Tab
    - 在 Segmented 中添加 "背景" 选项
    - _Requirements: 5.1_
  - [x] 8.2 集成 BackgroundImageUploader 组件
    - 传递当前设置和回调函数
    - _Requirements: 5.1, 5.5_
  - [x] 8.3 添加背景设置变更回调
    - onBackgroundSettingsChange prop
    - _Requirements: 5.5_

- [x] 9. 扩展 ProductDashboard 组件
  - [x] 9.1 加载背景图片设置
    - 从 userSettings 中读取背景图片配置
    - _Requirements: 1.5_
  - [x] 9.2 实现背景图片显示逻辑
    - 当 enabled 且 URL 存在时显示背景图片
    - 应用配置的透明度
    - 使用 CSS background-size: cover
    - _Requirements: 4.1, 4.2, 4.5_
  - [x] 9.3 实现默认背景回退
    - 当背景图片禁用时显示主题渐变背景
    - _Requirements: 4.3_
  - [x] 9.4 添加主题兼容层
    - 在背景图片上添加半透明遮罩
    - 确保 UI 元素可读性
    - _Requirements: 4.4, 6.1, 6.2_
  - [x] 9.5 更新 CSS 样式
    - 添加背景图片相关样式
    - 确保背景图片在最底层 (z-index)
    - _Requirements: 6.4_
  - [x] 9.6 编写属性测试：主题切换不影响背景设置
    - **Property 6: Theme Change Preserves Background Settings**
    - **Validates: Requirements 6.3**

- [x] 10. 集成和连接
  - [x] 10.1 连接 SettingsModal 与 ProductDashboard
    - 传递背景设置变更回调
    - 实时预览背景变化
    - _Requirements: 5.5_
  - [x] 10.2 保存背景设置到数据库
    - 调用 saveUserSettings 保存背景配置
    - _Requirements: 1.4_

- [x] 11. Final Checkpoint - 完整功能验证
  - 确保所有测试通过
  - 手动测试完整流程：上传图片、设置透明度、切换主题
  - 如有问题请询问用户

## Notes

- All tasks are required for complete implementation
- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation
- Property tests validate universal correctness properties
- Unit tests validate specific examples and edge cases
