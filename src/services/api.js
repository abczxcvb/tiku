import axios from 'axios';
import { API_BASE_URL, API_ENDPOINTS } from '../config/api';

const apiClient = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json'
  }
});

export default {
  // 发送邮箱验证码
  sendVerificationCode(email) {
    return apiClient.post(API_ENDPOINTS.USER.SEND_VERIFICATION_CODE, { email });
  },
  
  // 用户注册
  register(userData) {
    return apiClient.post(API_ENDPOINTS.USER.REGISTER, userData);
  },
  
  // 用户登录
  login(credentials) {
    return apiClient.post(API_ENDPOINTS.USER.LOGIN, credentials);
  }
};