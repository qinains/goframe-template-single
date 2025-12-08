# Vue3 通用模式

## 核心原则

- **复用性**：模式应可在多个场景复用
- **可维护性**：代码清晰，易于理解和修改
- **性能优化**：考虑性能影响
- **用户体验**：注重交互细节

## 1. 状态管理模式

### 状态提升
```vue
<!-- Parent.vue -->
<template>
  <div>
    <ChildComponent :count="count" @update="handleUpdate" />
    <DisplayComponent :value="count" />
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import ChildComponent from './ChildComponent.vue'
import DisplayComponent from './DisplayComponent.vue'

const count = ref(0)

const handleUpdate = (newValue: number) => {
  count.value = newValue
}
</script>

<!-- ChildComponent.vue -->
<template>
  <button @click="increment">
    Count: {{ count }}
  </button>
</template>

<script setup lang="ts">
interface Props {
  count: number
}

interface Emits {
  update: [value: number]
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const increment = () => {
  emit('update', props.count + 1)
}
</script>
```

### 使用 Pinia 共享状态
```typescript
// stores/counter.ts
import { defineStore } from 'pinia'

export const useCounterStore = defineStore('counter', {
  state: () => ({
    count: 0,
    history: [] as number[],
  }),

  getters: {
    doubleCount: (state) => state.count * 2,
    isEven: (state) => state.count % 2 === 0,
  },

  actions: {
    increment(value = 1) {
      this.history.push(this.count)
      this.count += value
    },

    decrement(value = 1) {
      this.history.push(this.count)
      this.count -= value
    },

    reset() {
      this.count = 0
      this.history = []
    },
  },
})

// 在组件中使用
<script setup lang="ts">
import { storeToRefs } from 'pinia'
import { useCounterStore } from '@/stores/counter'

const counterStore = useCounterStore()
const { count, doubleCount, isEven } = storeToRefs(counterStore)
</script>
```

## 2. 表单处理模式

### 基础表单
```vue
<template>
  <form @submit.prevent="handleSubmit">
    <div class="form-group">
      <label>用户名</label>
      <input
        v-model="form.username"
        type="text"
        :class="{ 'error': errors.username }"
        @blur="validateField('username')"
      >
      <span v-if="errors.username" class="error-message">
        {{ errors.username }}
      </span>
    </div>

    <div class="form-group">
      <label>邮箱</label>
      <input
        v-model="form.email"
        type="email"
        :class="{ 'error': errors.email }"
        @blur="validateField('email')"
      >
      <span v-if="errors.email" class="error-message">
        {{ errors.email }}
      </span>
    </div>

    <button type="submit" :disabled="isSubmitting">
      {{ isSubmitting ? '提交中...' : '提交' }}
    </button>
  </form>
</template>

<script setup lang="ts">
interface FormData {
  username: string
  email: string
}

interface FormErrors {
  [key: string]: string
}

const form = reactive<FormData>({
  username: '',
  email: '',
})

const errors = reactive<FormErrors>({})
const isSubmitting = ref(false)

// 验证规则
const rules = {
  username: [
    { required: true, message: '用户名不能为空' },
    { min: 3, message: '用户名至少3个字符' },
  ],
  email: [
    { required: true, message: '邮箱不能为空' },
    { pattern: /^\S+@\S+\.\S+$/, message: '邮箱格式不正确' },
  ],
}

// 验证单个字段
const validateField = (field: keyof FormData) => {
  const value = form[field]
  const fieldRules = rules[field]

  if (!fieldRules) return true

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

// 验证整个表单
const validateForm = (): boolean => {
  let isValid = true

  Object.keys(form).forEach((field) => {
    if (!validateField(field as keyof FormData)) {
      isValid = false
    }
  })

  return isValid
}

// 提交处理
const handleSubmit = async () => {
  if (!validateForm()) return

  isSubmitting.value = true

  try {
    await api.submitForm(form)
    // 成功处理
    ElMessage.success('提交成功')
    resetForm()
  } catch (error) {
    ElMessage.error('提交失败')
  } finally {
    isSubmitting.value = false
  }
}

// 重置表单
const resetForm = () => {
  Object.assign(form, {
    username: '',
    email: '',
  })
  Object.keys(errors).forEach((key) => {
    delete errors[key]
  })
}
</script>
```

### 动态表单
```vue
<template>
  <div>
    <div v-for="(field, index) in formFields" :key="field.id" class="form-group">
      <label>{{ field.label }}</label>
      <input
        v-model="field.value"
        :type="field.type"
        :placeholder="field.placeholder"
        @input="updateFormData"
      >
      <button @click="removeField(index)" class="btn-remove">
        删除
      </button>
    </div>

    <button @click="addField" class="btn-add">
      添加字段
    </button>

    <button @click="submitForm" class="btn-submit">
      提交
    </button>
  </div>
</template>

<script setup lang="ts">
interface FormField {
  id: string
  label: string
  type: string
  value: any
  placeholder?: string
}

const formFields = ref<FormField[]>([
  {
    id: '1',
    label: '姓名',
    type: 'text',
    value: '',
    placeholder: '请输入姓名',
  },
  {
    id: '2',
    label: '年龄',
    type: 'number',
    value: null,
    placeholder: '请输入年龄',
  },
])

const addField = () => {
  const newField: FormField = {
    id: Date.now().toString(),
    label: `字段${formFields.value.length + 1}`,
    type: 'text',
    value: '',
  }
  formFields.value.push(newField)
}

const removeField = (index: number) => {
  formFields.value.splice(index, 1)
}

const updateFormData = () => {
  // 表单数据变化时的处理
  console.log('Form updated:', formFields.value)
}

const submitForm = () => {
  const formData = formFields.value.reduce((acc, field) => {
    acc[field.label] = field.value
    return acc
  }, {} as Record<string, any>)

  console.log('Submitted data:', formData)
}
</script>
```

## 3. 列表渲染模式

### 基础列表
```vue
<template>
  <div class="list-container">
    <div class="list-header">
      <h2>用户列表</h2>
      <div class="list-actions">
        <input
          v-model="searchQuery"
          placeholder="搜索用户..."
          class="search-input"
        >
        <button @click="refreshList" class="btn-refresh">
          刷新
        </button>
      </div>
    </div>

    <!-- 加载状态 -->
    <div v-if="loading" class="list-loading">
      <i class="i-loading animate-spin" />
      <span>加载中...</span>
    </div>

    <!-- 空状态 -->
    <div v-else-if="filteredUsers.length === 0" class="list-empty">
      <i class="i-inbox" />
      <p>暂无数据</p>
    </div>

    <!-- 列表内容 -->
    <div v-else class="list-content">
      <div
        v-for="user in filteredUsers"
        :key="user.id"
        class="list-item"
        :class="{ active: selectedUserId === user.id }"
        @click="selectUser(user)"
      >
        <img :src="user.avatar || '/default-avatar.png'" class="user-avatar" />
        <div class="user-info">
          <h3 class="user-name">{{ user.name }}</h3>
          <p class="user-email">{{ user.email }}</p>
        </div>
        <div class="user-actions">
          <button @click.stop="editUser(user)" class="btn-edit">
            编辑
          </button>
          <button @click.stop="deleteUser(user)" class="btn-delete">
            删除
          </button>
        </div>
      </div>
    </div>

    <!-- 分页 -->
    <div v-if="totalPages > 1" class="list-pagination">
      <button
        :disabled="currentPage === 1"
        @click="changePage(currentPage - 1)"
      >
        上一页
      </button>
      <span>第 {{ currentPage }} 页，共 {{ totalPages }} 页</span>
      <button
        :disabled="currentPage === totalPages"
        @click="changePage(currentPage + 1)"
      >
        下一页
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'

interface User {
  id: number
  name: string
  email: string
  avatar?: string
}

// 响应式数据
const users = ref<User[]>([])
const loading = ref(false)
const searchQuery = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const selectedUserId = ref<number | null>(null)

// 计算属性
const totalPages = computed(() => Math.ceil(total.value / pageSize.value))

const filteredUsers = computed(() => {
  if (!searchQuery.value) return users.value

  return users.value.filter(user =>
    user.name.toLowerCase().includes(searchQuery.value.toLowerCase()) ||
    user.email.toLowerCase().includes(searchQuery.value.toLowerCase())
  )
})

// 方法
const fetchUsers = async () => {
  loading.value = true
  try {
    const response = await api.getUsers({
      page: currentPage.value,
      size: pageSize.value,
    })
    users.value = response.data
    total.value = response.total
  } catch (error) {
    console.error('Failed to fetch users:', error)
  } finally {
    loading.value = false
  }
}

const refreshList = () => {
  currentPage.value = 1
  fetchUsers()
}

const changePage = (page: number) => {
  currentPage.value = page
  fetchUsers()
}

const selectUser = (user: User) => {
  selectedUserId.value = user.id
}

const editUser = (user: User) => {
  // 编辑逻辑
  console.log('Edit user:', user)
}

const deleteUser = async (user: User) => {
  if (confirm(`确定删除用户 ${user.name} 吗？`)) {
    try {
      await api.deleteUser(user.id)
      fetchUsers()
      ElMessage.success('删除成功')
    } catch (error) {
      ElMessage.error('删除失败')
    }
  }
}

// 生命周期
onMounted(() => {
  fetchUsers()
})
</script>

<style scoped>
.list-container {
  @apply max-w-4xl mx-auto p-4;
}

.list-header {
  @apply flex justify-between items-center mb-4;
}

.list-actions {
  @apply flex gap-2;
}

.search-input {
  @apply px-3 py-2 border border-gray-300 rounded-md;
}

.list-loading {
  @apply flex items-center justify-center py-8 text-gray-500;
}

.list-empty {
  @apply flex flex-col items-center justify-center py-8 text-gray-500;
}

.list-content {
  @apply space-y-2;
}

.list-item {
  @apply flex items-center p-4 bg-white border border-gray-200 rounded-lg hover:shadow-md transition-shadow;
}

.list-item.active {
  @apply border-blue-500 bg-blue-50;
}

.user-avatar {
  @apply w-12 h-12 rounded-full object-cover;
}

.user-info {
  @apply flex-1 ml-4;
}

.user-name {
  @apply font-semibold text-gray-900;
}

.user-email {
  @apply text-sm text-gray-500;
}

.user-actions {
  @apply flex gap-2;
}

.list-pagination {
  @apply flex justify-center items-center gap-4 mt-6;
}
</style>
```

### 虚拟滚动列表
```vue
<template>
  <div
    ref="containerRef"
    class="virtual-list"
    :style="{ height: containerHeight + 'px' }"
    @scroll="handleScroll"
  >
    <div class="virtual-list-phantom" :style="{ height: totalHeight + 'px' }" />
    <div
      class="virtual-list-content"
      :style="{ transform: `translateY(${offsetY}px)` }"
    >
      <div
        v-for="item in visibleItems"
        :key="item.id"
        class="virtual-list-item"
        :style="{ height: itemHeight + 'px' }"
      >
        <slot name="item" :item="item" :index="item.index" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'

interface Props {
  items: any[]
  itemHeight: number
  containerHeight: number
  bufferSize?: number
}

const props = withDefaults(defineProps<Props>(), {
  bufferSize: 5,
})

const containerRef = ref<HTMLElement>()
const scrollTop = ref(0)

// 计算可见范围
const visibleRange = computed(() => {
  const startIndex = Math.max(
    0,
    Math.floor(scrollTop.value / props.itemHeight) - props.bufferSize
  )
  const endIndex = Math.min(
    props.items.length - 1,
    Math.ceil((scrollTop.value + props.containerHeight) / props.itemHeight) + props.bufferSize
  )
  return { startIndex, endIndex }
})

// 可见项目
const visibleItems = computed(() => {
  const { startIndex, endIndex } = visibleRange.value
  return props.items.slice(startIndex, endIndex + 1).map((item, index) => ({
    ...item,
    index: startIndex + index,
  }))
})

// 总高度
const totalHeight = computed(() => props.items.length * props.itemHeight)

// 偏移量
const offsetY = computed(() => {
  const { startIndex } = visibleRange.value
  return startIndex * props.itemHeight
})

// 处理滚动
const handleScroll = (e: Event) => {
  scrollTop.value = (e.target as HTMLElement).scrollTop
}

// 滚动到指定索引
const scrollToIndex = (index: number) => {
  if (containerRef.value) {
    const scrollTop = index * props.itemHeight
    containerRef.value.scrollTop = scrollTop
  }
}

// 滚动到指定项目
const scrollToItem = (item: any) => {
  const index = props.items.indexOf(item)
  if (index > -1) {
    scrollToIndex(index)
  }
}

// 生命周期
onMounted(() => {
  containerRef.value?.addEventListener('scroll', handleScroll)
})

onUnmounted(() => {
  containerRef.value?.removeEventListener('scroll', handleScroll)
})

// 暴露方法
defineExpose({
  scrollToIndex,
  scrollToItem,
})
</script>

<style scoped>
.virtual-list {
  @apply overflow-auto;
}

.virtual-list-content {
  @apply relative;
}

.virtual-list-item {
  @apply absolute left-0 right-0;
}
</style>
```

## 4. 模态框和弹窗模式

### 基础模态框
```vue
<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="visible" class="modal-overlay" @click="handleOverlayClick">
        <div class="modal-container" @click.stop>
          <!-- 头部 -->
          <div class="modal-header">
            <h3 class="modal-title">{{ title }}</h3>
            <button @click="close" class="modal-close">
              <i class="i-close" />
            </button>
          </div>

          <!-- 内容 -->
          <div class="modal-body">
            <slot />
          </div>

          <!-- 底部 -->
          <div v-if="$slots.footer" class="modal-footer">
            <slot name="footer" />
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
interface Props {
  visible: boolean
  title?: string
  closable?: boolean
  maskClosable?: boolean
  width?: string
  zIndex?: number
}

const props = withDefaults(defineProps<Props>(), {
  closable: true,
  maskClosable: true,
  width: '500px',
  zIndex: 1000,
})

const emit = defineEmits<{
  'update:visible': [value: boolean]
  close: []
}>()

const close = () => {
  emit('update:visible', false)
  emit('close')
}

const handleOverlayClick = () => {
  if (props.maskClosable) {
    close()
  }
}

// ESC 键关闭
onMounted(() => {
  const handleKeydown = (e: KeyboardEvent) => {
    if (e.key === 'Escape' && props.visible) {
      close()
    }
  }
  document.addEventListener('keydown', handleKeydown)

  onUnmounted(() => {
    document.removeEventListener('keydown', handleKeydown)
  })
})
</script>

<style scoped>
.modal-overlay {
  @apply fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50;
}

.modal-container {
  @apply bg-white rounded-lg shadow-xl max-w-full max-h-screen overflow-auto;
  width: v-bind(width);
  z-index: v-bind(zIndex);
}

.modal-header {
  @apply flex items-center justify-between p-4 border-b border-gray-200;
}

.modal-title {
  @apply text-lg font-semibold text-gray-900;
}

.modal-close {
  @apply p-1 text-gray-400 hover:text-gray-600 transition-colors;
}

.modal-body {
  @apply p-4;
}

.modal-footer {
  @apply p-4 border-t border-gray-200 flex justify-end gap-2;
}

/* 过渡动画 */
.modal-enter-active,
.modal-leave-active {
  transition: opacity 0.3s, transform 0.3s;
}

.modal-enter-from,
.modal-leave-to {
  opacity: 0;
}

.modal-enter-from .modal-container,
.modal-leave-to .modal-container {
  transform: scale(0.9);
}
</style>
```

### 确认对话框
```vue
<template>
  <Modal
    :visible="visible"
    :title="title"
    width="400px"
    @update:visible="handleClose"
  >
    <div class="confirm-content">
      <div v-if="type === 'warning'" class="confirm-icon warning">
        <i class="i-warning" />
      </div>
      <div v-else-if="type === 'danger'" class="confirm-icon danger">
        <i class="i-error" />
      </div>
      <div v-else class="confirm-icon info">
        <i class="i-info" />
      </div>

      <p class="confirm-message">{{ message }}</p>

      <div v-if="description" class="confirm-description">
        {{ description }}
      </div>
    </div>

    <template #footer>
      <button @click="handleCancel" class="btn btn-secondary">
        {{ cancelText }}
      </button>
      <button @click="handleConfirm" class="btn" :class="confirmButtonClass">
        {{ confirmText }}
      </button>
    </template>
  </Modal>
</template>

<script setup lang="ts">
import Modal from './Modal.vue'

interface Props {
  visible: boolean
  title?: string
  message: string
  description?: string
  type?: 'info' | 'warning' | 'danger'
  confirmText?: string
  cancelText?: string
}

const props = withDefaults(defineProps<Props>(), {
  type: 'info',
  confirmText: '确定',
  cancelText: '取消',
})

const emit = defineEmits<{
  'update:visible': [value: boolean]
  confirm: []
  cancel: []
}>()

const confirmButtonClass = computed(() => {
  switch (props.type) {
    case 'warning':
      return 'btn-warning'
    case 'danger':
      return 'btn-danger'
    default:
      return 'btn-primary'
  }
})

const handleConfirm = () => {
  emit('confirm')
  emit('update:visible', false)
}

const handleCancel = () => {
  emit('cancel')
  emit('update:visible', false)
}

const handleClose = () => {
  emit('update:visible', false)
}
</script>

<style scoped>
.confirm-content {
  @apply flex flex-col items-center py-4;
}

.confirm-icon {
  @apply w-12 h-12 rounded-full flex items-center justify-center mb-4;
}

.confirm-icon.warning {
  @apply bg-yellow-100 text-yellow-600;
}

.confirm-icon.danger {
  @apply bg-red-100 text-red-600;
}

.confirm-icon.info {
  @apply bg-blue-100 text-blue-600;
}

.confirm-message {
  @apply text-center text-gray-900 font-medium mb-2;
}

.confirm-description {
  @apply text-center text-gray-500 text-sm;
}
</style>
```

## 5. 条件渲染模式

### 多条件渲染
```vue
<template>
  <div>
    <!-- 加载状态 -->
    <div v-if="loading" class="loading-state">
      <i class="i-loading animate-spin" />
      <span>加载中...</span>
    </div>

    <!-- 错误状态 -->
    <div v-else-if="error" class="error-state">
      <i class="i-error" />
      <p>{{ error }}</p>
      <button @click="retry" class="btn-retry">
        重试
      </button>
    </div>

    <!-- 空数据状态 -->
    <div v-else-if="!data || data.length === 0" class="empty-state">
      <i class="i-inbox" />
      <p>暂无数据</p>
      <button v-if="canCreate" @click="create" class="btn-primary">
        创建第一个
      </button>
    </div>

    <!-- 正常内容 -->
    <div v-else class="content">
      <slot :data="data" />
    </div>
  </div>
</template>

<script setup lang="ts">
interface Props {
  loading: boolean
  error?: string | null
  data?: any
  canCreate?: boolean
}

withDefaults(defineProps<Props>(), {
  error: null,
  data: null,
  canCreate: false,
})

const emit = defineEmits<{
  retry: []
  create: []
}>()

const retry = () => {
  emit('retry')
}

const create = () => {
  emit('create')
}
</script>

<style scoped>
.loading-state,
.error-state,
.empty-state {
  @apply flex flex-col items-center justify-center py-12 text-gray-500;
}

.error-state {
  @apply text-red-500;
}

.btn-retry,
.btn-primary {
  @apply mt-4 px-4 py-2 rounded-md;
}

.btn-retry {
  @apply bg-gray-200 text-gray-700 hover:bg-gray-300;
}

.btn-primary {
  @apply bg-blue-600 text-white hover:bg-blue-700;
}
</style>
```

## 6. 最佳实践总结

1. **状态管理**：
   - 合理选择状态提升或使用状态管理库
   - 避免过度使用全局状态
   - 保持状态的单一数据源

2. **表单处理**：
   - 实时验证提升用户体验
   - 提供清晰的错误提示
   - 防止重复提交

3. **列表渲染**：
   - 大数据量使用虚拟滚动
   - 提供加载和空状态
   - 实现搜索和分页功能

4. **模态框**：
   - 使用 Teleport 避免层级问题
   - 支持键盘操作（ESC关闭）
   - 提供遮罩层点击关闭选项

违反这些规则的代码将不会被接受！