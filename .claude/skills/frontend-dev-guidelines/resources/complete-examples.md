# Vue3 完整示例

## 核心原则

- **实用性**：示例可直接用于实际项目
- **完整性**：包含完整的功能实现
- **可扩展性**：易于扩展和定制
- **最佳实践**：展示各种最佳实践

## 1. 完整的用户管理页面

### UserManagement.vue
```vue
<template>
  <div class="user-management">
    <!-- 页面头部 -->
    <div class="page-header">
      <div class="header-left">
        <h1 class="page-title">用户管理</h1>
        <p class="page-description">管理系统中的所有用户账户</p>
      </div>
      <div class="header-right">
        <button class="btn btn-primary" @click="openCreateModal">
          <i class="i-plus mr-2" />
          新建用户
        </button>
      </div>
    </div>

    <!-- 搜索和筛选 -->
    <div class="search-section">
      <div class="search-form">
        <div class="form-item">
          <input
            v-model="searchParams.keyword"
            placeholder="搜索用户名或邮箱"
            class="input"
            @input="debouncedSearch"
          >
        </div>
        <div class="form-item">
          <select v-model="searchParams.status" class="select" @change="handleSearch">
            <option value="">全部状态</option>
            <option value="active">正常</option>
            <option value="inactive">未激活</option>
            <option value="disabled">禁用</option>
          </select>
        </div>
        <div class="form-item">
          <select v-model="searchParams.role" class="select" @change="handleSearch">
            <option value="">全部角色</option>
            <option value="admin">管理员</option>
            <option value="user">普通用户</option>
            <option value="guest">访客</option>
          </select>
        </div>
        <button class="btn btn-secondary" @click="resetSearch">
          <i class="i-refresh mr-2" />
          重置
        </button>
      </div>
    </div>

    <!-- 操作栏 -->
    <div class="action-bar">
      <div class="action-left">
        <span v-if="selectedUsers.length > 0" class="selection-info">
          已选择 {{ selectedUsers.length }} 项
        </span>
      </div>
      <div class="action-right">
        <button
          v-if="selectedUsers.length > 0"
          class="btn btn-danger"
          @click="batchDelete"
        >
          <i class="i-trash mr-2" />
          批量删除
        </button>
        <button class="btn btn-secondary" @click="exportUsers">
          <i class="i-download mr-2" />
          导出
        </button>
      </div>
    </div>

    <!-- 用户表格 -->
    <div class="table-container">
      <table class="table">
        <thead>
          <tr>
            <th class="table-checkbox">
              <input
                type="checkbox"
                :checked="isAllSelected"
                :indeterminate="isIndeterminate"
                @change="toggleSelectAll"
              >
            </th>
            <th>用户信息</th>
            <th>角色</th>
            <th>状态</th>
            <th>注册时间</th>
            <th>最后登录</th>
            <th class="table-actions">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="loading && users.length === 0">
            <td :colspan="8" class="table-loading">
              <div class="loading-container">
                <i class="i-loading animate-spin text-2xl" />
                <span>加载中...</span>
              </div>
            </td>
          </tr>
          <tr v-else-if="users.length === 0">
            <td :colspan="8" class="table-empty">
              <div class="empty-container">
                <i class="i-inbox text-4xl text-gray-400" />
                <p>暂无用户数据</p>
                <button class="btn btn-primary" @click="openCreateModal">
                  创建第一个用户
                </button>
              </div>
            </td>
          </tr>
          <tr
            v-for="user in users"
            :key="user.id"
            class="table-row"
            :class="{ selected: isSelected(user) }"
          >
            <td class="table-checkbox">
              <input
                type="checkbox"
                :checked="isSelected(user)"
                @change="toggleSelection(user)"
              >
            </td>
            <td>
              <div class="user-info">
                <img :src="user.avatar || defaultAvatar" class="user-avatar" alt="avatar">
                <div class="user-details">
                  <div class="user-name">{{ user.name }}</div>
                  <div class="user-email">{{ user.email }}</div>
                </div>
              </div>
            </td>
            <td>
              <span class="role-tag" :class="getRoleClass(user.role)">
                {{ getRoleLabel(user.role) }}
              </span>
            </td>
            <td>
              <span class="status-badge" :class="getStatusClass(user.status)">
                {{ getStatusLabel(user.status) }}
              </span>
            </td>
            <td>{{ formatDate(user.createdAt) }}</td>
            <td>{{ formatDate(user.lastLoginAt) }}</td>
            <td class="table-actions">
              <button
                class="btn btn-text"
                @click="openEditModal(user)"
                :disabled="user.deleted"
              >
                <i class="i-edit" />
              </button>
              <button
                class="btn btn-text"
                @click="resetPassword(user)"
                :disabled="user.deleted"
              >
                <i class="i-key" />
              </button>
              <DropdownMenu>
                <template #trigger>
                  <button class="btn btn-text">
                    <i class="i-ellipsis-v" />
                  </button>
                </template>
                <DropdownItem @click="toggleUserStatus(user)">
                  {{ user.status === 'disabled' ? '启用' : '禁用' }}
                </DropdownItem>
                <DropdownItem
                  @click="deleteUser(user)"
                  class="text-red-600"
                >
                  删除
                </DropdownItem>
              </DropdownMenu>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 分页 -->
    <div v-if="total > 0" class="pagination-container">
      <Pagination
        v-model:page="pagination.page"
        v-model:page-size="pagination.size"
        :total="total"
        @change="handlePageChange"
      />
    </div>

    <!-- 创建/编辑用户模态框 -->
    <UserModal
      :visible="modalVisible"
      :mode="modalMode"
      :user="currentUser"
      @update:visible="handleModalClose"
      @success="handleModalSuccess"
    />

    <!-- 重置密码模态框 -->
    <ResetPasswordModal
      :visible="resetPasswordVisible"
      :user="currentUser"
      @update:visible="resetPasswordVisible = false"
      @success="handleResetPasswordSuccess"
    />

    <!-- 删除确认对话框 -->
    <ConfirmDialog
      :visible="deleteVisible"
      title="删除用户"
      message="确定要删除该用户吗？此操作不可恢复。"
      type="danger"
      @update:visible="deleteVisible = false"
      @confirm="handleDeleteConfirm"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { debounce } from 'lodash-es'
import { userApi } from '@/api/user'
import { formatDate } from '@/utils/date'
import { useTableData } from '@/composables/useTableData'
import UserModal from './components/UserModal.vue'
import ResetPasswordModal from './components/ResetPasswordModal.vue'
import ConfirmDialog from '@/components/base/ConfirmDialog.vue'
import DropdownMenu from '@/components/base/DropdownMenu.vue'
import DropdownItem from '@/components/base/DropdownItem.vue'
import Pagination from '@/components/base/Pagination.vue'

interface User {
  id: number
  name: string
  email: string
  avatar?: string
  role: string
  status: string
  createdAt: string
  lastLoginAt: string
  deleted: boolean
}

// 默认头像
const defaultAvatar = '/images/default-avatar.png'

// 搜索参数
const searchParams = reactive({
  keyword: '',
  status: '',
  role: '',
})

// 使用表格数据管理
const {
  users,
  loading,
  pagination,
  total,
  selectedUsers,
  load: fetchUsers,
  handlePageChange,
  updateSelection,
  getSelectedIds,
  clearSelection,
} = useTableData({
  fetch: userApi.getList,
  initialParams: searchParams,
})

// 模态框相关
const modalVisible = ref(false)
const modalMode = ref<'create' | 'edit'>('create')
const currentUser = ref<User | null>(null)
const resetPasswordVisible = ref(false)
const deleteVisible = ref(false)

// 计算属性
const isAllSelected = computed(() => {
  return users.value.length > 0 && selectedUsers.value.length === users.value.length
})

const isIndeterminate = computed(() => {
  return selectedUsers.value.length > 0 && selectedUsers.value.length < users.value.length
})

// 方法
const isSelected = (user: User) => {
  return selectedUsers.value.some(u => u.id === user.id)
}

const toggleSelection = (user: User) => {
  const newSelection = isSelected(user)
    ? selectedUsers.value.filter(u => u.id !== user.id)
    : [...selectedUsers.value, user]
  updateSelection(newSelection)
}

const toggleSelectAll = () => {
  if (isAllSelected.value) {
    clearSelection()
  } else {
    updateSelection([...users.value])
  }
}

const debouncedSearch = debounce(() => {
  handleSearch()
}, 500)

const handleSearch = () => {
  fetchUsers(true)
}

const resetSearch = () => {
  Object.assign(searchParams, {
    keyword: '',
    status: '',
    role: '',
  })
  fetchUsers(true)
}

const openCreateModal = () => {
  modalMode.value = 'create'
  currentUser.value = null
  modalVisible.value = true
}

const openEditModal = (user: User) => {
  modalMode.value = 'edit'
  currentUser.value = { ...user }
  modalVisible.value = true
}

const handleModalClose = () => {
  modalVisible.value = false
  currentUser.value = null
}

const handleModalSuccess = () => {
  fetchUsers()
  clearSelection()
}

const resetPassword = (user: User) => {
  currentUser.value = user
  resetPasswordVisible.value = true
}

const handleResetPasswordSuccess = () => {
  ElMessage.success('密码重置成功')
  resetPasswordVisible.value = false
}

const toggleUserStatus = async (user: User) => {
  const action = user.status === 'disabled' ? '启用' : '禁用'
  try {
    await ElMessageBox.confirm(
      `确定要${action}该用户吗？`,
      '提示',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
      }
    )

    await userApi.updateStatus(user.id, user.status === 'disabled' ? 'active' : 'disabled')
    ElMessage.success(`${action}成功`)
    fetchUsers()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error(`${action}失败`)
    }
  }
}

const deleteUser = (user: User) => {
  currentUser.value = user
  deleteVisible.value = true
}

const handleDeleteConfirm = async () => {
  if (currentUser.value) {
    try {
      await userApi.delete(currentUser.value.id)
      ElMessage.success('删除成功')
      fetchUsers()
      clearSelection()
    } catch (error) {
      ElMessage.error('删除失败')
    }
  }
}

const batchDelete = async () => {
  try {
    await ElMessageBox.confirm(
      `确定要删除选中的 ${selectedUsers.value.length} 个用户吗？`,
      '批量删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
      }
    )

    await userApi.batchDelete(getSelectedIds())
    ElMessage.success('批量删除成功')
    fetchUsers()
    clearSelection()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('批量删除失败')
    }
  }
}

const exportUsers = async () => {
  try {
    await userApi.export(searchParams)
  } catch (error) {
    ElMessage.error('导出失败')
  }
}

// 工具函数
const getRoleClass = (role: string) => {
  const classes: Record<string, string> = {
    admin: 'bg-red-100 text-red-800',
    user: 'bg-blue-100 text-blue-800',
    guest: 'bg-gray-100 text-gray-800',
  }
  return classes[role] || 'bg-gray-100 text-gray-800'
}

const getRoleLabel = (role: string) => {
  const labels: Record<string, string> = {
    admin: '管理员',
    user: '普通用户',
    guest: '访客',
  }
  return labels[role] || role
}

const getStatusClass = (status: string) => {
  const classes: Record<string, string> = {
    active: 'bg-green-100 text-green-800',
    inactive: 'bg-yellow-100 text-yellow-800',
    disabled: 'bg-red-100 text-red-800',
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

const getStatusLabel = (status: string) => {
  const labels: Record<string, string> = {
    active: '正常',
    inactive: '未激活',
    disabled: '禁用',
  }
  return labels[status] || status
}

// 生命周期
onMounted(() => {
  fetchUsers()
})
</script>

<style scoped>
.user-management {
  @apply p-6;
}

.page-header {
  @apply flex justify-between items-center mb-6;
}

.page-title {
  @apply text-2xl font-bold text-gray-900;
}

.page-description {
  @apply text-gray-600 mt-1;
}

.search-section {
  @apply bg-white p-4 rounded-lg shadow-sm mb-4;
}

.search-form {
  @apply flex gap-4 items-end;
}

.form-item {
  @apply flex-1 min-w-0;
}

.input,
.select {
  @apply w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500;
}

.action-bar {
  @apply flex justify-between items-center mb-4;
}

.selection-info {
  @apply text-sm text-gray-600;
}

.table-container {
  @apply bg-white rounded-lg shadow-sm overflow-hidden;
}

.table {
  @apply w-full;
}

.table th,
.table td {
  @apply px-4 py-3 text-left border-b border-gray-200;
}

.table th {
  @apply bg-gray-50 font-medium text-gray-900;
}

.table-checkbox {
  @apply w-12;
}

.table-actions {
  @apply w-32;
}

.user-info {
  @apply flex items-center;
}

.user-avatar {
  @apply w-10 h-10 rounded-full object-cover mr-3;
}

.user-name {
  @apply font-medium text-gray-900;
}

.user-email {
  @apply text-sm text-gray-500;
}

.role-tag,
.status-badge {
  @apply inline-flex px-2 py-1 text-xs font-medium rounded-full;
}

.btn {
  @apply inline-flex items-center px-3 py-1.5 text-sm font-medium rounded-md transition-colors;
}

.btn-primary {
  @apply bg-blue-600 text-white hover:bg-blue-700;
}

.btn-secondary {
  @apply bg-gray-200 text-gray-700 hover:bg-gray-300;
}

.btn-danger {
  @apply bg-red-600 text-white hover:bg-red-700;
}

.btn-text {
  @apply p-1 text-gray-600 hover:text-gray-900 hover:bg-gray-100 rounded;
}

.table-row.selected {
  @apply bg-blue-50;
}

.table-loading,
.table-empty {
  @apply text-center py-8;
}

.loading-container,
.empty-container {
  @apply flex flex-col items-center justify-center;
}

.pagination-container {
  @apply mt-6 flex justify-end;
}
</style>
```

### UserModal.vue
```vue
<template>
  <Modal
    :visible="visible"
    :title="mode === 'create' ? '新建用户' : '编辑用户'"
    width="600px"
    @update:visible="handleClose"
  >
    <form @submit.prevent="handleSubmit">
      <div class="form-grid">
        <div class="form-group">
          <label class="form-label required">用户名</label>
          <input
            v-model="form.username"
            type="text"
            class="input"
            :class="{ 'error': errors.username }"
            placeholder="请输入用户名"
            @blur="validateField('username')"
          >
          <span v-if="errors.username" class="form-error">
            {{ errors.username }}
          </span>
        </div>

        <div class="form-group">
          <label class="form-label required">邮箱</label>
          <input
            v-model="form.email"
            type="email"
            class="input"
            :class="{ 'error': errors.email }"
            placeholder="请输入邮箱"
            @blur="validateField('email')"
          >
          <span v-if="errors.email" class="form-error">
            {{ errors.email }}
          </span>
        </div>

        <div v-if="mode === 'create'" class="form-group">
          <label class="form-label required">密码</label>
          <input
            v-model="form.password"
            type="password"
            class="input"
            :class="{ 'error': errors.password }"
            placeholder="请输入密码"
            @blur="validateField('password')"
          >
          <span v-if="errors.password" class="form-error">
            {{ errors.password }}
          </span>
        </div>

        <div class="form-group">
          <label class="form-label">昵称</label>
          <input
            v-model="form.nickname"
            type="text"
            class="input"
            placeholder="请输入昵称"
          >
        </div>

        <div class="form-group">
          <label class="form-label">角色</label>
          <select v-model="form.role" class="select">
            <option value="user">普通用户</option>
            <option value="admin">管理员</option>
            <option value="guest">访客</option>
          </select>
        </div>

        <div class="form-group">
          <label class="form-label">状态</label>
          <select v-model="form.status" class="select">
            <option value="active">正常</option>
            <option value="inactive">未激活</option>
            <option value="disabled">禁用</option>
          </select>
        </div>
      </div>
    </form>

    <template #footer>
      <button @click="handleClose" class="btn btn-secondary">
        取消
      </button>
      <button @click="handleSubmit" class="btn btn-primary" :disabled="submitting">
        {{ submitting ? '提交中...' : '确定' }}
      </button>
    </template>
  </Modal>
</template>

<script setup lang="ts">
import { ref, reactive, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { userApi } from '@/api/user'
import Modal from '@/components/base/Modal.vue'
import type { User } from '../UserManagement.vue'

interface Props {
  visible: boolean
  mode: 'create' | 'edit'
  user?: User | null
}

interface FormData {
  username: string
  email: string
  password?: string
  nickname?: string
  role: string
  status: string
}

interface FormErrors {
  [key: string]: string
}

const props = defineProps<Props>()
const emit = defineEmits<{
  'update:visible': [value: boolean]
  success: []
}>()

// 表单数据
const form = reactive<FormData>({
  username: '',
  email: '',
  password: '',
  nickname: '',
  role: 'user',
  status: 'active',
})

// 表单错误
const errors = reactive<FormErrors>({})
const submitting = ref(false)

// 验证规则
const rules = {
  username: [
    { required: true, message: '用户名不能为空' },
    { min: 3, message: '用户名至少3个字符' },
    { pattern: /^[a-zA-Z0-9_]+$/, message: '只能包含字母、数字和下划线' },
  ],
  email: [
    { required: true, message: '邮箱不能为空' },
    { pattern: /^\S+@\S+\.\S+$/, message: '邮箱格式不正确' },
  ],
  password: [
    { required: true, message: '密码不能为空' },
    { min: 6, message: '密码至少6个字符' },
  ],
}

// 验证字段
const validateField = (field: keyof FormData) => {
  const value = form[field]
  const fieldRules = rules[field]

  if (!fieldRules) return true

  // 创建模式下必填的字段
  if (props.mode === 'create' && field === 'password') {
    if (!value) {
      errors[field] = '密码不能为空'
      return false
    }
  }

  for (const rule of fieldRules) {
    if (rule.required && !value) {
      errors[field] = rule.message
      return false
    }

    if (rule.min && value && value.length < rule.min) {
      errors[field] = rule.message
      return false
    }

    if (rule.pattern && value && !rule.pattern.test(value)) {
      errors[field] = rule.message
      return false
    }
  }

  delete errors[field]
  return true
}

// 验证表单
const validateForm = (): boolean => {
  let isValid = true

  Object.keys(form).forEach((field) => {
    if (!validateField(field as keyof FormData)) {
      isValid = false
    }
  })

  return isValid
}

// 提交表单
const handleSubmit = async () => {
  if (!validateForm()) return

  submitting.value = true

  try {
    if (props.mode === 'create') {
      await userApi.create(form)
      ElMessage.success('创建成功')
    } else if (props.user) {
      const updateData = { ...form }
      delete updateData.password // 编辑时不更新密码
      await userApi.update(props.user.id, updateData)
      ElMessage.success('更新成功')
    }

    emit('success')
    handleClose()
  } catch (error) {
    ElMessage.error(props.mode === 'create' ? '创建失败' : '更新失败')
  } finally {
    submitting.value = false
  }
}

// 关闭模态框
const handleClose = () => {
  emit('update:visible', false)
  resetForm()
}

// 重置表单
const resetForm = () => {
  Object.assign(form, {
    username: '',
    email: '',
    password: '',
    nickname: '',
    role: 'user',
    status: 'active',
  })
  Object.keys(errors).forEach((key) => {
    delete errors[key]
  })
}

// 监听 user 变化，填充表单
watch(
  () => props.user,
  (user) => {
    if (user && props.mode === 'edit') {
      Object.assign(form, {
        username: user.name || '',
        email: user.email || '',
        nickname: user.nickname || '',
        role: user.role || 'user',
        status: user.status || 'active',
      })
    }
  },
  { immediate: true }
)
</script>

<style scoped>
.form-grid {
  @apply grid grid-cols-2 gap-4;
}

.form-group {
  @apply space-y-2;
}

.form-label {
  @apply block text-sm font-medium text-gray-700;
}

.input,
.select {
  @apply w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500;
}

.input.error,
.select.error {
  @apply border-red-300 focus:ring-red-500;
}

.form-error {
  @apply text-sm text-red-600;
}

.btn {
  @apply inline-flex items-center px-4 py-2 text-sm font-medium rounded-md transition-colors;
}

.btn-primary {
  @apply bg-blue-600 text-white hover:bg-blue-700 disabled:bg-blue-400;
}

.btn-secondary {
  @apply bg-gray-200 text-gray-700 hover:bg-gray-300;
}
</style>
```

## 2. 完整的仪表板

### Dashboard.vue
```vue
<template>
  <div class="dashboard">
    <!-- 页面头部 -->
    <div class="dashboard-header">
      <div>
        <h1 class="dashboard-title">仪表板</h1>
        <p class="dashboard-subtitle">欢迎回来，{{ userInfo?.name }}！</p>
      </div>
      <div class="header-actions">
        <button class="btn btn-outline" @click="refreshData">
          <i class="i-refresh mr-2" />
          刷新数据
        </button>
        <button class="btn btn-primary" @click="openReportModal">
          <i class="i-file-text mr-2" />
          生成报告
        </button>
      </div>
    </div>

    <!-- 统计卡片 -->
    <div class="stats-grid">
      <div v-for="stat in stats" :key="stat.title" class="stat-card">
        <div class="stat-icon" :class="stat.iconClass">
          <i :class="stat.icon" />
        </div>
        <div class="stat-content">
          <h3 class="stat-value">{{ formatNumber(stat.value) }}</h3>
          <p class="stat-label">{{ stat.title }}</p>
          <div class="stat-change" :class="stat.changeClass">
            <i :class="stat.changeIcon" />
            {{ stat.change }}
          </div>
        </div>
      </div>
    </div>

    <!-- 图表区域 -->
    <div class="charts-grid">
      <!-- 用户增长趋势 -->
      <div class="chart-card">
        <div class="chart-header">
          <h3 class="chart-title">用户增长趋势</h3>
          <select v-model="userGrowthPeriod" class="chart-select" @change="loadUserGrowthChart">
            <option value="7d">近7天</option>
            <option value="30d">近30天</option>
            <option value="90d">近90天</option>
          </select>
        </div>
        <div class="chart-container">
          <LineChart
            :data="userGrowthData"
            :loading="userGrowthLoading"
            :options="chartOptions"
          />
        </div>
      </div>

      <!-- 访问量统计 -->
      <div class="chart-card">
        <div class="chart-header">
          <h3 class="chart-title">访问量统计</h3>
          <select v-model="visitPeriod" class="chart-select" @change="loadVisitChart">
            <option value="today">今天</option>
            <option value="week">本周</option>
            <option value="month">本月</option>
          </select>
        </div>
        <div class="chart-container">
          <BarChart
            :data="visitData"
            :loading="visitLoading"
            :options="chartOptions"
          />
        </div>
      </div>
    </div>

    <!-- 数据表格 -->
    <div class="data-section">
      <div class="section-header">
        <h3 class="section-title">最新动态</h3>
        <router-link to="/activities" class="link-more">
          查看全部
        </router-link>
      </div>
      <div class="activity-list">
        <div
          v-for="activity in recentActivities"
          :key="activity.id"
          class="activity-item"
        >
          <div class="activity-avatar">
            <img :src="activity.userAvatar || defaultAvatar" alt="avatar">
          </div>
          <div class="activity-content">
            <div class="activity-text">
              <span class="activity-user">{{ activity.userName }}</span>
              <span class="activity-action">{{ activity.action }}</span>
              <span v-if="activity.target" class="activity-target">{{ activity.target }}</span>
            </div>
            <div class="activity-time">{{ formatTime(activity.createdAt) }}</div>
          </div>
        </div>
      </div>
    </div>

    <!-- 快捷操作 -->
    <div class="quick-actions">
      <h3 class="section-title">快捷操作</h3>
      <div class="action-grid">
        <button
          v-for="action in quickActions"
          :key="action.title"
          class="action-item"
          @click="handleQuickAction(action)"
        >
          <div class="action-icon" :class="action.iconClass">
            <i :class="action.icon" />
          </div>
          <span class="action-title">{{ action.title }}</span>
        </button>
      </div>
    </div>

    <!-- 报告模态框 -->
    <ReportModal
      :visible="reportModalVisible"
      @update:visible="reportModalVisible = false"
      @success="handleReportSuccess"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/stores/user'
import { dashboardApi } from '@/api/dashboard'
import { formatNumber, formatDate, formatTime } from '@/utils/format'
import LineChart from '@/components/charts/LineChart.vue'
import BarChart from '@/components/charts/BarChart.vue'
import ReportModal from './components/ReportModal.vue'

// 用户信息
const userStore = useUserStore()
const userInfo = computed(() => userStore.userInfo)

// 默认头像
const defaultAvatar = '/images/default-avatar.png'

// 统计数据
const stats = ref([
  {
    title: '总用户数',
    value: 0,
    icon: 'i-users',
    iconClass: 'bg-blue-500',
    change: '+12%',
    changeIcon: 'i-arrow-up',
    changeClass: 'text-green-600',
  },
  {
    title: '今日访问',
    value: 0,
    icon: 'i-eye',
    iconClass: 'bg-green-500',
    change: '+5%',
    changeIcon: 'i-arrow-up',
    changeClass: 'text-green-600',
  },
  {
    title: '订单总数',
    value: 0,
    icon: 'i-shopping-cart',
    iconClass: 'bg-purple-500',
    change: '-3%',
    changeIcon: 'i-arrow-down',
    changeClass: 'text-red-600',
  },
  {
    title: '收入总额',
    value: 0,
    icon: 'i-dollar-sign',
    iconClass: 'bg-orange-500',
    change: '+18%',
    changeIcon: 'i-arrow-up',
    changeClass: 'text-green-600',
  },
])

// 图表数据
const userGrowthPeriod = ref('7d')
const userGrowthData = ref([])
const userGrowthLoading = ref(false)

const visitPeriod = ref('today')
const visitData = ref([])
const visitLoading = ref(false)

const chartOptions = {
  responsive: true,
  maintainAspectRatio: false,
  plugins: {
    legend: {
      display: false,
    },
  },
}

// 最新动态
const recentActivities = ref([])

// 快捷操作
const quickActions = [
  {
    title: '新建用户',
    icon: 'i-user-plus',
    iconClass: 'bg-blue-100 text-blue-600',
    action: 'createUser',
  },
  {
    title: '发布公告',
    icon: 'i-megaphone',
    iconClass: 'bg-green-100 text-green-600',
    action: 'createAnnouncement',
  },
  {
    title: '查看报告',
    icon: 'i-chart-bar',
    iconClass: 'bg-purple-100 text-purple-600',
    action: 'viewReports',
  },
  {
    title: '系统设置',
    icon: 'i-settings',
    iconClass: 'bg-gray-100 text-gray-600',
    action: 'openSettings',
  },
]

// 报告模态框
const reportModalVisible = ref(false)

// 方法
const loadStats = async () => {
  try {
    const response = await dashboardApi.getStats()
    stats.value.forEach((stat, index) => {
      stat.value = response.data[index]?.value || 0
    })
  } catch (error) {
    console.error('Failed to load stats:', error)
  }
}

const loadUserGrowthChart = async () => {
  userGrowthLoading.value = true
  try {
    const response = await dashboardApi.getUserGrowth(userGrowthPeriod.value)
    userGrowthData.value = response.data
  } catch (error) {
    console.error('Failed to load user growth chart:', error)
  } finally {
    userGrowthLoading.value = false
  }
}

const loadVisitChart = async () => {
  visitLoading.value = true
  try {
    const response = await dashboardApi.getVisitStats(visitPeriod.value)
    visitData.value = response.data
  } catch (error) {
    console.error('Failed to load visit chart:', error)
  } finally {
    visitLoading.value = false
  }
}

const loadRecentActivities = async () => {
  try {
    const response = await dashboardApi.getRecentActivities()
    recentActivities.value = response.data
  } catch (error) {
    console.error('Failed to load recent activities:', error)
  }
}

const refreshData = async () => {
  ElMessage.info('正在刷新数据...')
  await Promise.all([
    loadStats(),
    loadUserGrowthChart(),
    loadVisitChart(),
    loadRecentActivities(),
  ])
  ElMessage.success('数据刷新成功')
}

const openReportModal = () => {
  reportModalVisible.value = true
}

const handleReportSuccess = () => {
  ElMessage.success('报告生成成功')
}

const handleQuickAction = (action: any) => {
  switch (action.action) {
    case 'createUser':
      // 跳转到用户创建页面
      router.push('/users/create')
      break
    case 'createAnnouncement':
      // 打开公告创建模态框
      router.push('/announcements/create')
      break
    case 'viewReports':
      // 跳转到报告页面
      router.push('/reports')
      break
    case 'openSettings':
      // 跳转到设置页面
      router.push('/settings')
      break
  }
}

// 生命周期
onMounted(() => {
  loadStats()
  loadUserGrowthChart()
  loadVisitChart()
  loadRecentActivities()
})
</script>

<style scoped>
.dashboard {
  @apply p-6 space-y-6;
}

.dashboard-header {
  @apply flex justify-between items-center;
}

.dashboard-title {
  @apply text-2xl font-bold text-gray-900;
}

.dashboard-subtitle {
  @apply text-gray-600 mt-1;
}

.header-actions {
  @apply flex gap-3;
}

.stats-grid {
  @apply grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6;
}

.stat-card {
  @apply bg-white p-6 rounded-lg shadow-sm flex items-center;
}

.stat-icon {
  @apply w-12 h-12 rounded-lg flex items-center justify-center text-white mr-4;
}

.stat-content {
  @apply flex-1;
}

.stat-value {
  @apply text-2xl font-bold text-gray-900;
}

.stat-label {
  @apply text-sm text-gray-600 mt-1;
}

.stat-change {
  @apply flex items-center text-sm mt-2;
}

.charts-grid {
  @apply grid grid-cols-1 lg:grid-cols-2 gap-6;
}

.chart-card {
  @apply bg-white p-6 rounded-lg shadow-sm;
}

.chart-header {
  @apply flex justify-between items-center mb-4;
}

.chart-title {
  @apply text-lg font-semibold text-gray-900;
}

.chart-select {
  @apply px-3 py-1 border border-gray-300 rounded-md text-sm;
}

.chart-container {
  @apply h-64;
}

.data-section,
.quick-actions {
  @apply bg-white p-6 rounded-lg shadow-sm;
}

.section-header {
  @apply flex justify-between items-center mb-4;
}

.section-title {
  @apply text-lg font-semibold text-gray-900;
}

.link-more {
  @apply text-blue-600 hover:text-blue-700 text-sm;
}

.activity-list {
  @apply space-y-4;
}

.activity-item {
  @apply flex items-start space-x-3;
}

.activity-avatar img {
  @apply w-10 h-10 rounded-full object-cover;
}

.activity-content {
  @apply flex-1 min-w-0;
}

.activity-text {
  @apply text-sm text-gray-900;
}

.activity-user {
  @apply font-medium;
}

.activity-action {
  @apply text-gray-600;
}

.activity-target {
  @apply text-gray-700 font-medium;
}

.activity-time {
  @apply text-xs text-gray-500 mt-1;
}

.action-grid {
  @apply grid grid-cols-2 md:grid-cols-4 gap-4;
}

.action-item {
  @apply flex flex-col items-center p-4 border border-gray-200 rounded-lg hover:border-blue-500 hover:shadow-md transition-all cursor-pointer;
}

.action-icon {
  @apply w-12 h-12 rounded-lg flex items-center justify-center mb-2;
}

.action-title {
  @apply text-sm text-gray-700;
}

.btn {
  @apply inline-flex items-center px-4 py-2 text-sm font-medium rounded-md transition-colors;
}

.btn-primary {
  @apply bg-blue-600 text-white hover:bg-blue-700;
}

.btn-outline {
  @apply border border-gray-300 text-gray-700 hover:bg-gray-50;
}
</style>
```

## 3. 完整的认证系统

### Login.vue
```vue
<template>
  <div class="login-container">
    <div class="login-card">
      <!-- Logo区域 -->
      <div class="login-header">
        <img src="/logo.png" alt="Logo" class="login-logo">
        <h1 class="login-title">欢迎回来</h1>
        <p class="login-subtitle">请登录您的账户</p>
      </div>

      <!-- 登录表单 -->
      <form @submit.prevent="handleLogin" class="login-form">
        <div class="form-group">
          <label class="form-label">邮箱</label>
          <div class="input-group">
            <i class="i-envelope input-icon" />
            <input
              v-model="form.email"
              type="email"
              class="input"
              :class="{ 'error': errors.email }"
              placeholder="请输入邮箱"
              @blur="validateField('email')"
            >
          </div>
          <span v-if="errors.email" class="form-error">
            {{ errors.email }}
          </span>
        </div>

        <div class="form-group">
          <label class="form-label">密码</label>
          <div class="input-group">
            <i class="i-lock input-icon" />
            <input
              v-model="form.password"
              :type="showPassword ? 'text' : 'password'"
              class="input"
              :class="{ 'error': errors.password }"
              placeholder="请输入密码"
              @blur="validateField('password')"
            >
            <button
              type="button"
              class="password-toggle"
              @click="togglePassword"
            >
              <i :class="showPassword ? 'i-eye-off' : 'i-eye'" />
            </button>
          </div>
          <span v-if="errors.password" class="form-error">
            {{ errors.password }}
          </span>
        </div>

        <div class="form-options">
          <label class="checkbox-group">
            <input v-model="form.remember" type="checkbox" class="checkbox">
            <span class="checkbox-text">记住我</span>
          </label>
          <router-link to="/forgot-password" class="forgot-link">
            忘记密码？
          </router-link>
        </div>

        <button type="submit" class="login-btn" :disabled="loading">
          <i v-if="loading" class="i-loading animate-spin mr-2" />
          {{ loading ? '登录中...' : '登录' }}
        </button>
      </form>

      <!-- 第三方登录 -->
      <div class="divider">
        <span>或</span>
      </div>

      <div class="social-login">
        <button class="social-btn github" @click="handleSocialLogin('github')">
          <i class="i-github" />
          GitHub 登录
        </button>
        <button class="social-btn google" @click="handleSocialLogin('google')">
          <i class="i-google" />
          Google 登录
        </button>
      </div>

      <!-- 注册链接 -->
      <div class="register-link">
        还没有账户？
        <router-link to="/register" class="link">
          立即注册
        </router-link>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '@/stores/auth'
import { authApi } from '@/api/auth'

const router = useRouter()
const authStore = useAuthStore()

// 表单数据
const form = reactive({
  email: '',
  password: '',
  remember: false,
})

// 表单错误
const errors = ref<Record<string, string>>({})
const loading = ref(false)
const showPassword = ref(false)

// 验证规则
const rules = {
  email: [
    { required: true, message: '邮箱不能为空' },
    { pattern: /^\S+@\S+\.\S+$/, message: '邮箱格式不正确' },
  ],
  password: [
    { required: true, message: '密码不能为空' },
    { min: 6, message: '密码至少6个字符' },
  ],
}

// 验证字段
const validateField = (field: string) => {
  const value = form[field as keyof typeof form]
  const fieldRules = rules[field as keyof typeof rules]

  if (!fieldRules) return true

  for (const rule of fieldRules) {
    if (rule.required && !value) {
      errors.value[field] = rule.message
      return false
    }

    if (rule.pattern && !rule.pattern.test(value)) {
      errors.value[field] = rule.message
      return false
    }

    if (rule.min && value.length < rule.min) {
      errors.value[field] = rule.message
      return false
    }
  }

  delete errors.value[field]
  return true
}

// 验证表单
const validateForm = (): boolean => {
  let isValid = true

  Object.keys(form).forEach((field) => {
    if (field !== 'remember' && !validateField(field)) {
      isValid = false
    }
  })

  return isValid
}

// 切换密码可见性
const togglePassword = () => {
  showPassword.value = !showPassword.value
}

// 处理登录
const handleLogin = async () => {
  if (!validateForm()) return

  loading.value = true

  try {
    await authStore.login(form)
    ElMessage.success('登录成功')

    // 记住登录状态
    if (form.remember) {
      localStorage.setItem('rememberEmail', form.email)
    }

    // 跳转到目标页面
    const redirect = router.currentRoute.value.query.redirect as string
    router.push(redirect || '/dashboard')
  } catch (error) {
    ElMessage.error('登录失败，请检查用户名和密码')
  } finally {
    loading.value = false
  }
}

// 处理第三方登录
const handleSocialLogin = async (provider: string) => {
  try {
    loading.value = true

    // 获取第三方授权URL
    const response = await authApi.getSocialAuthUrl(provider)

    // 跳转到第三方授权页面
    window.location.href = response.data.url
  } catch (error) {
    ElMessage.error(`${provider} 登录失败`)
    loading.value = false
  }
}

// 初始化
onMounted(() => {
  // 如果有记住的邮箱，自动填充
  const rememberEmail = localStorage.getItem('rememberEmail')
  if (rememberEmail) {
    form.email = rememberEmail
    form.remember = true
  }
})
</script>

<style scoped>
.login-container {
  @apply min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4;
}

.login-card {
  @apply w-full max-w-md bg-white rounded-lg shadow-lg p-8;
}

.login-header {
  @apply text-center mb-8;
}

.login-logo {
  @apply w-16 h-16 mx-auto mb-4;
}

.login-title {
  @apply text-2xl font-bold text-gray-900;
}

.login-subtitle {
  @apply text-gray-600 mt-2;
}

.login-form {
  @apply space-y-6;
}

.form-group {
  @apply space-y-2;
}

.form-label {
  @apply block text-sm font-medium text-gray-700;
}

.input-group {
  @apply relative;
}

.input-icon {
  @apply absolute left-3 top-1/2 -translate-y-1/2 text-gray-400;
}

.input {
  @apply w-full pl-10 pr-10 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500;
}

.password-toggle {
  @apply absolute right-3 top-1/2 -translate-y-1/2 text-gray-400 hover:text-gray-600;
}

.input.error {
  @apply border-red-300 focus:ring-red-500;
}

.form-error {
  @apply text-sm text-red-600;
}

.form-options {
  @apply flex items-center justify-between;
}

.checkbox-group {
  @apply flex items-center;
}

.checkbox {
  @apply h-4 w-4 text-blue-600 rounded focus:ring-blue-500;
}

.checkbox-text {
  @apply ml-2 text-sm text-gray-700;
}

.forgot-link {
  @apply text-sm text-blue-600 hover:text-blue-700;
}

.login-btn {
  @apply w-full flex items-center justify-center py-2 px-4 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed;
}

.divider {
  @apply relative my-6;
}

.divider::before {
  @apply absolute inset-0 top-1/2 h-px bg-gray-200;
}

.divider span {
  @apply relative bg-white px-2 text-sm text-gray-500;
}

.social-login {
  @apply space-y-3;
}

.social-btn {
  @apply w-full flex items-center justify-center py-2 px-4 border border-gray-300 rounded-md text-sm font-medium text-gray-700 hover:bg-gray-50;
}

.social-btn.github {
  @apply hover:border-gray-400;
}

.social-btn.google {
  @apply hover:border-gray-400;
}

.register-link {
  @apply text-center text-sm text-gray-600;
}

.link {
  @apply font-medium text-blue-600 hover:text-blue-700;
}
</style>
```

## 4. 最佳实践总结

1. **代码组织**：
   - 清晰的文件结构
   - 合理的组件拆分
   - 统一的命名规范

2. **用户体验**：
   - 加载状态提示
   - 错误处理和反馈
   - 响应式设计

3. **性能优化**：
   - 防抖搜索
   - 虚拟滚动
   - 懒加载图片

4. **安全性**：
   - 表单验证
   - XSS 防护
   - 权限控制

违反这些规则的代码将不会被接受！