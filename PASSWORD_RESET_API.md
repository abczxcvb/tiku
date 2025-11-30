# 重置密码 API 文档

## 概述

本文档描述了题库系统的重置密码功能API接口，包括发送重置密码验证码和重置密码两个接口。

## 接口列表

### 1. 发送重置密码验证码

**接口地址：** `POST /api/user/send-password-reset-code`

**请求参数：**
```json
{
  "email": "user@example.com"
}
```

**参数说明：**
- `email` (string, 必填): 用户邮箱地址，必须是已注册的邮箱

**成功响应：**
```json
{
  "message": "重置密码验证码已发送到您的邮箱"
}
```

**错误响应：**
- 400: 邮箱格式不正确 / 该邮箱未注册 / 无效的请求数据
- 500: 验证码存储失败 / 邮件发送失败 / 数据库查询失败

### 2. 重置密码

**接口地址：** `POST /api/user/reset-password`

**请求参数：**
```json
{
  "email": "user@example.com",
  "code": "123456",
  "new_password": "newpassword123"
}
```

**参数说明：**
- `email` (string, 必填): 用户邮箱地址
- `code` (string, 必填): 6位数字验证码
- `new_password` (string, 必填): 新密码，长度至少6位

**成功响应：**
```json
{
  "message": "密码重置成功"
}
```

**错误响应：**
- 400: 邮箱格式不正确 / 密码长度至少6位 / 验证码已过期或不存在 / 验证码错误 / 用户不存在 / 无效的请求数据
- 500: 验证码验证失败 / 数据库查询失败 / 密码加密失败 / 密码更新失败

## 使用流程

1. **发送验证码**：用户输入邮箱，调用发送重置密码验证码接口
2. **验证邮箱**：用户查收邮件，获取6位数字验证码
3. **重置密码**：用户输入邮箱、验证码和新密码，调用重置密码接口
4. **完成重置**：系统验证通过后更新密码，用户可使用新密码登录

## 安全特性

- **验证码有效期**：验证码有效期为5分钟，过期自动失效
- **邮箱验证**：只有已注册的邮箱才能发送重置密码验证码
- **密码加密**：新密码使用bcrypt算法加密存储
- **一次性使用**：验证码使用后自动删除，防止重复使用
- **格式验证**：严格验证邮箱格式和密码长度

## 使用示例

### JavaScript 示例

```javascript
// 发送重置密码验证码
async function sendPasswordResetCode(email) {
  try {
    const response = await fetch('/api/user/send-password-reset-code', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({ email })
    });
    
    const result = await response.json();
    if (response.ok) {
      alert(result.message);
    } else {
      alert(result.message);
    }
  } catch (error) {
    console.error('发送验证码失败:', error);
  }
}

// 重置密码
async function resetPassword(email, code, newPassword) {
  try {
    const response = await fetch('/api/user/reset-password', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({
        email,
        code,
        new_password: newPassword
      })
    });
    
    const result = await response.json();
    if (response.ok) {
      alert(result.message);
      // 重置成功，跳转到登录页面
      window.location.href = '/login';
    } else {
      alert(result.message);
    }
  } catch (error) {
    console.error('重置密码失败:', error);
  }
}
```

### cURL 示例

```bash
# 发送重置密码验证码
curl -X POST http://localhost:3000/api/user/send-password-reset-code \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com"}'

# 重置密码
curl -X POST http://localhost:3000/api/user/reset-password \
  -H "Content-Type: application/json" \
  -d '{
    "email":"user@example.com",
    "code":"123456",
    "new_password":"newpassword123"
  }'
```

## 注意事项

1. **验证码时效性**：验证码有效期为5分钟，请及时使用
2. **邮箱要求**：只能为已注册的邮箱重置密码
3. **密码要求**：新密码长度至少6位
4. **频率限制**：建议在前端实现发送频率限制，避免频繁发送验证码
5. **安全提醒**：重置密码邮件包含安全提醒，如非本人操作请及时修改密码

## 错误码说明

| 状态码 | 错误信息 | 说明 |
|--------|----------|------|
| 400 | 无效的请求数据 | 请求体格式错误 |
| 400 | 邮箱格式不正确 | 邮箱地址格式不符合规范 |
| 400 | 该邮箱未注册 | 邮箱地址未在系统中注册 |
| 400 | 密码长度至少6位 | 新密码长度不符合要求 |
| 400 | 验证码已过期或不存在 | 验证码超时或未发送 |
| 400 | 验证码错误 | 输入的验证码不正确 |
| 400 | 用户不存在 | 用户记录不存在 |
| 500 | 验证码存储失败 | Redis存储异常 |
| 500 | 邮件发送失败 | SMTP服务异常 |
| 500 | 数据库查询失败 | 数据库连接或查询异常 |
| 500 | 密码加密失败 | bcrypt加密异常 |
| 500 | 密码更新失败 | 数据库更新异常 |