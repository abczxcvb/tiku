# 搜题历史 API 文档

## 概述

搜题历史功能记录用户的搜题记录，用户可以查看自己搜索过的前200道题目。系统会自动记录每次成功的搜题结果，包括题目、答案和来源。

## 功能特点

- **自动记录**：每次成功搜题后自动记录历史
- **数量限制**：每个用户最多保存200条历史记录
- **分页查看**：支持分页浏览历史记录
- **权限隔离**：用户只能查看自己的搜题历史
- **删除功能**：支持删除单条记录或清空所有历史

## 认证要求

所有搜题历史接口都需要用户登录认证，需要在请求头中包含有效的 JWT token：

```
Authorization: Bearer <your_jwt_token>
```

## 接口列表

### 1. 获取搜题历史列表

**接口地址：** `GET /api/user/search-history/`

**请求头：**
```
Authorization: Bearer <your_jwt_token>
```

**查询参数：**
- `page`：页码，默认为1
- `page_size`：每页数量，默认为20，最大50

**请求示例：**
```
GET /api/user/search-history/?page=1&page_size=20
```

**响应示例：**
```json
{
  "code": 1,
  "message": "获取成功",
  "data": {
    "histories": [
      {
        "id": 1,
        "user_id": 123,
        "question": "什么是HTTP协议？",
        "answer": "HTTP是超文本传输协议，用于在Web浏览器和网站服务器之间传递信息。",
        "source": "言溪题库",
        "created_at": "2024-01-01T12:00:00Z"
      },
      {
        "id": 2,
        "user_id": 123,
        "question": "Java中的多态是什么？",
        "answer": "多态是指同一个接口，使用不同的实例而执行不同操作。",
        "source": "本地数据库",
        "created_at": "2024-01-01T11:30:00Z"
      }
    ],
    "total": 150,
    "page": 1,
    "page_size": 20,
    "total_pages": 8
  }
}
```

**字段说明：**
- `id`：历史记录ID
- `user_id`：用户ID
- `question`：搜索的题目
- `answer`：找到的答案
- `source`：答案来源（本地数据库、言溪题库、网课小工具题库、硅基流动AI）
- `created_at`：搜索时间
- `total`：总记录数
- `total_pages`：总页数



### 3. 删除单个搜题历史

**接口地址：** `DELETE /api/user/search-history/{id}`

**请求头：**
```
Authorization: Bearer <your_jwt_token>
```

**路径参数：**
- `id`：历史记录ID

**请求示例：**
```
DELETE /api/user/search-history/1
```

**响应示例：**
```json
{
  "code": 1,
  "message": "删除成功"
}
```

### 4. 清空所有搜题历史

**接口地址：** `DELETE /api/user/search-history/`

**请求头：**
```
Authorization: Bearer <your_jwt_token>
```

**请求示例：**
```
DELETE /api/user/search-history/
```

**响应示例：**
```json
{
  "code": 1,
  "message": "清空成功"
}
```

## 历史记录规则

### 自动记录机制

1. **触发条件**：每次通过搜题接口成功找到答案时自动记录
2. **记录内容**：题目、答案、来源、搜索时间
3. **去重逻辑**：如果用户搜索相同题目，会更新现有记录的时间和答案
4. **数量限制**：每个用户最多保存200条记录，超出时自动删除最旧的记录

### 答案来源说明

- **本地数据库**：从系统本地题库中找到答案
- **言溪题库**：从言溪API获取答案
- **网课小工具题库**：从网课小工具API获取答案
- **硅基流动AI**：从AI模型生成答案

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

### 历史记录不存在
```json
{
  "code": 0,
  "message": "历史记录不存在"
}
```

### 参数错误
```json
{
  "code": 0,
  "message": "无效的历史记录ID"
}
```

## 使用注意事项

1. **权限控制**：用户只能访问自己的搜题历史
2. **分页限制**：每页最多50条记录，建议使用默认的20条
3. **自动管理**：系统自动维护200条记录限制，无需手动管理
4. **时间排序**：历史记录按搜索时间倒序排列（最新的在前）
5. **数据安全**：所有操作都需要有效的JWT token认证

## 使用示例

### JavaScript 示例

```javascript
// 获取搜题历史列表
const getSearchHistories = async (token, page = 1, pageSize = 20) => {
  const response = await fetch(`/api/user/search-history/?page=${page}&page_size=${pageSize}`, {
    headers: {
      'Authorization': `Bearer ${token}`
    }
  });
  return await response.json();
};

// 删除单个历史记录
const deleteSearchHistory = async (token, historyId) => {
  const response = await fetch(`/api/user/search-history/${historyId}`, {
    method: 'DELETE',
    headers: {
      'Authorization': `Bearer ${token}`
    }
  });
  return await response.json();
};

// 清空所有历史记录
const clearSearchHistory = async (token) => {
  const response = await fetch('/api/user/search-history/', {
    method: 'DELETE',
    headers: {
      'Authorization': `Bearer ${token}`
    }
  });
  return await response.json();
};
```

### cURL 示例

```bash
# 获取搜题历史列表
curl -X GET "http://localhost:3000/api/user/search-history/?page=1&page_size=20" \
  -H "Authorization: Bearer your_jwt_token"

# 获取单个历史记录详情
curl -X GET "http://localhost:3000/api/user/search-history/1" \
  -H "Authorization: Bearer your_jwt_token"

# 删除单个历史记录
curl -X DELETE "http://localhost:3000/api/user/search-history/1" \
  -H "Authorization: Bearer your_jwt_token"

# 清空所有历史记录
curl -X DELETE "http://localhost:3000/api/user/search-history/" \
  -H "Authorization: Bearer your_jwt_token"
```

## 与搜题接口的关联

搜题历史功能与现有的搜题接口 `GET /api/question/query` 无缝集成：

1. **自动记录**：每次通过搜题接口成功获取答案时，系统会自动创建历史记录
2. **无需额外操作**：用户正常使用搜题功能，历史记录会自动生成
3. **完整信息**：记录包含完整的题目、答案和来源信息
4. **实时更新**：搜题成功后立即可在历史记录中查看

## 数据统计

- 每个用户最多保存200条搜题历史
- 支持分页查看，减少单次数据传输量
- 按时间倒序排列，方便查看最近的搜题记录
- 自动去重，相同题目会更新而不是重复记录