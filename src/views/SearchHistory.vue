<template>
  <div class="search-history">
    <div class="header">
      <h1><i class="fas fa-history"></i> 搜题历史</h1>
      <div class="header-actions">
        <button @click="refreshHistory" class="refresh-btn" :disabled="isLoadingHistory">
          <i class="fas fa-sync-alt"></i>
          {{ isLoadingHistory ? '刷新中...' : '刷新' }}
        </button>
      </div>
    </div>

    <div class="history-content">
      <div v-if="isLoadingHistory" class="loading">
        <div class="spinner"></div>
        <p>加载历史记录中...</p>
      </div>

      <div v-else-if="historyError" class="error-message">
        {{ historyError }}
        <button @click="fetchHistory" class="retry-btn">重试</button>
      </div>

      <div v-else-if="histories.length === 0" class="empty-history">
        <i class="fas fa-history"></i>
        <p>暂无搜题历史</p>
        <p class="empty-tip">在题库搜索中进行搜索后，历史记录将显示在这里</p>
      </div>

      <div v-else class="table-container">
        <table class="history-table">
          <thead>
            <tr>
              <th class="col-index">#</th>
              <th class="col-question">题目</th>
              <th class="col-answer">答案</th>
              <th class="col-source">来源</th>
              <th class="col-time">搜索时间</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(history, index) in histories" :key="history.id" class="history-row">
              <td class="col-index">{{ (currentHistoryPage - 1) * historyPageSize + index + 1 }}</td>
              <td class="col-question">
                <div class="question-text">{{ history.question }}</div>
              </td>
              <td class="col-answer">
                <div class="answer-text">{{ history.answer }}</div>
              </td>
              <td class="col-source">
                <span class="source-tag">
                  <i class="fas fa-tag"></i>
                  {{ history.source }}
                </span>
              </td>
              <td class="col-time">
                <span class="time-text">
                  <i class="fas fa-clock"></i>
                  {{ formatDate(history.created_at) }}
                </span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- 分页 -->
      <div v-if="totalHistoryPages > 1" class="pagination">
        <button @click="changeHistoryPage(currentHistoryPage - 1)" :disabled="currentHistoryPage === 1" class="page-btn">
          上一页
        </button>
        <span class="page-info">{{ currentHistoryPage }} / {{ totalHistoryPages }}</span>
        <button @click="changeHistoryPage(currentHistoryPage + 1)" :disabled="currentHistoryPage === totalHistoryPages" class="page-btn">
          下一页
        </button>
      </div>
    </div>
  </div>
</template>

<script>
import { API_BASE_URL } from '../config/api';

export default {
  name: 'SearchHistoryPage',
  data() {
    return {
      histories: [],
      isLoadingHistory: false,
      historyError: null,
      currentHistoryPage: 1,
      totalHistoryPages: 1,
      historyPageSize: 10
    }
  },
  created() {
    this.fetchHistory();
  },
  methods: {
    async fetchHistory() {
      try {
        this.isLoadingHistory = true;
        this.historyError = null;
        
        const token = localStorage.getItem('token');
        if (!token) {
          this.$router.push('/login');
          return;
        }

        const response = await fetch(`${API_BASE_URL}/user/search-history/?page=${this.currentHistoryPage}&page_size=${this.historyPageSize}`, {
          headers: {
            'Authorization': `Bearer ${token}`
          }
        });

        const data = await response.json();
        
        if (data.code === 1) {
          this.histories = data.data.histories || [];
          this.totalHistoryPages = data.data.total_pages || 1;
        } else {
          throw new Error(data.message || '获取搜题历史失败');
        }
      } catch (error) {
        console.error('获取搜题历史失败:', error);
        this.historyError = error.message;
      } finally {
        this.isLoadingHistory = false;
      }
    },

    refreshHistory() {
      this.currentHistoryPage = 1;
      this.fetchHistory();
    },

    changeHistoryPage(page) {
      if (page >= 1 && page <= this.totalHistoryPages) {
        this.currentHistoryPage = page;
        this.fetchHistory();
      }
    },



    formatDate(dateString) {
      if (!dateString) return '-';
      return new Date(dateString).toLocaleString('zh-CN');
    }
  }
}
</script>

<style scoped>
.search-history {
  padding: 20px;
  max-width: 1200px;
  margin: 0 auto;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 30px;
  padding: 24px;
  background: white;
  border-radius: 12px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
}

h1 {
  color: #2c3e50;
  margin: 0;
  font-size: 28px;
}

.header-actions {
  display: flex;
  gap: 12px;
}

.refresh-btn {
  background: #007bff;
  color: white;
  border: none;
  padding: 10px 20px;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  display: flex;
  align-items: center;
  gap: 6px;
}

.refresh-btn:hover:not(:disabled) {
  background: #0056b3;
}

.refresh-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.history-content {
  background: white;
  border-radius: 12px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
  padding: 24px;
}

.loading {
  text-align: center;
  padding: 60px 20px;
}

.spinner {
  border: 4px solid #f3f3f3;
  border-top: 4px solid #667eea;
  border-radius: 50%;
  width: 50px;
  height: 50px;
  animation: spin 1s linear infinite;
  margin: 0 auto 20px;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

.error-message {
  color: #f44336;
  padding: 20px;
  background-color: #ffebee;
  border-radius: 8px;
  border-left: 4px solid #f44336;
  text-align: center;
}

.retry-btn {
  background-color: #f44336;
  color: white;
  border: none;
  padding: 10px 20px;
  border-radius: 6px;
  cursor: pointer;
  margin-left: 15px;
  font-size: 14px;
  transition: all 0.3s ease;
}

.retry-btn:hover {
  background-color: #c82333;
}

.empty-history {
  text-align: center;
  padding: 80px 20px;
  color: #6c757d;
}

.empty-history i {
  font-size: 64px;
  margin-bottom: 20px;
  opacity: 0.5;
  color: #667eea;
}

.empty-tip {
  font-size: 14px;
  color: #9ca3af;
  margin-top: 10px;
}

.table-container {
  overflow-x: auto;
  border: 1px solid #dee2e6;
  border-radius: 4px;
}

.history-table {
  width: 100%;
  border-collapse: collapse;
  background: white;
}

.history-table thead {
  background: #f8f9fa;
  border-bottom: 2px solid #dee2e6;
}

.history-table th {
  padding: 12px 16px;
  text-align: left;
  font-weight: 600;
  font-size: 14px;
  color: #495057;
}

.history-table tbody tr {
  border-bottom: 1px solid #dee2e6;
}

.history-table tbody tr:hover {
  background: #f8f9fa;
}

.history-table tbody tr:last-child {
  border-bottom: none;
}

.history-table td {
  padding: 12px 16px;
  vertical-align: top;
}

.col-index {
  width: 60px;
  text-align: center;
  font-weight: 500;
  color: #6c757d;
}

.col-question {
  width: 30%;
  min-width: 200px;
}

.col-answer {
  width: 40%;
  min-width: 250px;
}

.col-source {
  width: 15%;
  min-width: 120px;
}

.col-time {
  width: 15%;
  min-width: 150px;
}

.question-text {
  font-weight: 500;
  color: #2c3e50;
  line-height: 1.5;
  word-break: break-word;
}

.answer-text {
  border-radius: 4px;
  line-height: 1.5;
  word-break: break-word;
  white-space: pre-wrap;
  max-height: 100px;
  overflow-y: auto;
  font-size: 13px;
}

.source-tag {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  background: #6c757d;
  color: white;
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
}

.time-text {
  display: flex;
  align-items: center;
  gap: 6px;
  color: #6c757d;
  font-size: 13px;
}

.pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 20px;
  margin-top: 40px;
  padding-top: 30px;
  border-top: 1px solid #dee2e6;
}

.page-btn {
  background: #007bff;
  color: white;
  border: none;
  padding: 8px 16px;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
}

.page-btn:hover:not(:disabled) {
  background: #0056b3;
}

.page-btn:disabled {
  background: #6c757d;
  cursor: not-allowed;
}

.page-info {
  font-weight: 500;
  color: #495057;
  font-size: 14px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .search-history {
    padding: 15px;
  }
  
  .header {
    flex-direction: column;
    gap: 20px;
    align-items: flex-start;
  }
  
  .header-actions {
    width: 100%;
    justify-content: center;
  }
  
  .table-container {
    border-radius: 8px;
  }
  
  .history-table th,
  .history-table td {
    padding: 12px 8px;
    font-size: 12px;
  }
  
  .col-question,
  .col-answer {
    min-width: 150px;
  }
  
  .answer-text {
    max-height: 80px;
    font-size: 12px;
  }
  
  .pagination {
    flex-direction: column;
    gap: 15px;
  }
}
</style>