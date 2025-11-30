# 查询统计 API 文档

## 概述

查询统计功能用于记录不同来源的题目查询次数，并提供给管理员查看。

## 认证要求

所有查询统计接口都需要管理员登录认证，需要在请求头中包含有效的 JWT token：

```
Authorization: Bearer <your_admin_jwt_token>
```

## 接口列表

### 1. 获取指定日期的查询统计

**接口地址：** `GET /api/admin/stats/daily`

**请求头：**
```
Authorization: Bearer <your_admin_jwt_token>
```

**查询参数：**
- `date`：查询日期，格式为 `YYYY-MM-DD`，默认为当天

**请求示例：**
```
GET /api/admin/stats/daily?date=2024-01-01
```

**响应示例：**
```json
{
  "success": true,
  "date": "2024-01-01",
  "data": [
    {
      "id": 1,
      "date": "2024-01-01T00:00:00Z",
      "source": "本地数据库",
      "query_count": 100,
      "created_at": "2024-01-01T12:00:00Z",
      "updated_at": "2024-01-01T18:00:00Z"
    },
    {
      "id": 2,
      "date": "2024-01-01T00:00:00Z",
      "source": "言溪题库",
      "query_count": 200,
      "created_at": "2024-01-01T12:00:00Z",
      "updated_at": "2024-01-01T18:00:00Z"
    }
  ]
}
```

### 2. 获取指定日期范围内的查询统计

**接口地址：** `GET /api/admin/stats/range`

**请求头：**
```
Authorization: Bearer <your_admin_jwt_token>
```

**查询参数：**
- `start_date`：开始日期，格式为 `YYYY-MM-DD`，必填
- `end_date`：结束日期，格式为 `YYYY-MM-DD`，必填

**请求示例：**
```
GET /api/admin/stats/range?start_date=2024-01-01&end_date=2024-01-31
```

**响应示例：**
```json
{
  "success": true,
  "start_date": "2024-01-01",
  "end_date": "2024-01-31",
  "data": [
    {
      "id": 1,
      "date": "2024-01-01T00:00:00Z",
      "source": "本地数据库",
      "query_count": 100,
      "created_at": "2024-01-01T12:00:00Z",
      "updated_at": "2024-01-01T18:00:00Z"
    }
  ]
}
```

## 错误码说明

| 错误码 | 说明 |
|--------|------|
| 400 | 请求参数错误 |
| 401 | 未授权 |
| 403 | 权限不足 |
| 500 | 服务器内部错误 |

## 常见错误响应

### 认证失败
```json
{
  "error": "用户不存在"
}
```

### 权限不足
```json
{
  "error": "权限不足，需要管理员权限"
}
```

### 参数错误
```json
{
  "error": "日期格式错误，请使用 YYYY-MM-DD 格式"
}
```