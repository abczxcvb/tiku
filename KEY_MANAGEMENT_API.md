# 密钥管理功能 API 文档

## 概述
密钥管理功能允许管理员生成、管理密钥，用户可以通过密钥为自己添加查询次数。每个密钥只能使用一次。

## 管理员功能

### 1. 生成单个密钥
**POST** `/api/admin/keys`

**请求头：**
```
Authorization: Bearer <admin_token>
Content-Type: application/json
```

**请求体：**
```json
{
  "add_count": 10,
  "remark": "测试密钥"
}
```

**响应：**
```json
{
  "message": "密钥生成成功",
  "key": {
    "id": 1,
    "key_code": "KEY_a1b2c3d4e5f6...",
    "add_count": 10,
    "is_active": true,
    "remark": "测试密钥",
    "created_by": 1,
    "created_at": "2025-08-01T14:39:00Z"
  }
}
```

### 2. 批量生成密钥
**POST** `/api/admin/keys/batch`

**请求头：**
```
Authorization: Bearer <admin_token>
Content-Type: application/json
```

**请求体：**
```json
{
  "count": 5,
  "add_count": 20,
  "remark": "批量生成的密钥"
}
```

**响应：**
```json
{
  "message": "批量生成密钥成功",
  "count": 5,
  "keys": [
    {
      "id": 2,
      "key_code": "KEY_...",
      "add_count": 20,
      "remark": "批量生成的密钥"
    }
  ]
}
```

### 3. 获取密钥列表
**GET** `/api/admin/keys?page=1&limit=20&status=all`

**请求头：**
```
Authorization: Bearer <admin_token>
```

**查询参数：**
- `page`: 页码（默认：1）
- `limit`: 每页数量（默认：20，最大：100）
- `status`: 状态筛选（all/active/used）

**响应：**
```json
{
  "keys": [
    {
      "id": 1,
      "key_code": "KEY_...",
      "add_count": 10,
      "is_active": true,
      "remark": "测试密钥",
      "used_by": null,
      "used_at": null,
      "created_by": 1,
      "created_at": "2025-08-01T14:39:00Z"
    }
  ],
  "total": 1,
  "page": 1,
  "limit": 20
}
```

### 4. 更新密钥
**PUT** `/api/admin/keys/{id}`

**请求头：**
```
Authorization: Bearer <admin_token>
Content-Type: application/json
```

**请求体：**
```json
{
  "is_active": false,
  "remark": "已使用的密钥",
  "add_count": 15
}
```

**响应：**
```json
{
  "message": "密钥更新成功",
  "key": {
    "id": 1,
    "key_code": "KEY_...",
    "is_active": false,
    "remark": "已使用的密钥",
    "add_count": 15
  }
}
```

### 5. 删除密钥
**DELETE** `/api/admin/keys/{id}`

**请求头：**
```
Authorization: Bearer <admin_token>
```

**响应：**
```json
{
  "message": "密钥删除成功"
}
```

## 用户功能

### 使用密钥
**POST** `/api/user/use-key`

**请求头：**
```
Authorization: Bearer <user_token>
Content-Type: application/json
```

**请求体：**
```json
{
  "key_code": "KEY_a1b2c3d4e5f6..."
}
```

**响应：**
```json
{
  "message": "密钥使用成功",
  "added_count": 10,
  "total_count": 110
}
```

## 错误响应

### 常见错误码
- `400`: 请求参数错误
- `401`: 未授权（token无效或缺失）
- `403`: 权限不足（非管理员）
- `404`: 资源不存在（密钥不存在或用户不存在）
- `500`: 服务器内部错误

### 错误响应格式
```json
{
  "error": "错误描述信息"
}
```

## 密钥状态说明

- **active**: 未使用的密钥（is_active = true）
- **used**: 已使用的密钥（is_active = false）
- **all**: 所有状态的密钥

## 注意事项

1. 每个密钥只能使用一次，使用后 `is_active` 自动变为 `false`
2. 已使用的密钥（is_active = false）无法再次使用
3. 管理员功能需要admin角色权限
4. 批量生成密钥数量限制为1-100个
5. 密钥代码格式为 `KEY_` + 32位十六进制字符串
6. 使用密钥会增加用户的 `remaining_apis` 字段值，增加数量由 `add_count` 字段决定
7. 管理员可以设置每个密钥使用后增加的次数（add_count）