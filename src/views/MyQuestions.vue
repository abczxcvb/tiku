<template>
  <div class="my-questions">
    <div class="header">
      <h1>我的私人题库</h1>
      <button @click="showCreateModal" class="create-btn">
        <i class="fas fa-plus"></i> 创建题目
      </button>
    </div>

    <!-- 搜索栏 -->
    <div class="search-section">
      <div class="search-box">
        <input 
          v-model="searchKeyword" 
          @keyup.enter="searchQuestions"
          type="text" 
          placeholder="搜索题目标题或答案..."
          class="search-input"
        >
        <button @click="searchQuestions" class="search-btn">
          <i class="fas fa-search"></i>
        </button>
        <button @click="clearSearch" class="clear-btn" v-if="isSearching">
          <i class="fas fa-times"></i> 清除
        </button>
      </div>
    </div>

    <!-- 题目列表 -->
    <div class="question-list">
      <div v-if="isLoading" class="loading">
        <div class="spinner"></div>
        <p>加载中...</p>
      </div>
      
      <div v-else-if="error" class="error-message">
        {{ error }}
        <button @click="fetchQuestions" class="retry-btn">重试</button>
      </div>
      
      <div v-else-if="questions.length === 0" class="empty-state">
        <i class="fas fa-question-circle"></i>
        <p>{{ isSearching ? '未找到相关题目' : '暂无题目，点击上方按钮创建第一个题目' }}</p>
      </div>
      
      <div v-else class="table-container">
        <table class="questions-table">
          <thead>
            <tr>
              <th class="col-index">#</th>
              <th class="col-title">题目标题</th>
              <th class="col-type">类型</th>
              <th class="col-options">选项</th>
              <th class="col-answer">答案</th>
              <th class="col-time">创建时间</th>
              <th class="col-actions">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(question, index) in questions" :key="question.id" class="question-row">
              <td class="col-index">{{ (currentPage - 1) * pageSize + index + 1 }}</td>
              <td class="col-title">
                <div class="title-text">{{ question.title }}</div>
              </td>
              <td class="col-type">
                <span class="type-tag">{{ question.quetype || '未分类' }}</span>
              </td>
              <td class="col-options">
                <div v-if="question.options" class="options-text">{{ question.options }}</div>
                <span v-else class="no-options">-</span>
              </td>
              <td class="col-answer">
                <div class="answer-text">{{ question.ans }}</div>
              </td>
              <td class="col-time">
                <span class="time-text">
                  <i class="fas fa-clock"></i>
                  {{ formatDate(question.created_at) }}
                </span>
              </td>
              <td class="col-actions">
                <button @click="editQuestion(question)" class="edit-btn">
                  <i class="fas fa-edit"></i>
                </button>
                <button @click="deleteQuestion(question.id)" class="delete-btn">
                  <i class="fas fa-trash"></i>
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- 分页 -->
      <div v-if="totalPages > 1 && !isSearching" class="pagination">
        <button @click="changePage(currentPage - 1)" :disabled="currentPage === 1" class="page-btn">
          上一页
        </button>
        <span class="page-info">{{ currentPage }} / {{ totalPages }}</span>
        <button @click="changePage(currentPage + 1)" :disabled="currentPage === totalPages" class="page-btn">
          下一页
        </button>
      </div>
    </div>

    <!-- 创建/编辑题目弹窗 -->
    <div v-if="showModal" class="modal-overlay" @click="closeModal">
      <div class="modal-content" @click.stop>
        <div class="modal-header">
          <h3>{{ isEditing ? '编辑题目' : '创建题目' }}</h3>
          <button class="close-btn" @click="closeModal">&times;</button>
        </div>
        <div class="modal-body">
          <form @submit.prevent="saveQuestion">
            <div class="form-group">
              <label for="title">题目标题 *</label>
              <input 
                id="title"
                v-model="formData.title" 
                type="text" 
                placeholder="请输入题目标题"
                required
                maxlength="255"
              >
            </div>
            <div class="form-group">
              <label for="quetype">题目类型</label>
              <input 
                id="quetype"
                v-model="formData.quetype" 
                type="text" 
                placeholder="如：单选题、多选题、简答题等"
              >
            </div>
            <div class="form-group">
              <label for="options">选项内容</label>
              <textarea 
                id="options"
                v-model="formData.options" 
                placeholder="请输入选项内容（可选）\n例如：\nA. 选项1\nB. 选项2\nC. 选项3\nD. 选项4"
                rows="6"
              ></textarea>
            </div>
            <div class="form-group">
              <label for="ans">答案内容 *</label>
              <textarea 
                id="ans"
                v-model="formData.ans" 
                placeholder="请输入答案内容"
                required
                rows="4"
              ></textarea>
            </div>
          </form>
        </div>
        <div class="modal-footer">
          <button class="cancel-btn" @click="closeModal">取消</button>
          <button 
            class="confirm-btn" 
            :disabled="isProcessing" 
            @click="saveQuestion"
          >
            {{ isProcessing ? (isEditing ? '更新中...' : '创建中...') : (isEditing ? '更新题目' : '创建题目') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { API_BASE_URL } from '../config/api';

export default {
  name: 'MyQuestionsPage',
  data() {
    return {
      questions: [],
      isLoading: false,
      error: null,
      currentPage: 1,
      totalPages: 1,
      pageSize: 20,
      
      // 搜索相关
      searchKeyword: '',
      isSearching: false,
      
      // 弹窗相关
      showModal: false,
      isEditing: false,
      isProcessing: false,
      editingQuestionId: null,
      formData: {
        title: '',
        quetype: '',
        options: '',
        ans: ''
      }
    }
  },
  created() {
    this.fetchQuestions();
  },
  methods: {
    async fetchQuestions() {
      try {
        this.isLoading = true;
        this.error = null;
        
        const token = localStorage.getItem('token');
        if (!token) {
          this.$router.push('/login');
          return;
        }

        const response = await fetch(`${API_BASE_URL}/user/private-questions/?page=${this.currentPage}&page_size=${this.pageSize}`, {
          headers: {
            'Authorization': `Bearer ${token}`
          }
        });

        const data = await response.json();
        
        if (data.code === 1) {
          this.questions = data.data.questions || [];
          this.totalPages = data.data.total_pages || 1;
        } else {
          throw new Error(data.message || '获取题目列表失败');
        }
      } catch (error) {
        console.error('获取题目列表失败:', error);
        this.error = error.message;
      } finally {
        this.isLoading = false;
      }
    },

    async searchQuestions() {
      if (!this.searchKeyword.trim()) {
        this.clearSearch();
        return;
      }

      try {
        this.isLoading = true;
        this.error = null;
        this.isSearching = true;
        
        const token = localStorage.getItem('token');
        if (!token) {
          this.$router.push('/login');
          return;
        }

        // 从localStorage获取用户信息以获取tktoken
        const userStr = localStorage.getItem('user');
        if (!userStr) {
          this.error = '请先获取TK Token';
          return;
        }

        const user = JSON.parse(userStr);
        if (!user.tktoken) {
          this.error = '请先在个人中心获取TK Token';
          return;
        }

        const response = await fetch(`${API_BASE_URL}/private-question-search?q=${encodeURIComponent(this.searchKeyword.trim())}&tktoken=${user.tktoken}`);
        

        const data = await response.json();
        
        if (data.code === 1) {
          this.questions = data.data || [];
        } else {
          throw new Error(data.message || '搜索失败');
        }
      } catch (error) {
        console.error('搜索失败:', error);
        this.error = error.message;
      } finally {
        this.isLoading = false;
      }
    },

    clearSearch() {
      this.searchKeyword = '';
      this.isSearching = false;
      this.currentPage = 1;
      this.fetchQuestions();
    },

    changePage(page) {
      if (page >= 1 && page <= this.totalPages) {
        this.currentPage = page;
        this.fetchQuestions();
      }
    },

    showCreateModal() {
      this.isEditing = false;
      this.editingQuestionId = null;
      this.formData = {
        title: '',
        quetype: '',
        options: '',
        ans: ''
      };
      this.showModal = true;
    },

    editQuestion(question) {
      this.isEditing = true;
      this.editingQuestionId = question.id;
      this.formData = {
        title: question.title,
        quetype: question.quetype || '',
        options: question.options || '',
        ans: question.ans
      };
      this.showModal = true;
    },

    closeModal() {
      this.showModal = false;
      this.isEditing = false;
      this.editingQuestionId = null;
      this.formData = {
        title: '',
        quetype: '',
        options: '',
        ans: ''
      };
    },

    async saveQuestion() {
      if (!this.formData.title.trim() || !this.formData.ans.trim()) {
        this.error = '题目标题和答案为必填项';
        return;
      }

      try {
        this.isProcessing = true;
        this.error = null;
        
        const token = localStorage.getItem('token');
        if (!token) {
          this.$router.push('/login');
          return;
        }

        const url = this.isEditing 
          ? `${API_BASE_URL}/user/private-questions/${this.editingQuestionId}`
          : `${API_BASE_URL}/user/private-questions/`;
        
        const method = this.isEditing ? 'PUT' : 'POST';

        const response = await fetch(url, {
          method: method,
          headers: {
            'Authorization': `Bearer ${token}`,
            'Content-Type': 'application/json'
          },
          body: JSON.stringify({
            title: this.formData.title.trim(),
            quetype: this.formData.quetype.trim() || null,
            options: this.formData.options.trim() || null,
            ans: this.formData.ans.trim()
          })
        });

        const data = await response.json();
        
        if (data.code === 1) {
          this.closeModal();
          this.showSuccessMessage(this.isEditing ? '题目更新成功' : '题目创建成功');
          
          // 刷新列表
          if (this.isSearching) {
            this.searchQuestions();
          } else {
            this.fetchQuestions();
          }
        } else {
          throw new Error(data.message || (this.isEditing ? '更新失败' : '创建失败'));
        }
      } catch (error) {
        console.error('保存题目失败:', error);
        this.error = error.message;
      } finally {
        this.isProcessing = false;
      }
    },

    async deleteQuestion(questionId) {
      if (!confirm('确定要删除这个题目吗？')) {
        return;
      }

      try {
        const token = localStorage.getItem('token');
        if (!token) {
          this.$router.push('/login');
          return;
        }

        const response = await fetch(`${API_BASE_URL}/user/private-questions/${questionId}`, {
          method: 'DELETE',
          headers: {
            'Authorization': `Bearer ${token}`
          }
        });

        const data = await response.json();
        
        if (data.code === 1) {
          this.showSuccessMessage('题目删除成功');
          
          // 刷新列表
          if (this.isSearching) {
            this.searchQuestions();
          } else {
            this.fetchQuestions();
          }
        } else {
          throw new Error(data.message || '删除失败');
        }
      } catch (error) {
        console.error('删除题目失败:', error);
        this.error = error.message;
      }
    },

    formatDate(dateString) {
      if (!dateString) return '-';
      return new Date(dateString).toLocaleString('zh-CN');
    },

    showSuccessMessage(message) {
      alert(message);
    }
  }
}
</script>

<style scoped>
.my-questions {
  padding: 20px;
  max-width: 1200px;
  margin: 0 auto;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 30px;
}

h1 {
  color: #2c3e50;
  margin: 0;
  font-size: 28px;
}

.create-btn {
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

.create-btn:hover {
  background: #0056b3;
}

.search-section {
  margin-bottom: 20px;
}

.search-box {
  display: flex;
  gap: 12px;
  align-items: center;
}

.search-input {
  flex: 1;
  padding: 12px;
  border: 1px solid #ddd;
  border-radius: 6px;
  font-size: 14px;
}

.search-btn, .clear-btn {
  background: #007bff;
  color: white;
  border: none;
  padding: 10px 16px;
  border-radius: 4px;
  cursor: pointer;
}

.search-btn:hover, .clear-btn:hover {
  background: #0056b3;
}

.clear-btn {
  background: #6c757d;
}

.clear-btn:hover {
  background: #5a6268;
}

.loading {
  text-align: center;
  padding: 40px;
}

.spinner {
  border: 4px solid #f3f3f3;
  border-top: 4px solid #007bff;
  border-radius: 50%;
  width: 40px;
  height: 40px;
  animation: spin 1s linear infinite;
  margin: 0 auto 20px;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

.error-message {
  background-color: #fee;
  color: #c33;
  padding: 20px;
  border-radius: 8px;
  text-align: center;
  margin-bottom: 20px;
}

.retry-btn {
  background-color: #dc3545;
  color: white;
  border: none;
  padding: 8px 16px;
  border-radius: 4px;
  cursor: pointer;
  margin-left: 10px;
}

.empty-state {
  text-align: center;
  padding: 60px 20px;
  color: #6c757d;
}

.empty-state i {
  font-size: 48px;
  margin-bottom: 16px;
  opacity: 0.5;
}

.table-container {
  overflow-x: auto;
  border: 1px solid #dee2e6;
  border-radius: 4px;
}

.questions-table {
  width: 100%;
  border-collapse: collapse;
  background: white;
}

.questions-table thead {
  background: #f8f9fa;
  border-bottom: 2px solid #dee2e6;
}

.questions-table th {
  padding: 12px 16px;
  text-align: left;
  font-weight: 600;
  font-size: 14px;
  color: #495057;
}

.questions-table tbody tr {
  border-bottom: 1px solid #dee2e6;
}

.questions-table tbody tr:hover {
  background: #f8f9fa;
}

.questions-table tbody tr:last-child {
  border-bottom: none;
}

.questions-table td {
  padding: 12px 16px;
  vertical-align: top;
}

.col-index {
  width: 60px;
  text-align: center;
  font-weight: 500;
  color: #6c757d;
}

.col-title {
  width: 25%;
  min-width: 200px;
}

.col-type {
  width: 10%;
  min-width: 100px;
}

.col-options {
  width: 20%;
  min-width: 150px;
}

.col-answer {
  width: 25%;
  min-width: 200px;
}

.col-time {
  width: 15%;
  min-width: 150px;
}

.col-actions {
  width: 120px;
  text-align: center;
  white-space: nowrap;
}

.col-actions .edit-btn,
.col-actions .delete-btn {
  display: inline-block;
  vertical-align: middle;
}

.title-text {
  font-weight: 500;
  color: #2c3e50;
  line-height: 1.5;
  word-break: break-word;
}

.type-tag {
  display: inline-flex;
  align-items: center;
  background: #6c757d;
  color: white;
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
}

.options-text {
  line-height: 1.5;
  word-break: break-word;
  white-space: pre-wrap;
  max-height: 100px;
  overflow-y: auto;
  font-size: 13px;
}

.no-options {
  color: #6c757d;
  font-style: italic;
}

.answer-text {
  line-height: 1.5;
  word-break: break-word;
  white-space: pre-wrap;
  max-height: 100px;
  overflow-y: auto;
  font-size: 13px;
}

.time-text {
  display: flex;
  align-items: center;
  gap: 6px;
  color: #6c757d;
  font-size: 13px;
}

.edit-btn, .delete-btn {
  background: none;
  border: none;
  padding: 6px;
  border-radius: 4px;
  cursor: pointer;
  margin: 0 2px;
}

.edit-btn {
  color: #007bff;
}

.edit-btn:hover {
  background-color: #e3f2fd;
}

.delete-btn {
  color: #dc3545;
}

.delete-btn:hover {
  background-color: #ffebee;
}

.pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 16px;
  margin-top: 30px;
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
  background: white;
  border-radius: 12px;
  width: 90%;
  max-width: 600px;
  max-height: 90vh;
  overflow-y: auto;
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px 24px;
  border-bottom: 1px solid #e9ecef;
}

.modal-header h3 {
  margin: 0;
  color: #2c3e50;
}

.close-btn {
  background: none;
  border: none;
  font-size: 24px;
  cursor: pointer;
  color: #6c757d;
  padding: 0;
  width: 30px;
  height: 30px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.modal-body {
  padding: 24px;
}

.form-group {
  margin-bottom: 20px;
}

.form-group label {
  display: block;
  margin-bottom: 8px;
  font-weight: 500;
  color: #2c3e50;
}

.form-group input,
.form-group textarea {
  width: 100%;
  padding: 12px;
  border: 1px solid #ddd;
  border-radius: 6px;
  font-size: 14px;
  transition: border-color 0.3s ease;
  box-sizing: border-box;
}

.form-group input:focus,
.form-group textarea:focus {
  outline: none;
  border-color: #4facfe;
  box-shadow: 0 0 0 3px rgba(79, 172, 254, 0.1);
}

.form-group textarea {
  resize: vertical;
  min-height: 80px;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  padding: 20px 24px;
  border-top: 1px solid #e9ecef;
}

.cancel-btn {
  background: #6c757d;
  color: white;
  border: none;
  padding: 10px 20px;
  border-radius: 6px;
  cursor: pointer;
  transition: background-color 0.3s ease;
}

.cancel-btn:hover {
  background: #5a6268;
}

.confirm-btn {
  background: #007bff;
  color: white;
  border: none;
  padding: 10px 20px;
  border-radius: 4px;
  cursor: pointer;
}

.confirm-btn:hover:not(:disabled) {
  background: #0056b3;
}

.confirm-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .my-questions {
    padding: 15px;
  }
  
  .header {
    flex-direction: column;
    gap: 20px;
    align-items: flex-start;
  }
  
  .search-box {
    flex-direction: column;
    gap: 10px;
  }
  
  .search-input {
    width: 100%;
  }
  
  .table-container {
    border-radius: 8px;
  }
  
  .questions-table th,
  .questions-table td {
    padding: 8px;
    font-size: 12px;
  }
  
  .col-title,
  .col-options,
  .col-answer {
    min-width: 120px;
  }
  
  .options-text,
  .answer-text {
    max-height: 60px;
    font-size: 12px;
  }
  
  .pagination {
    flex-direction: column;
    gap: 15px;
  }
  
  .modal-content {
    width: 95%;
    margin: 20px;
  }
}
</style>