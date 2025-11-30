<template>
  <div class="profile">
    <h1>个人中心</h1>
    <div class="profile-card">
      <div class="profile-info">
        <h3>基本信息</h3>
        <div class="info-item">
          <label>用户名</label>
          <span>{{ userInfo.username }}</span>
        </div>
        <div class="info-item">
          <label>邮箱</label>
          <span>{{ userInfo.email }}</span>
        </div>
        <div class="info-item">
          <label>剩余API次数</label>
          <div class="api-container">
            <span>{{ userInfo.remaining_apis }}</span>
            <button @click="showProductModal" class="buy-btn">
              <i class="fas fa-shopping-cart"></i> 购买
            </button>
            <button @click="showKeyModal" class="key-btn">
              <i class="fas fa-key"></i> 密钥兑换
            </button>
          </div>
        </div>
        <div class="info-item">
          <label>题库配置</label>
          <div class="config-container">
            <button @click="openConfigModal" class="config-btn">
              <i class="fas fa-cog"></i> 查看配置
            </button>
          </div>
        </div>
        <div class="info-item">
          <label>TK Token</label>
          <div class="tktoken-container">
            <span class="tktoken-value">{{ userInfo.tktoken || '暂无' }}</span>
            <button @click="refreshTkToken" class="refresh-btn" :disabled="isRefreshing">
              {{ isRefreshing ? '刷新中...' : '刷新' }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- 商品弹窗 -->
    <div v-if="showModal" class="modal-overlay" @click="closeModal">
      <div class="modal-content" @click.stop>
        <div class="modal-header">
          <h3>购买API次数</h3>
          <button class="close-btn" @click="closeModal">&times;</button>
        </div>
        <div class="modal-body">
          <div v-if="isLoading" class="loading">
            <div class="spinner"></div>
            <p>加载中...</p>
          </div>
          <div v-else-if="error" class="error-message">
            {{ error }}
            <button @click="fetchProducts" class="retry-btn">重试</button>
          </div>
          <div v-else class="product-list">
            <div 
              v-for="product in products" 
              :key="product.id" 
              class="product-item"
              :class="{ 'selected': selectedProduct === product.id }"
              @click="selectProduct(product.id)"
            >
              <div class="product-info">
                <h4>{{ product.name }}</h4>
                <div class="product-details">
                  <span class="product-count">{{ product.count }} 次</span>
                  <span class="product-price">¥{{ product.price }}</span>
                </div>
              </div>
              <div class="product-check" v-if="selectedProduct === product.id">
                <i class="fas fa-check"></i>
              </div>
            </div>
          </div>
        </div>
        <div class="modal-footer">
          <button class="cancel-btn" @click="closeModal">取消</button>
          <button 
            class="confirm-btn" 
            :disabled="!selectedProduct || isProcessing" 
            @click="purchaseProduct"
          >
            {{ isProcessing ? '处理中...' : '确认购买' }}
          </button>
          <button class="unable-buy-btn" @click="showWechatQR">无法购买？</button>
        </div>
      </div>
    </div>

    <!-- 密钥兑换弹窗 -->
    <div v-if="showKeyExchangeModal" class="modal-overlay" @click="closeKeyModal">
      <div class="modal-content" @click.stop>
        <div class="modal-header">
          <h3>密钥兑换</h3>
          <button class="close-btn" @click="closeKeyModal">&times;</button>
        </div>
        <div class="modal-body">
          <div class="key-exchange-form">
            <div class="form-group">
              <label for="keyCode">密钥代码</label>
              <input 
                id="keyCode"
                v-model="keyCode" 
                type="text" 
                placeholder="请输入密钥代码"
                class="key-input"
              >
            </div>
            <p class="key-tip">
              <i class="fas fa-info-circle"></i>
              输入有效的密钥代码可以增加您的API查询次数
            </p>
          </div>
        </div>
        <div class="modal-footer">
          <button class="cancel-btn" @click="closeKeyModal">取消</button>
          <button 
            class="confirm-btn" 
            :disabled="!keyCode.trim() || isUsingKey" 
            @click="useKey"
          >
            {{ isUsingKey ? '兑换中...' : '确认兑换' }}
          </button>
        </div>
      </div>
    </div>

    <!-- 题库配置弹窗 -->
    <div v-if="showConfigModal" class="modal-overlay" @click="closeConfigModal">
      <div class="modal-content config-modal" @click.stop>
        <div class="modal-header">
          <h3>题库配置</h3>
          <button class="close-btn" @click="closeConfigModal">&times;</button>
        </div>
        <div class="modal-body">
          <div class="config-content">
            <div class="config-actions">
              <button @click="copyConfig" class="copy-btn">
                <i class="fas fa-copy"></i> 复制配置
              </button>
            </div>
            <div class="config-code">
              <pre><code class="language-json">{{ tikuConfig }}</code></pre>
            </div>
          </div>
        </div>
        <div class="modal-footer">
          <button class="cancel-btn" @click="closeConfigModal">关闭</button>
        </div>
      </div>
    </div>
    
    <!-- 支付二维码弹窗 -->
    <div v-if="showPaymentModal && paymentData" class="modal-overlay" @click="closePaymentModal">
      <div class="modal-content payment-modal" @click.stop>
        <div class="modal-header">
          <h3>扫码支付</h3>
          <button class="close-btn" @click="closePaymentModal">&times;</button>
        </div>
        <div class="modal-body">
          <div class="payment-content">
            <div class="payment-info">
              <h4>{{ paymentData.product_name }}</h4>
              <p class="payment-details">
                <span class="api-count">{{ paymentData.api_count }} 次API调用</span>
                <span class="payment-amount">¥{{ paymentData.amount }}</span>
              </p>
              <p class="order-no">订单号：{{ paymentData.out_trade_no }}</p>
            </div>
            <div class="qr-payment-container">
              <p class="payment-tip">请使用微信扫描下方二维码完成支付</p>
              <div class="payment-qr-container">
                <img :src="paymentData.qr_code_url" alt="支付二维码" class="payment-qr">
              </div>
              <p class="payment-note">支付完成后页面将自动刷新</p>
            </div>
          </div>
        </div>
        <div class="modal-footer">
          <button class="cancel-btn" @click="closePaymentModal">取消支付</button>
          <button class="confirm-btn" @click="refreshAfterPayment">已完成支付</button>
        </div>
      </div>
    </div>
    
    <!-- 微信二维码弹窗 -->
    <div v-if="showWechatModal" class="modal-overlay" @click="closeWechatModal">
      <div class="modal-content wechat-modal" @click.stop>
        <div class="modal-header">
          <h3>添加客服微信</h3>
          <button class="close-btn" @click="closeWechatModal">&times;</button>
        </div>
        <div class="modal-body">
          <div class="wechat-content">
            <p class="wechat-tip">扫描下方二维码添加客服微信，解决您的购买问题</p>
            <div class="qr-container">
              <img src="../assets/anqingyou.jpg" alt="客服微信二维码" class="wechat-qr">
            </div>
          </div>
        </div>
        <div class="modal-footer">
          <button class="cancel-btn" @click="closeWechatModal">关闭</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { API_BASE_URL, API_ENDPOINTS } from '../config/api';

export default {
  name: 'ProfilePage',
  data() {
    return {
      userInfo: {
        username: '',
        email: '',
        remaining_apis: 0,
        created_at: null,
        updated_at: null
      },
      tktoken: '',
      isRefreshing: false,
      showModal: false,
      products: [],
      selectedProduct: null,
      isLoading: false,
      isProcessing: false,
      error: null,
      
      // 密钥兑换相关
      showKeyExchangeModal: false,
      keyCode: '',
      isUsingKey: false,
      
      // 题库配置相关
      showConfigModal: false,
      
      // 微信二维码相关
      showWechatModal: false,
      
      // 支付订单相关
      showPaymentModal: false,
      paymentData: null
    }
  },
  computed: {
    tikuConfig() {
      const tktoken = this.userInfo.tktoken || '${token}';
      return `[
  {
    "name": "知弈题库",
    "homepage": "https://anqingyou.top/",
    "url": "${API_BASE_URL}/question/query",
    "method": "get",
    "type": "GM_xmlhttpRequest",
    "data": {
      "q": "\${title}",
      "tktoken": "${tktoken}"
    },
    "handler": "return (res)=>res.code === 0 ? [res.msg,res.msg] : [undefined,res.msg,{ai: res.ai}]"
  },
  {
    "name": "知弈题库(私人题库)",
    "homepage": "https://anqingyou.top/",
    "url": "${API_BASE_URL}/private-question-search",
    "method": "get",
    "type": "GM_xmlhttpRequest",
    "data": {
      "q": "\${title}",
      "tktoken": "${tktoken}"
    },
    "handler": "return (res)=>res.code === 0 ? [res.message, undefined] : [undefined,res.data[0].ans]"
  }

]`
    }
  },
  created() {
    this.fetchUserInfo();
  },
  methods: {
    async fetchUserInfo() {
      try {
        const token = localStorage.getItem('token');
        if (!token) {
          this.$router.push('/login');
          return;
        }

        const response = await fetch(`${API_BASE_URL}${API_ENDPOINTS.USER.INFO}`, {
          headers: {
            'Authorization': `Bearer ${token}`
          }
        });

        if (response.status === 401) {
          localStorage.removeItem('user');
          localStorage.removeItem('token');
          this.$router.push('/login');
          return;
        }

        if (!response.ok) {
          throw new Error('获取用户信息失败');
        }

        const data = await response.json();
        this.userInfo = data.user;
        localStorage.setItem('user', JSON.stringify(this.userInfo));
      } catch (error) {
        console.error('获取用户信息失败:', error);
      }
    },
    formatDate(dateString) {
      if (!dateString) return '暂无数据';
      const date = new Date(dateString);
      return date.toLocaleString('zh-CN', {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit'
      });
    },

    async refreshTkToken() {
      try {
        this.isRefreshing = true;
        const token = localStorage.getItem('token');
        if (!token) {
          this.$router.push('/login');
          return;
        }

        const response = await fetch(`${API_BASE_URL}${API_ENDPOINTS.USER.REFRESH_TKTOKEN}`, {
          method: 'POST',
          headers: {
            'Authorization': `Bearer ${token}`
          }
        });

        if (response.status === 401) {
          localStorage.removeItem('user');
          localStorage.removeItem('token');
          this.$router.push('/login');
          return;
        }

        if (!response.ok) {
          throw new Error('刷新TK Token失败');
        }

        const data = await response.json();
        this.userInfo.tktoken = data.tktoken;
      } catch (error) {
        console.error('刷新TK Token失败:', error);
      } finally {
        this.isRefreshing = false;
      }
    },

    // 显示商品弹窗
    showProductModal() {
      this.showModal = true;
      this.fetchProducts();
    },

    // 显示密钥兑换弹窗
    showKeyModal() {
      this.showKeyExchangeModal = true;
      this.keyCode = '';
    },

    // 关闭弹窗
    closeModal() {
      this.showModal = false;
      this.selectedProduct = null;
      this.error = null;
    },

    // 关闭密钥兑换弹窗
    closeKeyModal() {
      this.showKeyExchangeModal = false;
      this.keyCode = '';
      this.error = null;
    },

    // 显示题库配置弹窗
    openConfigModal() {
      this.showConfigModal = true;
    },

    // 关闭题库配置弹窗
    closeConfigModal() {
      this.showConfigModal = false;
    },
    
    // 显示微信二维码弹窗
    showWechatQR() {
      this.showWechatModal = true;
    },
    
    // 关闭微信二维码弹窗
    closeWechatModal() {
      this.showWechatModal = false;
    },
    
    // 关闭支付二维码弹窗
    closePaymentModal() {
      this.showPaymentModal = false;
      this.paymentData = null;
    },
    
    // 支付完成后刷新用户信息
    async refreshAfterPayment() {
      this.closePaymentModal();
      await this.fetchUserInfo();
      alert('支付状态已更新，请查看您的API次数');
    },

    // 复制配置到剪贴板
    copyConfig() {
      navigator.clipboard.writeText(this.tikuConfig).then(() => {
        alert('配置已复制到剪贴板');
      }).catch(err => {
        console.error('复制失败:', err);
        alert('复制失败，请手动复制');
      });
    },

    // 获取商品列表
    async fetchProducts() {
      this.isLoading = true;
      this.error = null;
      try {
        const token = localStorage.getItem('token');
        if (!token) {
          this.$router.push('/login');
          return;
        }

        const response = await fetch(`${API_BASE_URL}${API_ENDPOINTS.USER.PRODUCTS}`, {
          headers: {
            'Authorization': `Bearer ${token}`
          }
        });

        if (response.status === 401) {
          localStorage.removeItem('user');
          localStorage.removeItem('token');
          this.$router.push('/login');
          return;
        }

        if (!response.ok) {
          throw new Error('获取商品列表失败');
        }

        const data = await response.json();
        if (data.code === 1) {
          this.products = data.data;
        } else {
          throw new Error(data.message || '获取商品列表失败');
        }
      } catch (error) {
        console.error('获取商品列表失败:', error);
        this.error = error.message || '获取商品列表失败，请稍后再试';
      } finally {
        this.isLoading = false;
      }
    },

    // 选择商品
    selectProduct(productId) {
      this.selectedProduct = productId;
    },

    // 购买商品
    async purchaseProduct() {
      if (!this.selectedProduct) return;
      
      this.isProcessing = true;
      try {
        const token = localStorage.getItem('token');
        if (!token) {
          this.$router.push('/login');
          return;
        }

        // 调用创建支付订单API
        await this.createPayment(this.selectedProduct, 'alipay'); // 默认使用支付宝支付
        this.closeModal();
      } catch (error) {
        console.error('购买失败:', error);
        alert('购买失败: ' + (error.message || '未知错误'));
      } finally {
        this.isProcessing = false;
      }
    },
    
    // 创建支付订单 
    async createPayment(productId, payType) { 
      const response = await fetch(`${API_BASE_URL}${API_ENDPOINTS.USER.CREATE_PAYMENT}`, { 
        method: 'POST', 
        headers: { 
          'Content-Type': 'application/json', 
          'Authorization': 'Bearer ' + localStorage.getItem('token') 
        }, 
        body: JSON.stringify({ 
          product_id: productId, 
          pay_type: payType 
        }) 
      }); 
      
      if (response.status === 401) {
        localStorage.removeItem('user');
        localStorage.removeItem('token');
        this.$router.push('/login');
        return;
      }
      
      const result = await response.json(); 
      if (result.code === 1) { 
        // 保存支付订单数据并显示支付二维码弹窗
        this.paymentData = result.data;
        this.showPaymentModal = true;
        console.log('支付订单创建成功:', result.data);
      } else { 
        alert(result.message); 
      } 
    },

    // 使用密钥兑换
    async useKey() {
      if (!this.keyCode.trim()) {
        alert('请输入密钥代码');
        return;
      }

      try {
        this.isUsingKey = true;
        
        const token = localStorage.getItem('token');
        if (!token) {
          this.$router.push('/login');
          return;
        }

        const response = await fetch(`${API_BASE_URL}/user/use-key`, {
          method: 'POST',
          headers: {
            'Authorization': `Bearer ${token}`,
            'Content-Type': 'application/json'
          },
          body: JSON.stringify({
            key_code: this.keyCode.trim()
          })
        });

        if (response.status === 401) {
          localStorage.removeItem('user');
          localStorage.removeItem('token');
          this.$router.push('/login');
          return;
        }

        if (!response.ok) {
          const errorData = await response.json();
          throw new Error(errorData.error || '使用密钥失败');
        }

        const data = await response.json();
        alert(`密钥使用成功！增加了 ${data.added_count} 次查询次数`);
        
        // 刷新用户信息
        await this.fetchUserInfo();
        this.closeKeyModal();
      } catch (error) {
        console.error('使用密钥失败:', error);
        alert('使用密钥失败: ' + error.message);
      } finally {
        this.isUsingKey = false;
      }
    }
  }
}
</script>

<style scoped>
.profile {
  padding: 20px;
}

.profile-card {
  background: white;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.profile-info {
  margin-bottom: 30px;
}

.info-item {
  display: flex;
  margin: 15px 0;
}

.info-item label {
  width: 100px;
  color: #666;
}

.api-container {
  display: flex;
  align-items: center;
  gap: 10px;
}

.buy-btn {
  padding: 6px 12px;
  background-color: #4CAF50;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  display: flex;
  align-items: center;
  gap: 5px;
  transition: background-color 0.3s;
}

.buy-btn:hover {
  background-color: #388E3C;
}

.key-btn {
  padding: 6px 12px;
  background-color: #FF9800;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  display: flex;
  align-items: center;
  gap: 5px;
  transition: background-color 0.3s;
}

.key-btn:hover {
  background-color: #F57C00;
}

.config-container {
  display: flex;
  align-items: center;
  gap: 10px;
}

.config-btn {
  padding: 6px 12px;
  background-color: #9C27B0;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  display: flex;
  align-items: center;
  gap: 5px;
  transition: background-color 0.3s;
}

.config-btn:hover {
  background-color: #7B1FA2;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 20px;
  margin-top: 15px;
}

.stat-item {
  text-align: center;
  padding: 15px;
  background: #f5f6fa;
  border-radius: 4px;
}

.stat-label {
  color: #666;
  margin-bottom: 5px;
}

.stat-value {
  font-size: 24px;
  font-weight: bold;
  color: #2196F3;
}

.tktoken-container {
  display: flex;
  align-items: center;
  gap: 10px;
  flex: 1;
}

.tktoken-value {
  flex: 1;
  word-break: break-all;
}

.refresh-btn {
  padding: 6px 12px;
  background-color: #2196F3;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  min-width: 80px;
}

.refresh-btn:hover {
  background-color: #1976D2;
}

.refresh-btn:disabled {
  background-color: #BDBDBD;
  cursor: not-allowed;
}

/* 弹窗样式 */
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.modal-content {
  background-color: white;
  border-radius: 8px;
  width: 90%;
  max-width: 500px;
  box-shadow: 0 5px 15px rgba(0, 0, 0, 0.3);
  overflow: hidden;
  animation: modal-appear 0.3s ease-out;
}

@keyframes modal-appear {
  from { opacity: 0; transform: translateY(-20px); }
  to { opacity: 1; transform: translateY(0); }
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 15px 20px;
  border-bottom: 1px solid #eee;
}

.modal-header h3 {
  margin: 0;
  color: #333;
}

.close-btn {
  background: none;
  border: none;
  font-size: 24px;
  cursor: pointer;
  color: #666;
}

.modal-body {
  padding: 20px;
  max-height: 400px;
  overflow-y: auto;
}

.modal-footer {
  padding: 15px 20px;
  border-top: 1px solid #eee;
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

.cancel-btn, .confirm-btn, .retry-btn {
  padding: 8px 16px;
  border-radius: 4px;
  font-size: 14px;
  cursor: pointer;
  border: none;
}

.cancel-btn {
  background-color: #f1f1f1;
  color: #333;
}

.confirm-btn {
  background-color: #2196F3;
  color: white;
}

.confirm-btn:disabled {
  background-color: #BDBDBD;
  cursor: not-allowed;
}

.unable-buy-btn {
  background-color: transparent;
  color: #FF5722;
  border: 1px solid #FF5722;
  padding: 8px 16px;
  border-radius: 4px;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.unable-buy-btn:hover {
  background-color: rgba(255, 87, 34, 0.1);
}

.retry-btn {
  background-color: #2196F3;
  color: white;
  margin-top: 10px;
}

/* 商品列表样式 */
.product-list {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.product-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 15px;
  border: 2px solid #eee;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.product-item:hover {
  border-color: #2196F3;
  background-color: #f9f9f9;
}

.product-item.selected {
  border-color: #2196F3;
  background-color: #E3F2FD;
}

.product-info {
  flex: 1;
}

.product-info h4 {
  margin: 0 0 10px 0;
  color: #333;
}

.product-details {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.product-count {
  color: #666;
  font-size: 14px;
}

.product-price {
  color: #E91E63;
  font-weight: bold;
  font-size: 18px;
}

.product-check {
  color: #2196F3;
  font-size: 20px;
}

/* 加载状态 */
.loading {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 30px 0;
}

.spinner {
  width: 40px;
  height: 40px;
  border: 4px solid rgba(0, 0, 0, 0.1);
  border-radius: 50%;
  border-top-color: #2196F3;
  animation: spin 1s linear infinite;
  margin-bottom: 15px;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.error-message {
  color: #D32F2F;
  text-align: center;
  padding: 20px 0;
}

/* 支付二维码弹窗样式 */
.payment-modal {
  max-width: 500px;
}

.payment-content {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.payment-info {
  text-align: center;
  padding: 15px;
  background-color: #f8f9fa;
  border-radius: 8px;
}

.payment-info h4 {
  margin: 0 0 10px 0;
  color: #333;
  font-size: 18px;
}

.payment-details {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin: 10px 0;
}

.api-count {
  color: #666;
  font-size: 14px;
}

.payment-amount {
  color: #E91E63;
  font-weight: bold;
  font-size: 20px;
}

.order-no {
  color: #888;
  font-size: 12px;
  margin: 5px 0 0 0;
}

.qr-payment-container {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.payment-tip {
  text-align: center;
  margin-bottom: 15px;
  color: #555;
  font-weight: 500;
}

.payment-qr-container {
  display: flex;
  justify-content: center;
  width: 100%;
  margin-bottom: 15px;
}

.payment-qr {
  width: 200px;
  height: 200px;
  object-fit: contain;
  border: 2px solid #eee;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.payment-note {
  text-align: center;
  color: #888;
  font-size: 12px;
  margin: 0;
}

/* 微信二维码弹窗样式 */
.wechat-modal {
  max-width: 400px;
}

.wechat-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 10px 0;
}

.wechat-tip {
  text-align: center;
  margin-bottom: 20px;
  color: #555;
}

.qr-container {
  display: flex;
  justify-content: center;
  width: 100%;
}

.wechat-qr {
  width: 200px;
  height: 200px;
  object-fit: contain;
  border: 1px solid #eee;
  border-radius: 4px;
}

/* 密钥兑换表单样式 */
.key-exchange-form {
  padding: 10px 0;
}

.form-group {
  margin-bottom: 20px;
}

.form-group label {
  display: block;
  margin-bottom: 8px;
  font-weight: 500;
  color: #333;
}

.key-input {
  width: 100%;
  padding: 12px 16px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 14px;
  transition: border-color 0.3s;
  box-sizing: border-box;
}

.key-input:focus {
  outline: none;
  border-color: #2196F3;
  box-shadow: 0 0 0 2px rgba(33, 150, 243, 0.2);
}

.key-tip {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #666;
  font-size: 14px;
  margin: 15px 0 0 0;
  padding: 12px;
  background-color: #f8f9fa;
  border-radius: 4px;
  border-left: 4px solid #2196F3;
}

.key-tip i {
  color: #2196F3;
}

/* 题库配置弹窗样式 */
.config-modal {
  max-width: 800px;
  width: 95%;
}

.config-content {
  padding: 0;
}

.config-actions {
  display: flex;
  justify-content: flex-end;
  margin-bottom: 15px;
}

.copy-btn {
  padding: 8px 16px;
  background-color: #4CAF50;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  display: flex;
  align-items: center;
  gap: 5px;
  transition: background-color 0.3s;
}

.copy-btn:hover {
  background-color: #388E3C;
}

.config-code {
  background-color: #f8f9fa;
  border: 1px solid #e9ecef;
  border-radius: 6px;
  overflow: hidden;
}

.config-code pre {
  margin: 0;
  padding: 20px;
  overflow-x: auto;
  background-color: #2d3748;
  color: #e2e8f0;
  font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
  font-size: 14px;
  line-height: 1.5;
}

.config-code code {
  background: none;
  padding: 0;
  border-radius: 0;
  font-family: inherit;
}

/* JSON语法高亮 */
.language-json {
  color: #e2e8f0;
}

/* 简单的JSON语法高亮样式 */
.config-code pre {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

/* 滚动条样式 */
.config-code pre::-webkit-scrollbar {
  height: 8px;
}

.config-code pre::-webkit-scrollbar-track {
  background: rgba(255, 255, 255, 0.1);
  border-radius: 4px;
}

.config-code pre::-webkit-scrollbar-thumb {
  background: rgba(255, 255, 255, 0.3);
  border-radius: 4px;
}

.config-code pre::-webkit-scrollbar-thumb:hover {
  background: rgba(255, 255, 255, 0.5);
}

/* 移动端适配 */
@media (max-width: 768px) {
  .profile {
    padding: 10px;
  }
  
  .profile-card {
    padding: 15px;
    border-radius: 12px;
  }
  
  .info-item {
    flex-direction: column;
    margin: 20px 0;
    gap: 8px;
  }
  
  .info-item label {
    width: auto;
    font-weight: 600;
    color: #333;
  }
  
  .api-container, .config-container {
    flex-wrap: wrap;
    gap: 8px;
  }
  
  .buy-btn, .key-btn, .config-btn {
    padding: 10px 16px;
    font-size: 14px;
    min-width: 120px;
    justify-content: center;
  }
  
  .refresh-btn {
    padding: 10px 16px;
    font-size: 14px;
    width: 100%;
    margin-top: 10px;
  }
  
  /* 弹窗适配 */
  .modal {
    padding: 10px;
  }
  
  .modal-content {
    width: 95%;
    max-width: none;
    margin: 20px auto;
    max-height: 90vh;
    overflow-y: auto;
  }
  
  .config-modal {
    width: 98%;
  }
  
  .config-code pre {
    padding: 15px;
    font-size: 12px;
    overflow-x: auto;
  }
  
  .product-grid {
    grid-template-columns: 1fr;
    gap: 15px;
  }
  
  .product-card {
    padding: 15px;
  }
  
  .key-input {
    padding: 14px 16px;
    font-size: 16px; /* 防止iOS缩放 */
  }
}

@media (max-width: 480px) {
  .profile {
    padding: 5px;
  }
  
  .profile-card {
    padding: 12px;
  }
  
  .info-item {
    margin: 15px 0;
  }
  
  .buy-btn, .key-btn, .config-btn {
    padding: 8px 12px;
    font-size: 13px;
    min-width: 100px;
  }
  
  .modal-content {
    margin: 10px auto;
    padding: 15px;
  }
  
  .config-code pre {
    padding: 10px;
    font-size: 11px;
  }
  
  .product-card {
    padding: 12px;
  }
  
  .copy-btn {
    padding: 6px 12px;
    font-size: 13px;
  }
}

/* 触摸设备优化 */
@media (hover: none) and (pointer: coarse) {
  .buy-btn:hover, .key-btn:hover, .config-btn:hover {
    transform: none;
  }
  
  .buy-btn:active {
    background-color: #2E7D32;
    transform: scale(0.98);
  }
  
  .key-btn:active {
    background-color: #E65100;
    transform: scale(0.98);
  }
  
  .config-btn:active {
    background-color: #7B1FA2;
    transform: scale(0.98);
  }
  
  .key-input {
    -webkit-appearance: none;
    border-radius: 8px;
  }

  .tktoken-container{
    flex-direction: column;

  }
}
</style>