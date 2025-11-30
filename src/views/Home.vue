<template>
  <div class="home-container">
    <h1>欢迎回来，{{ username }}</h1>
    <button @click="logout" class="logout-btn">退出登录</button>
  </div>
</template>

<script>
export default {
  name: 'HomePage', // 修改为多词组件名
  data() {
    return {
      username: ''
    };
  },
  created() {
    // 从本地存储获取用户信息
    const userStr = localStorage.getItem('user');
    if (userStr) {
      const user = JSON.parse(userStr);
      this.username = user.username;
    }
  },
  methods: {
    logout() {
      // 清除本地存储的用户信息
      localStorage.removeItem('user');
      // 跳转到登录页
      this.$router.push('/login');
    }
  }
};
</script>

<style scoped>
.home-container {
  max-width: 800px;
  margin: 0 auto;
  padding: 20px;
  text-align: center;
}

h1 {
  margin-bottom: 20px;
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
</style>