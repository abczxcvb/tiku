<template>
  <div id="app">
    <!-- 登录和注册页面使用独立布局 -->
    <div v-if="isAuthPage" class="auth-layout">
      <router-view />
    </div>
    
    <!-- 其他页面使用带侧边栏的布局 -->
    <div v-else class="layout-container">
      <!-- 移动端遮罩层 -->
      <div v-if="isMobileMenuOpen" class="mobile-overlay" @click="closeMobileMenu"></div>
      
      <div class="sidebar" :class="{ 'mobile-open': isMobileMenuOpen }">
        <div class="logo">知弈题库</div>
        <nav>
          <router-link to="/profile" class="nav-item" @click="closeMobileMenu">
            <i class="fas fa-user"></i>
            个人中心
          </router-link>
          <router-link to="/question-bank" class="nav-item" @click="closeMobileMenu">
            <i class="fas fa-search"></i>
            题库搜索
          </router-link>
          <router-link to="/search-history" class="nav-item" @click="closeMobileMenu">
            <i class="fas fa-history"></i>
            搜题历史
          </router-link>
          <router-link to="/my-questions" class="nav-item" @click="closeMobileMenu">
            <i class="fas fa-bookmark"></i>
            我的题目
          </router-link>
        </nav>
        
        <div class="sidebar-footer">
          <div class="icp-info">
            <a href="https://beian.miit.gov.cn/" target="_blank" rel="noopener noreferrer">
              豫ICP备2025139425号-1
            </a>
          </div>
        </div>
      </div>
      <div class="main-content">
        <div class="header">
          <!-- 移动端汉堡菜单按钮 -->
          <button class="mobile-menu-btn" @click="toggleMobileMenu">
            <i class="fas fa-bars"></i>
          </button>
          <div class="user-info">
            <span class="username">{{ username }}</span>
            <button @click="logout" class="logout-btn">退出登录</button>
          </div>
        </div>
        
        <!-- 公告栏 -->
        <div v-if="showAnnouncement" class="announcement-bar" :class="`announcement-${announcementType}`">
          <div class="announcement-content">
            <i class="announcement-icon" :class="getAnnouncementIcon()"></i>
            <div class="announcement-text" v-html="parsedAnnouncementText"></div>
            <button class="announcement-close" @click="closeAnnouncement">
              <i class="fas fa-times"></i>
            </button>
          </div>
        </div>
        
        <div class="content">
          <router-view />
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { ANNOUNCEMENT_TEXT, ANNOUNCEMENT_TYPE, ANNOUNCEMENT_ENABLED } from './config/api'
import { marked } from 'marked'

export default {
  name: 'App',
  data() {
    return {
      username: '',
      userRole: '',
      isMobileMenuOpen: false,
      announcementText: ANNOUNCEMENT_TEXT,
      announcementType: ANNOUNCEMENT_TYPE,
      announcementEnabled: ANNOUNCEMENT_ENABLED,
      announcementClosed: false
    }
  },
  computed: {
    parsedAnnouncementText() {
      if (!this.announcementText) return ''
      return marked(this.announcementText, { breaks: true })
    },
    isLoggedIn() {
      return localStorage.getItem('user') !== null && localStorage.getItem('token') !== null
    },
    isAuthPage() {
      return this.$route.name === 'Login' || this.$route.name === 'Register' || this.$route.name === 'ForgotPassword'
    },
    isAdmin() {
      return this.userRole === 'admin'
    },
    showAnnouncement() {
      return this.announcementEnabled && 
             this.announcementText && 
             !this.announcementClosed && 
             this.isLoggedIn && 
             !this.isAuthPage
    }
  },
  created() {
    const userStr = localStorage.getItem('user')
    if (userStr) {
      const user = JSON.parse(userStr)
      this.username = user.username
      this.userRole = user.role || ''
    }
    
    // 检查公告是否已被关闭（基于会话存储，每次打开页面都重新显示）
    const announcementClosed = sessionStorage.getItem('announcementClosed')
    if (announcementClosed === 'true') {
      this.announcementClosed = true
    }
  },
  methods: {
    logout() {
      localStorage.removeItem('user')
      localStorage.removeItem('token')
      this.$router.push('/login')
    },
    toggleMobileMenu() {
      this.isMobileMenuOpen = !this.isMobileMenuOpen
    },
    closeMobileMenu() {
      this.isMobileMenuOpen = false
    },
    closeAnnouncement() {
      this.announcementClosed = true
      // 将关闭状态保存到sessionStorage，仅在当前会话中有效，重新打开浏览器后会重新显示
      sessionStorage.setItem('announcementClosed', 'true')
    },
    getAnnouncementIcon() {
      const iconMap = {
        'info': 'fas fa-info-circle',
        'warning': 'fas fa-exclamation-triangle',
        'success': 'fas fa-check-circle',
        'error': 'fas fa-times-circle'
      }
      return iconMap[this.announcementType] || 'fas fa-info-circle'
    }
  }
}
</script>

<style>
body {
  margin: 0;
  font-family: Arial, sans-serif;
}

#app {
  height: 100vh;
}

.layout-container {
  display: flex;
  height: 100vh;
}




.sidebar {
  width: 250px;
  background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
  color: white;
  padding: 20px 0 0 0;
  box-shadow: 2px 0 10px rgba(0, 0, 0, 0.1);
  position: relative;
  transition: transform 0.3s ease;
  display: flex;
  flex-direction: column;
}

.sidebar::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: linear-gradient(135deg, #4facfe 0%, #00f2fe 50%, #ffffff 100%);
  opacity: 0.9;
  z-index: -1;
}

.logo {
  font-size: 26px;
  font-weight: bold;
  text-align: center;
  padding: 25px 0;
  border-bottom: 1px solid rgba(255, 255, 255, 0.2);
  margin-bottom: 10px;
  text-shadow: 0 2px 4px rgba(0, 0, 0, 0.3);
  letter-spacing: 1px;
}

nav {
  flex: 1;
}

.sidebar-footer {
  margin-top: auto;
  padding: 20px 0;
  border-top: 1px solid rgba(255, 255, 255, 0.2);
}

.sidebar-footer .icp-info {
  text-align: center;
}

.sidebar-footer .icp-info a {
  color: rgba(255, 255, 255, 0.7);
  text-decoration: none;
  font-size: 11px;
  transition: color 0.3s ease;
}

.sidebar-footer .icp-info a:hover {
  color: rgba(255, 255, 255, 0.9);
}

.nav-item {
  display: flex;
  align-items: center;
  padding: 16px 25px;
  color: white;
  text-decoration: none;
  transition: all 0.3s ease;
  margin: 5px 15px;
  border-radius: 10px;
  font-weight: 500;
  position: relative;
  overflow: hidden;
}

.nav-item i {
  margin-right: 12px;
  font-size: 16px;
  width: 20px;
  text-align: center;
}

.nav-item::before {
  content: '';
  position: absolute;
  top: 0;
  left: -100%;
  width: 100%;
  height: 100%;
  background: linear-gradient(90deg, transparent, rgba(255, 255, 255, 0.2), transparent);
  transition: left 0.5s;
}

.nav-item:hover {
  background-color: rgba(255, 255, 255, 0.15);
  transform: translateX(5px);
  box-shadow: 0 4px 15px rgba(0, 0, 0, 0.2);
}

.nav-item:hover::before {
  left: 100%;
}

.nav-item.router-link-active {
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.25), rgba(255, 255, 255, 0.15));
  box-shadow: 0 4px 15px rgba(0, 0, 0, 0.2);
  
  transform: translateX(5px);
}

.nav-item.router-link-active::after {
  content: '';
  position: absolute;
  right: 15px;
  top: 50%;
  transform: translateY(-50%);
  width: 6px;
  height: 6px;
  background: #fff;
  border-radius: 50%;
  box-shadow: 0 0 10px rgba(255, 255, 255, 0.8);
}

.main-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  background-color: #f5f6fa;
}

.header {
  background-color: white;
  padding: 15px 30px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.mobile-menu-btn {
  display: none;
  background: none;
  border: none;
  font-size: 20px;
  color: #333;
  cursor: pointer;
  padding: 8px;
  border-radius: 4px;
  transition: background-color 0.3s ease;
}

.mobile-menu-btn:hover {
  background-color: #f0f0f0;
}

.user-info {
  display: flex;
  justify-content: flex-end;
  align-items: center;
  gap: 15px;
}

.username {
  font-weight: 500;
  color: #333;
}

.logout-btn {
  padding: 8px 16px;
  background-color: #f44336;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}

.logout-btn:hover {
  background-color: #d32f2f;
}

.content {
  flex: 1;
  padding: 20px;
  overflow-y: auto;
}

/* 移动端遮罩层 */
.mobile-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: rgba(0, 0, 0, 0.5);
  z-index: 998;
  display: none;
}

/* 移动端响应式设计 */
@media (max-width: 768px) {
  .layout-container {
    position: relative;
  }
  
  .sidebar {
    position: fixed;
    top: 0;
    left: 0;
    height: 100vh;
    z-index: 999;
    transform: translateX(-100%);
    width: 280px;
  }
  
  .sidebar.mobile-open {
    transform: translateX(0);
  }
  
  .mobile-overlay {
    display: block;
  }
  
  .main-content {
    width: 100%;
    margin-left: 0;
  }
  
  .mobile-menu-btn {
    display: block;
  }
  
  .header {
    padding: 12px 20px;
  }
  
  .user-info {
    gap: 10px;
  }
  
  .username {
    display: none;
  }
  
  .logout-btn {
    padding: 6px 12px;
    font-size: 14px;
  }
  
  .content {
    padding: 15px;
  }
  
  .nav-item {
    padding: 18px 25px;
    font-size: 16px;
    margin: 8px 15px;
  }
  
  .nav-item i {
    font-size: 18px;
    margin-right: 15px;
  }
  
  .logo {
    font-size: 24px;
    padding: 30px 0;
  }
}

@media (max-width: 480px) {
  .sidebar {
    width: 260px;
  }
  
  .header {
    padding: 10px 15px;
  }
  
  .content {
    padding: 10px;
  }
  
  .nav-item {
    padding: 16px 20px;
    margin: 6px 10px;
  }
  
  .logo {
    font-size: 22px;
    padding: 25px 0;
  }
}

/* 触摸设备优化 */
@media (hover: none) and (pointer: coarse) {
  .nav-item:hover {
    transform: none;
  }
  
  .nav-item:active {
    background-color: rgba(255, 255, 255, 0.2);
    transform: scale(0.98);
  }
  
  .mobile-menu-btn:hover {
    background-color: transparent;
  }
  
  .mobile-menu-btn:active {
    background-color: #e0e0e0;
  }
  
  .logout-btn:hover {
    background-color: #f44336;
  }
  
  .logout-btn:active {
    background-color: #c62828;
  }
}

/* 公告栏样式 */
.announcement-bar {
  padding: 12px 20px;
  margin: 0;
  border-left: 4px solid;
  animation: slideDown 0.3s ease-out;
}

.announcement-content {
  display: flex;
  align-items: center;
  gap: 10px;
  max-width: 100%;
}

.announcement-icon {
  font-size: 16px;
  flex-shrink: 0;
}

.announcement-text {
  flex: 1;
  font-size: 14px;
  line-height: 1.4;
  word-break: break-word;
}

/* Markdown 样式 */
.announcement-text p {
  margin: 0;
  display: inline;
}

.announcement-text strong {
  font-weight: bold;
}

.announcement-text em {
  font-style: italic;
}

.announcement-text code {
  background-color: rgba(0, 0, 0, 0.1);
  padding: 2px 4px;
  border-radius: 3px;
  font-family: 'Courier New', monospace;
  font-size: 12px;
}

.announcement-text a {
  color: inherit;
  text-decoration: underline;
}

.announcement-text a:hover {
  opacity: 0.8;
}

.announcement-text ul,
.announcement-text ol {
  margin: 0;
  padding-left: 20px;
  display: inline-block;
}

.announcement-text li {
  margin: 0;
}

.announcement-close {
  background: none;
  border: none;
  cursor: pointer;
  padding: 4px;
  border-radius: 50%;
  width: 24px;
  height: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  transition: background-color 0.2s;
}

.announcement-close:hover {
  background-color: rgba(0, 0, 0, 0.1);
}

.announcement-close i {
  font-size: 12px;
}

/* 不同类型的公告样式 */
.announcement-info {
  background-color: #e3f2fd;
  border-color: #2196f3;
  color: #1565c0;
}

.announcement-warning {
  background-color: #fff3e0;
  border-color: #ff9800;
  color: #ef6c00;
}

.announcement-success {
  background-color: #e8f5e8;
  border-color: #4caf50;
  color: #2e7d32;
}

.announcement-error {
  background-color: #ffebee;
  border-color: #f44336;
  color: #c62828;
}

@keyframes slideDown {
  from {
    opacity: 0;
    transform: translateY(-10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

/* 移动端公告栏适配 */
@media (max-width: 768px) {
  .announcement-bar {
    padding: 10px 15px;
  }
  
  .announcement-content {
    gap: 8px;
  }
  
  .announcement-text {
    font-size: 13px;
  }
  
  .announcement-icon {
    font-size: 14px;
  }
}

@media (max-width: 480px) {
  .announcement-bar {
    padding: 8px 10px;
  }
  
  .announcement-text {
    font-size: 12px;
  }
  
  .announcement-close {
    width: 20px;
    height: 20px;
  }
  
  .announcement-close i {
    font-size: 10px;
  }
}
</style>

