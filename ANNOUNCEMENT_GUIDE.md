# 公告功能使用指南

## 功能概述

公告功能允许管理员通过环境变量设置系统公告，用户登录后会在主界面顶部看到公告栏。

## 环境变量配置

在项目根目录的 `.env` 文件中配置以下环境变量：

```bash
# 是否启用公告功能
VUE_APP_ANNOUNCEMENT_ENABLED=true

# 公告内容
VUE_APP_ANNOUNCEMENT=欢迎使用知弈题库！系统将于今晚22:00-23:00进行维护，期间可能无法正常使用，请合理安排使用时间。

# 公告类型: info, warning, success, error
VUE_APP_ANNOUNCEMENT_TYPE=warning
```

## 配置说明

### VUE_APP_ANNOUNCEMENT_ENABLED
- **类型**: Boolean (字符串形式)
- **默认值**: `false`
- **说明**: 控制是否启用公告功能
- **可选值**: `true` 或 `false`

### VUE_APP_ANNOUNCEMENT
- **类型**: String
- **默认值**: 空字符串
- **说明**: 公告的具体内容
- **注意**: 支持换行和特殊字符

### VUE_APP_ANNOUNCEMENT_TYPE
- **类型**: String
- **默认值**: `info`
- **说明**: 公告的类型，影响显示样式和图标
- **可选值**:
  - `info`: 信息类公告（蓝色主题）
  - `warning`: 警告类公告（橙色主题）
  - `success`: 成功类公告（绿色主题）
  - `error`: 错误类公告（红色主题）

## 功能特性

1. **响应式设计**: 公告栏在移动端和桌面端都有良好的显示效果
2. **可关闭**: 用户可以点击关闭按钮隐藏公告
3. **持久化**: 用户关闭公告后，状态会保存到localStorage，刷新页面不会重新显示
4. **动画效果**: 公告栏显示时有滑入动画效果
5. **图标显示**: 根据公告类型自动显示对应的图标
6. **自动换行**: 长文本内容会自动换行显示

## 显示条件

公告栏只在以下条件全部满足时显示：
- 公告功能已启用 (`VUE_APP_ANNOUNCEMENT_ENABLED=true`)
- 公告内容不为空
- 用户已登录
- 不在登录/注册/忘记密码页面
- 用户未手动关闭公告

## 样式定制

如需修改公告栏样式，可以在 `src/App.vue` 文件中找到以下CSS类：

- `.announcement-bar`: 公告栏容器
- `.announcement-content`: 公告内容容器
- `.announcement-icon`: 公告图标
- `.announcement-text`: 公告文本
- `.announcement-close`: 关闭按钮
- `.announcement-info`: 信息类公告样式
- `.announcement-warning`: 警告类公告样式
- `.announcement-success`: 成功类公告样式
- `.announcement-error`: 错误类公告样式

## 使用示例

### 系统维护通知
```bash
VUE_APP_ANNOUNCEMENT_ENABLED=true
VUE_APP_ANNOUNCEMENT=系统将于今晚22:00-23:00进行维护升级，期间服务可能中断，请提前保存您的工作。
VUE_APP_ANNOUNCEMENT_TYPE=warning
```

### 新功能发布
```bash
VUE_APP_ANNOUNCEMENT_ENABLED=true
VUE_APP_ANNOUNCEMENT=🎉 新功能上线！现在支持批量导入题目，快去个人中心体验吧！
VUE_APP_ANNOUNCEMENT_TYPE=success
```

### 重要提醒
```bash
VUE_APP_ANNOUNCEMENT_ENABLED=true
VUE_APP_ANNOUNCEMENT=请注意：为了账户安全，请定期更换密码，不要与他人分享您的账户信息。
VUE_APP_ANNOUNCEMENT_TYPE=info
```

### 紧急通知
```bash
VUE_APP_ANNOUNCEMENT_ENABLED=true
VUE_APP_ANNOUNCEMENT=紧急通知：检测到异常访问，如非本人操作请立即修改密码并联系客服。
VUE_APP_ANNOUNCEMENT_TYPE=error
```

## 注意事项

1. 修改环境变量后需要重启开发服务器才能生效
2. 生产环境部署时，需要在服务器或部署平台设置对应的环境变量
3. 公告内容建议控制在合理长度，避免影响用户体验
4. 建议根据公告的重要程度选择合适的类型
5. 用户关闭公告的状态会保存在浏览器本地，清除浏览器数据会重置此状态