# 私人题库 API 文档

## 概述

私人题库功能允许用户创建、管理和搜索自己的题目集合。每个用户只能访问和管理自己创建的题目。

## 认证要求

所有私人题库接口都需要用户登录认证，需要在请求头中包含有效的 JWT token：

```
Authorization: Bearer <your_jwt_token>
```

## 接口列表

### 1. 创建私人题目

**接口地址：** `POST /api/user/private-questions/`

**请求头：**
```
Content-Type: application/json
Authorization: Bearer <your_jwt_token>
```

**请求参数：**
```json
{
  "title": "题目标题",
  "quetype": "题目类型（可选）",
  "options": "选项内容（可选）",
  "ans": "答案内容"
}
```

**参数说明：**
- `title`：题目标题，必填，长度1-255字符
- `quetype`：题目类型，可选，如"单选题"、"多选题"等
- `options`：选项内容，可选，用于选择题的选项
- `ans`：答案内容，必填

**响应示例：**
```json
{
  "code": 1,
  "message": "创建题目成功",
  "data": {
    "id": 1,
    "user_id": 123,
    "title": "题目标题",
    "quetype": "单选题",
    "options": "A. 选项1\nB. 选项2\nC. 选项3\nD. 选项4",
    "ans": "A",
    "created_at": "2024-01-01T12:00:00Z",
    "updated_at": "2024-01-01T12:00:00Z"
  }
}
```

### 2. 获取私人题库列表

**接口地址：** `GET /api/user/private-questions/`

**请求头：**
```
Authorization: Bearer <your_jwt_token>
```

**查询参数：**
- `page`：页码，默认为1
- `page_size`：每页数量，默认为20，最大100

**请求示例：**
```
GET /api/user/private-questions/?page=1&page_size=20
```

**响应示例：**
```json
{
  "code": 1,
  "message": "获取成功",
  "data": {
    "questions": [
      {
        "id": 1,
        "user_id": 123,
        "title": "题目标题1",
        "quetype": "单选题",
        "options": "A. 选项1\nB. 选项2",
        "ans": "A",
        "created_at": "2024-01-01T12:00:00Z",
        "updated_at": "2024-01-01T12:00:00Z"
      }
    ],
    "total": 50,
    "page": 1,
    "page_size": 20,
    "total_pages": 3
  }
}
```

### 3. 搜索私人题库

**接口地址：** `GET /api/user/private-question-search`

**查询参数：**
- `q`：搜索关键词，必填
- `tktoken`：用户认证令牌，必填

**请求示例：**
```
GET /api/user/private-question-search?q=数学&tktoken=your_tktoken
```

**响应示例：**
```json
{
  "code": 1,
  "message": "搜索成功",
  "data": [
    {
      "id": 1,
      "user_id": 123,
      "title": "数学题目1",
      "quetype": "计算题",
      "options": "",
      "ans": "42",
      "created_at": "2024-01-01T12:00:00Z",
      "updated_at": "2024-01-01T12:00:00Z"
    }
  ]
}
```

**搜索说明：**
- 搜索范围包括题目标题和答案内容
- 支持模糊匹配
- 只搜索当前用户的私人题库
- 按创建时间倒序排列

### 4. 获取单个私人题目

**接口地址：** `GET /api/user/private-questions/{id}`

**请求头：**
```
Authorization: Bearer <your_jwt_token>
```

**路径参数：**
- `id`：题目ID

**请求示例：**
```
GET /api/user/private-questions/1
```

**响应示例：**
```json
{
  "code": 1,
  "message": "获取成功",
  "data": {
    "id": 1,
    "user_id": 123,
    "title": "题目标题",
    "quetype": "单选题",
    "options": "A. 选项1\nB. 选项2",
    "ans": "A",
    "created_at": "2024-01-01T12:00:00Z",
    "updated_at": "2024-01-01T12:00:00Z"
  }
}
```

### 5. 更新私人题目

**接口地址：** `PUT /api/user/private-questions/{id}`

**请求头：**
```
Content-Type: application/json
Authorization: Bearer <your_jwt_token>
```

**路径参数：**
- `id`：题目ID

**请求参数：**
```json
{
  "title": "更新后的题目标题",
  "quetype": "更新后的题目类型",
  "options": "更新后的选项内容",
  "ans": "更新后的答案"
}
```

**响应示例：**
```json
{
  "code": 1,
  "message": "更新成功"
}
```

### 6. 删除私人题目

**接口地址：** `DELETE /api/user/private-questions/{id}`

**请求头：**
```
Authorization: Bearer <your_jwt_token>
```

**路径参数：**
- `id`：题目ID

**请求示例：**
```
DELETE /api/user/private-questions/1
```

**响应示例：**
```json
{
  "code": 1,
  "message": "删除成功"
}
```

## 错误码说明

| 错误码 | 说明 |
|--------|------|
| 0 | 请求失败 |
| 1 | 请求成功 |

## 常见错误响应

### 认证失败
```json
{
  "code": 0,
  "message": "获取用户信息失败"
}
```

### 参数错误
```json
{
  "code": 0,
  "message": "请求参数格式错误"
}
```

### 题目不存在
```json
{
  "code": 0,
  "message": "题目不存在"
}
```

### 搜索无结果
```json
{
  "code": 0,
  "message": "未找到相关题目",
  "data": []
}
```

## 使用注意事项

1. **权限控制**：用户只能访问和管理自己创建的题目
2. **数据验证**：题目标题和答案为必填字段
3. **分页限制**：列表接口支持分页，每页最多100条记录
4. **搜索功能**：搜索接口只在当前用户的私人题库中搜索
5. **数据安全**：所有操作都需要有效的JWT token认证

## 使用示例

### JavaScript 示例

```javascript
// 创建题目
const createQuestion = async (token, questionData) => {
  const response = await fetch('/api/user/private-questions/', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'Authorization': `Bearer ${token}`
    },
    body: JSON.stringify(questionData)
  });
  return await response.json();
};

// 搜索题目
const searchQuestions = async (tktoken, keyword) => {
  const response = await fetch(`/api/user/private-question-search?q=${encodeURIComponent(keyword)}&tktoken=${tktoken}`);
  return await response.json();
};
```

### cURL 示例

```bash
# 创建题目
curl -X POST "http://localhost:3000/api/user/private-questions/" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your_jwt_token" \
  -d '{
    "title": "什么是HTTP协议？",
    "quetype": "简答题",
    "ans": "HTTP是超文本传输协议"
  }'

# 搜索题目
curl -X GET "http://localhost:3000/api/user/private-question-search?q=HTTP&tktoken=your_tktoken"
```