import { createRouter, createWebHistory } from 'vue-router';
import Login from '@/views/Login.vue';
import Register from '@/views/Register.vue';
import ForgotPassword from '@/views/ForgotPassword.vue';
// 删除 Dashboard 的导入
import QuestionBank from '@/views/QuestionBank.vue';
import SearchHistory from '@/views/SearchHistory.vue';
import MyQuestions from '@/views/MyQuestions.vue';
import Profile from '@/views/Profile.vue';
import TokenManagement from '../views/TokenManagement.vue'
import KeyManagement from '../views/KeyManagement.vue';
import QueryStats from '../views/QueryStats.vue';


const routes = [
  {
    path: '/',
    redirect: '/profile' // 将默认路由改为题库搜索
  },
  // 删除 dashboard 路由
  {
    path: '/question-bank',
    name: 'QuestionBank',
    component: QuestionBank,
    meta: { requiresAuth: true }
  },
  {
    path: '/search-history',
    name: 'SearchHistory',
    component: SearchHistory,
    meta: { requiresAuth: true }
  },
  {
    path: '/my-questions',
    name: 'MyQuestions',
    component: MyQuestions,
    meta: { requiresAuth: true }
  },
  {
    path: '/profile',
    name: 'Profile',
    component: Profile,
    meta: { requiresAuth: true }
  },
  {
    path: '/token-management',
    name: 'TokenManagement',
    component: TokenManagement,
    meta: { requiresAuth: true }
  },
  {
    path: '/key-management',
    name: 'KeyManagement',
    component: KeyManagement,
    meta: { requiresAuth: true }
  },
  {
    path: '/query-stats',
    name: 'QueryStats',
    component: QueryStats,
    meta: { requiresAuth: true }
  },
  {
    path: '/login',
    name: 'Login',
    component: Login
  },
  {
    path: '/register',
    name: 'Register',
    component: Register
  },
  {
    path: '/forgot-password',
    name: 'ForgotPassword',
    component: ForgotPassword
  }
];

const router = createRouter({
  history: createWebHistory(),
  routes
});

// 路由守卫，检查用户是否已登录
router.beforeEach((to, from, next) => {
  const userStr = localStorage.getItem('user');
  
  if (to.matched.some(record => record.meta.requiresAuth)) {
    // 需要登录的路由
    if (!userStr) {
      next({ name: 'Login' });
      return;
    }
    
    next();
  } else {
    // 不需要登录的路由
    next();
  }
});

export default router;