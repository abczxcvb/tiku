<template>
  <div class="task-manager">
    <!-- 提交任务表单 -->
    <div class="submit-section">
      <h2>批量提交采集任务</h2>
      <div class="task-form">
        <div class="form-group">
          <label>批量账号（每行一个账号，账号与密码用空格分隔）</label>
          <textarea 
            v-model="batchAccounts" 
            placeholder="示例格式：
账号1 密码1
账号2 密码2"
            class="batch-input"
            rows="10"
          ></textarea>
        </div>
        <button @click="submitTasks" :disabled="isSubmitting" class="submit-btn">
          {{ isSubmitting ? '提交中...' : '批量提交任务' }}
        </button>
      </div>
    </div>

    <!-- 任务列表 -->
    <div class="task-list-section">
      <h2>任务列表</h2>
      <div class="filter-section">
        <div class="filter-group">
          <label>状态筛选：</label>
          <select v-model="filter.status">
            <option value="">全部</option>
            <option value="pending">待处理</option>
            <option value="processing">处理中</option>
            <option value="completed">已完成</option>
            <option value="failed">失败</option>
          </select>
        </div>
        <div class="pagination">
          <button @click="changePage(-1)" :disabled="currentPage === 1">上一页</button>
          <span>第 {{ currentPage }} 页</span>
          <button @click="changePage(1)" :disabled="!hasMorePages">下一页</button>
        </div>
      </div>

      <div class="task-table" v-if="tasks.length > 0">
        <table>
          <thead>
            <tr>
              <th>创建时间</th>
              <th>手机号</th>
              <th>状态</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(task, index) in tasks" :key="index">
              <td>{{ task.create_time }}</td>
              <td>{{ task.mobile }}</td>
              <td>
                <span :class="'status-' + task.status">{{ getStatusText(task.status) }}</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-else class="no-data">
        暂无任务数据
      </div>
    </div>
  </div>
</template>

<script>
export default {
  name: 'TaskManagerPage',
  data() {
    return {
      batchAccounts: '',
      isSubmitting: false,
      tasks: [],
      currentPage: 1,
      pageSize: 10,
      totalPages: 1,
      filter: {
        status: ''
      },
      isLoading: false
    }
  },
  computed: {
    hasMorePages() {
      return this.currentPage < this.totalPages
    }
  },
  created() {
    this.fetchTasks()
  },
  methods: {
    async submitTasks() {
      if (!this.batchAccounts.trim()) {
        alert('请输入账号信息')
        return
      }

      // 解析批量账号信息
      const accounts = this.batchAccounts.trim().split('\n')
      const tasks = accounts.map(line => {
        const [mobile, password] = line.trim().split(/\s+/)
        return { mobile, password }
      }).filter(task => task.mobile && task.password)

      if (tasks.length === 0) {
        alert('没有有效的账号信息')
        return
      }

      this.isSubmitting = true
      try {
        const token = localStorage.getItem('token')
        const response = await fetch('https://api.acxl.cc/api/question/batch_collect', {
          method: 'POST',
          headers: {
            'Authorization': `Bearer ${token}`,
            'Content-Type': 'application/json'
          },
          body: JSON.stringify({ tasks })
        })

        const data = await response.json()
        if (data.code === 0) {
          alert('任务提交成功')
          this.batchAccounts = ''
          this.fetchTasks()
        } else {
          throw new Error(data.msg || '提交失败')
        }
      } catch (error) {
        alert(error.message)
      } finally {
        this.isSubmitting = false
      }
    },

    async fetchTasks() {
      this.isLoading = true
      try {
        const token = localStorage.getItem('token')
        let url = `https://api.acxl.cc/api/question/tasks?page=${this.currentPage}&page_size=${this.pageSize}`
        if (this.filter.status) {
          url += `&status=${this.filter.status}`
        }

        const response = await fetch(url, {
          headers: {
            'Authorization': `Bearer ${token}`
          }
        })

        const data = await response.json()
        if (data.code === 1) {
          this.tasks = data.data.list || []
          const pagination = data.data.pagination
          this.totalPages = pagination.total_pages
          this.currentPage = pagination.page
          this.pageSize = pagination.page_size
        }
      } catch (error) {
        console.error('获取任务列表失败:', error)
      } finally {
        this.isLoading = false
      }
    },

    // 移除不需要的 formatDate 方法，因为后端已经返回格式化的时间
    validateForm() {
      const required = ['mobile', 'password', 'logintype', 'type']
      for (const field of required) {
        if (!this.taskForm[field]) {
          alert(`请填写${field}`)
          return false
        }
      }
      return true
    },

    resetForm() {
      this.taskForm = {
        mobile: '',
        password: '',
        logintype: '',
        type: '',
        output_mode: '',
        get_separator: ''
      }
    },

    changePage(delta) {
      const newPage = this.currentPage + delta
      if (newPage >= 1 && newPage <= this.totalPages) {
        this.currentPage = newPage
        this.fetchTasks()
      }
    },

    getStatusText(status) {
      const statusMap = {
        pending: '待处理',
        processing: '处理中',
        completed: '已完成',
        failed: '失败'
      }
      return statusMap[status] || status
    },

    formatDate(dateString) {
      if (!dateString) return '暂无数据'
      const date = new Date(dateString)
      return date.toLocaleString('zh-CN', {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit'
      })
    }
  },
  watch: {
    'filter.status'() {
      this.currentPage = 1
      this.fetchTasks()
    }
  }
}
</script>

<style scoped>
.task-manager {
  padding: 20px;
}

.submit-section, .task-list-section {
  background: white;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  margin-bottom: 20px;
}

.task-form {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 20px;
}

.form-group {
  display: flex;
  flex-direction: column;
}

.form-group label {
  margin-bottom: 8px;
  color: #666;
}

.form-group input, .form-group select {
  padding: 8px;
  border: 1px solid #ddd;
  border-radius: 4px;
}

.submit-btn {
  grid-column: span 2;
  padding: 12px;
  background-color: #4CAF50;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}

.submit-btn:hover {
  background-color: #45a049;
}

.submit-btn:disabled {
  background-color: #cccccc;
  cursor: not-allowed;
}

.filter-section {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.filter-group select {
  padding: 8px;
  border: 1px solid #ddd;
  border-radius: 4px;
}

.pagination {
  display: flex;
  align-items: center;
  gap: 10px;
}

.pagination button {
  padding: 6px 12px;
  background-color: #2196F3;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}

.pagination button:disabled {
  background-color: #cccccc;
  cursor: not-allowed;
}

.task-table {
  width: 100%;
  overflow-x: auto;
}

table {
  width: 100%;
  border-collapse: collapse;
}

th, td {
  padding: 12px;
  text-align: left;
  border-bottom: 1px solid #ddd;
}

th {
  background-color: #f5f5f5;
  font-weight: bold;
}

.status-pending { color: #ff9800; }
.status-processing { color: #2196F3; }
.status-completed { color: #4CAF50; }
.status-failed { color: #f44336; }

.no-data {
  text-align: center;
  padding: 20px;
  color: #666;
}

.batch-input {
  width: 100%;
  padding: 10px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-family: monospace;
  resize: vertical;
}

.task-form {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.error-message {
  color: #f44336;
}
</style>