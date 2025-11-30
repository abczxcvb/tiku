# 公告功能更新说明

## 更新内容

公告功能已更新为**会话级别显示**，现在公告会在每次重新打开浏览器时重新显示。

## 行为变化

### 之前的行为
- 用户关闭公告后，状态保存在 `localStorage` 中
- 公告永久不再显示，除非手动清除浏览器数据

### 现在的行为
- 用户关闭公告后，状态保存在 `sessionStorage` 中
- 公告仅在当前浏览器会话中隐藏
- **重新打开浏览器后，公告会重新显示**
- 刷新页面时，公告仍然保持关闭状态（在同一会话中）

## 技术实现

### 修改的代码部分

1. **created() 生命周期钩子**
   ```javascript
   // 修改前
   const announcementClosed = localStorage.getItem('announcementClosed')
   
   // 修改后
   const announcementClosed = sessionStorage.getItem('announcementClosed')
   ```

2. **closeAnnouncement() 方法**
   ```javascript
   // 修改前
   localStorage.setItem('announcementClosed', 'true')
   
   // 修改后
   sessionStorage.setItem('announcementClosed', 'true')
   ```

## 用户体验

### 优点
- ✅ 重要公告不会被永久忽略
- ✅ 每次打开应用都能看到最新公告
- ✅ 用户仍可在当前会话中关闭公告
- ✅ 不会在同一会话中重复显示已关闭的公告

### 使用场景
- 🎯 系统维护通知
- 🎯 重要功能更新
- 🎯 安全提醒
- 🎯 临时公告

## 测试方法

1. **测试关闭功能**
   - 登录系统，查看公告显示
   - 点击关闭按钮，公告消失
   - 刷新页面，公告不会重新出现

2. **测试会话重置**
   - 关闭浏览器
   - 重新打开浏览器并访问应用
   - 登录后应该能再次看到公告

3. **测试多标签页**
   - 在一个标签页中关闭公告
   - 在新标签页中打开应用
   - 公告应该仍然显示（因为是新的页面加载）

## 环境变量配置

公告内容和样式的配置保持不变：

```bash
# .env 文件
VUE_APP_ANNOUNCEMENT_ENABLED=true
VUE_APP_ANNOUNCEMENT=欢迎使用知弈题库！系统将于今晚22:00-23:00进行维护...
VUE_APP_ANNOUNCEMENT_TYPE=warning
```

## 清除旧状态

如果之前测试时在 localStorage 中保存了公告关闭状态，可以通过以下方式清除：

```javascript
// 在浏览器控制台中运行
localStorage.removeItem('announcementClosed');
window.location.reload();
```

## 更新日期

更新时间：2024年当前日期
更新内容：公告显示逻辑从 localStorage 改为 sessionStorage