# Vue3 加载和错误状态

## 核心原则

- **用户友好**：提供清晰的加载和错误反馈
- **一致性**：统一的状态展示风格
- **可恢复性**：提供错误恢复机制
- **性能考虑**：避免阻塞用户操作

## 1. 加载状态组件

### 全屏加载
```vue
<!-- components/base/Loading.vue -->
<template>
  <Transition name="loading">
    <div v-if="visible" class="loading-overlay" :class="{ fullscreen }">
      <div class="loading-content">
        <div class="loading-spinner">
          <i :class="spinnerIcon" :style="{ fontSize: `${size}px` }" />
        </div>
        <p v-if="text" class="loading-text">
          {{ text }}
        </p>
        <p v-if="description" class="loading-description">
          {{ description }}
        </p>
      </div>
    </div>
  </Transition>
</template>

<script setup lang="ts">
interface Props {
  visible?: boolean
  fullscreen?: boolean
  text?: string
  description?: string
  size?: number
  spinner?: 'default' | 'dots' | 'pulse' | 'bars'
}

const props = withDefaults(defineProps<Props>(), {
  visible: true,
  fullscreen: false,
  size: 40,
  spinner: 'default',
})

const spinnerIcon = computed(() => {
  const icons = {
    default: 'i-loading',
    dots: 'i-dots',
    pulse: 'i-pulse',
    bars: 'i-bars',
  }
  return icons[props.spinner] || icons.default
})
</script>

<style scoped>
.loading-overlay {
  @apply fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50;
}

.loading-overlay.fullscreen {
  @apply fixed;
}

.loading-content {
  @apply flex flex-col items-center justify-center text-center;
}

.loading-spinner {
  @apply text-blue-500;
}

.loading-text {
  @apply mt-4 text-lg font-medium text-white;
}

.loading-description {
  @apply mt-2 text-sm text-gray-300 max-w-sm;
}

/* 过渡动画 */
.loading-enter-active,
.loading-leave-active {
  transition: opacity 0.3s;
}

.loading-enter-from,
.loading-leave-to {
  opacity: 0;
}
</style>
```

### 按钮加载状态
```vue
<template>
  <button
    :class="buttonClasses"
    :disabled="disabled || loading"
    @click="handleClick"
  >
    <i v-if="loading && !hideText" :class="loadingIcon" />
    <i v-if="icon && !loading" :class="icon" />
    <span v-if="!hideText">
      <slot>{{ loading ? loadingText : text }}</slot>
    </span>
  </button>
</template>

<script setup lang="ts">
interface Props {
  loading?: boolean
  disabled?: boolean
  type?: 'primary' | 'secondary' | 'danger'
  size?: 'sm' | 'md' | 'lg'
  icon?: string
  text?: string
  loadingText?: string
  hideText?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  type: 'primary',
  size: 'md',
})

const emit = defineEmits<{
  click: [event: MouseEvent]
}>()

const loadingIcon = 'i-loading animate-spin'

const buttonClasses = computed(() => {
  const classes = [
    'btn',
    `btn-${props.type}`,
    `btn-${props.size}`,
  ]

  if (props.disabled || props.loading) {
    classes.push('btn-disabled')
  }

  return classes.join(' ')
})

const handleClick = (event: MouseEvent) => {
  if (props.disabled || props.loading) return
  emit('click', event)
}
</script>

<style scoped>
.btn {
  @apply inline-flex items-center justify-center font-medium rounded-md transition-all duration-200;
}

.btn-sm {
  @apply px-3 py-1.5 text-sm;
}

.btn-md {
  @apply px-4 py-2 text-sm;
}

.btn-lg {
  @apply px-6 py-3 text-base;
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

.btn-disabled {
  @apply opacity-50 cursor-not-allowed;
}
</style>
```

### 骨架加载
```vue
<template>
  <div class="skeleton" :class="skeletonClass">
    <div v-if="avatar" class="skeleton-avatar" />
    <div class="skeleton-content">
      <div v-if="title" class="skeleton-title"></div>
      <div v-if="text" class="skeleton-text"></div>
      <div v-if="paragraph" class="skeleton-paragraph">
        <div v-for="n in paragraphLines" :key="n" class="skeleton-line"></div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
interface Props {
  avatar?: boolean
  title?: boolean
  text?: boolean
  paragraph?: boolean
  paragraphLines?: number
  loading?: boolean
  animated?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  paragraphLines: 3,
  loading: true,
  animated: true,
})

const skeletonClass = computed(() => ({
  'skeleton-animated': props.animated,
}))
</script>

<style scoped>
.skeleton {
  @apply flex;
}

.skeleton-avatar {
  @apply w-12 h-12 bg-gray-200 rounded-full mr-4 flex-shrink-0;
}

.skeleton-content {
  @apply flex-1 space-y-2;
}

.skeleton-title {
  @apply h-6 bg-gray-200 rounded w-1/3;
}

.skeleton-text {
  @apply h-4 bg-gray-200 rounded w-2/3;
}

.skeleton-paragraph {
  @apply space-y-2;
}

.skeleton-line {
  @apply h-4 bg-gray-200 rounded;
}

.skeleton-line:nth-child(odd) {
  @apply w-full;
}

.skeleton-line:nth-child(even) {
  @apply w-4/5;
}

/* 动画效果 */
.skeleton-animated .skeleton-avatar,
.skeleton-animated .skeleton-title,
.skeleton-animated .skeleton-text,
.skeleton-animated .skeleton-line {
  @apply animate-pulse;
}

.skeleton-animated .skeleton-line {
  animation-delay: calc(var(--tw-space-y) * 0.1s);
}
</style>
```

### 表格加载
```vue
<template>
  <div class="table-loading-wrapper">
    <div class="table-loading">
      <div class="table-spinner">
        <i class="i-loading animate-spin text-2xl" />
      </div>
      <p class="table-loading-text">{{ text }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
interface Props {
  text?: string
}

withDefaults(defineProps<Props>(), {
  text: '加载中...',
})
</script>

<style scoped>
.table-loading-wrapper {
  @apply relative;
}

.table-loading {
  @apply absolute inset-0 flex flex-col items-center justify-center bg-white bg-opacity-90;
}

.table-spinner {
  @apply mb-2;
}

.table-loading-text {
  @apply text-sm text-gray-600;
}
</style>
```

## 2. 错误状态组件

### 错误边界
```vue
<!-- components/base/ErrorBoundary.vue -->
<template>
  <div v-if="hasError" class="error-boundary">
    <div class="error-content">
      <div class="error-icon">
        <i class="i-warning-triangle" />
      </div>
      <h3 class="error-title">出现了一些问题</h3>
      <p class="error-message">
        {{ error?.message || '未知错误' }}
      </p>
      <div v-if="error.stack" class="error-details">
        <details>
          <summary>错误详情</summary>
          <pre class="error-stack">{{ error.stack }}</pre>
        </details>
      </div>
      <div class="error-actions">
        <button @click="retry" class="btn btn-primary">
          <i class="i-refresh mr-2" />
          重试
        </button>
        <button @click="report" class="btn btn-secondary">
          <i class="i-bug mr-2" />
          报告问题
        </button>
      </div>
    </div>
  </div>
  <slot v-else />
</template>

<script setup lang="ts">
import { ref, onErrorCaptured } from 'vue'

const hasError = ref(false)
const error = ref<Error | null>(null)

// 捕获错误
onErrorCaptured((err) => {
  hasError.value = true
  error.value = err
  console.error('Error caught by boundary:', err)
})

const retry = () => {
  hasError.value = false
  error.value = null
}

const report = () => {
  // 实现错误报告逻辑
  console.log('Report error:', error.value)
  // 这里可以发送到错误监控系统
}

// 暴露方法
defineExpose({
  hasError,
  error,
})
</script>

<style scoped>
.error-boundary {
  @apply p-8;
}

.error-content {
  @apply max-w-md mx-auto text-center;
}

.error-icon {
  @apply w-16 h-16 bg-red-100 text-red-600 rounded-full flex items-center justify-center mx-auto mb-4;
}

.error-title {
  @apply text-xl font-semibold text-gray-900 mb-2;
}

.error-message {
  @apply text-gray-600 mb-4;
}

.error-details {
  @apply text-left mb-6;
}

.error-stack {
  @apply mt-2 p-4 bg-gray-100 rounded text-xs overflow-auto max-h-40;
}

.error-actions {
  @apply flex gap-3 justify-center;
}
</style>
```

### 错误页面
```vue
<!-- components/base/ErrorPage.vue -->
<template>
  <div class="error-page">
    <div class="error-illustration">
      <i :class="errorIcon" />
    </div>
    <h1 class="error-code">{{ code }}</h1>
    <h2 class="error-title">{{ title }}</h2>
    <p class="error-description">
      {{ description }}
    </p>
    <div class="error-actions">
      <button @click="goHome" class="btn btn-primary">
        <i class="i-home mr-2" />
        返回首页
      </button>
      <button @click="goBack" class="btn btn-secondary">
        <i class="i-arrow-left mr-2" />
        返回上页
      </button>
      <button @click="refresh" class="btn btn-outline">
        <i class="i-refresh mr-2" />
        刷新页面
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'

interface Props {
  code?: number
  title?: string
  description?: string
  icon?: string
}

const router = useRouter()

const props = withDefaults(defineProps<Props>(), {
  code: 404,
  title: '页面未找到',
  description: '抱歉，您访问的页面不存在或已被删除。',
  icon: 'i-page-not-found',
})

const errorIcon = computed(() => {
  const icons: Record<number, string> = {
    400: 'i-alert-circle',
    403: 'i-lock',
    404: 'i-page-not-found',
    500: 'i-exclamation-triangle',
    503: 'i-server-crash',
  }
  return props.icon || icons[props.code] || icons[500]
})

const goHome = () => {
  router.push('/')
}

const goBack = () => {
  router.back()
}

const refresh = () => {
  window.location.reload()
}
</script>

<style scoped>
.error-page {
  @apply min-h-screen flex flex-col items-center justify-center px-4;
}

.error-illustration {
  @apply mb-8;
}

.error-illustration i {
  @apply text-6xl text-gray-400;
}

.error-code {
  @apply text-6xl font-bold text-gray-900 mb-2;
}

.error-title {
  @apply text-2xl font-semibold text-gray-900 mb-4;
}

.error-description {
  @apply text-gray-600 text-center max-w-md mb-8;
}

.error-actions {
  @apply flex gap-4;
}
</style>
```

### 网络错误提示
```vue
<!-- components/base/NetworkError.vue -->
<template>
  <div v-if="show" class="network-error">
    <div class="network-error-content">
      <div class="error-icon">
        <i class="i-wifi-off" />
      </div>
      <h3 class="error-title">{{ title }}</h3>
      <p class="error-message">{{ message }}</p>
      <div class="error-actions">
        <button @click="retry" class="btn btn-primary btn-sm">
          <i class="i-refresh mr-2" />
          重试
        </button>
        <button @click="dismiss" class="btn btn-text btn-sm">
          知道了
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
interface Props {
  show?: boolean
  title?: string
  message?: string
  retry?: () => void
  onDismiss?: () => void
}

withDefaults(defineProps<Props>(), {
  title: '网络连接失败',
  message: '请检查您的网络连接后重试',
})

const emit = defineEmits<{
  retry: []
  dismiss: []
}>()

const retry = () => {
  emit('retry')
  props.retry?.()
}

const dismiss = () => {
  emit('dismiss')
  props.onDismiss?.()
}
</script>

<style scoped>
.network-error {
  @apply fixed bottom-4 left-4 right-4 z-50;
}

.network-error-content {
  @apply bg-white rounded-lg shadow-lg p-4 flex items-center;
}

.error-icon {
  @apply w-10 h-10 bg-red-100 text-red-600 rounded-full flex items-center justify-center mr-3;
}

.error-title {
  @apply font-medium text-gray-900 mr-2;
}

.error-message {
  @apply text-sm text-gray-600 mr-4 flex-1;
}

.error-actions {
  @apply flex gap-2;
}

.btn-sm {
  @apply px-3 py-1.5 text-xs;
}

.btn-text {
  @apply bg-transparent text-gray-600 hover:text-gray-900 hover:bg-gray-100;
}
</style>
```

## 3. 通用状态容器

### 状态容器组件
```vue
<!-- components/base/StateContainer.vue -->
<template>
  <div class="state-container">
    <!-- 加载状态 -->
    <div v-if="loading" class="state-loading">
      <slot name="loading">
        <div class="default-loading">
          <i class="i-loading animate-spin text-2xl" />
          <p class="loading-text">{{ loadingText || '加载中...' }}</p>
        </div>
      </slot>
    </div>

    <!-- 错误状态 -->
    <div v-else-if="error" class="state-error">
      <slot name="error">
        <div class="default-error">
          <div class="error-icon">
            <i class="i-exclamation-triangle text-red-500" />
          </div>
          <div class="error-content">
            <h3 class="error-title">{{ errorTitle || '出错了' }}</h3>
            <p class="error-message">{{ errorMessage || error.message }}</p>
            <div class="error-actions">
              <button @click="retry" class="btn btn-primary btn-sm">
                <i class="i-refresh mr-2" />
                重试
              </button>
              <button v-if="showDismiss" @click="dismiss" class="btn btn-outline btn-sm">
                关闭
              </button>
            </div>
          </div>
        </div>
      </slot>
    </div>

    <!-- 空状态 -->
    <div v-else-if="empty" class="state-empty">
      <slot name="empty">
        <div class="default-empty">
          <div class="empty-icon">
            <i class="i-inbox text-gray-400" />
          </div>
          <h3 class="empty-title">{{ emptyTitle || '暂无数据' }}</h3>
          <p class="empty-message">{{ emptyMessage }}</p>
          <button v-if="showAction" @click="action" class="btn btn-primary">
            <i class="i-plus mr-2" />
            {{ actionText || '创建' }}
          </button>
        </div>
      </slot>
    </div>

    <!-- 正常内容 -->
    <div v-else class="state-content">
      <slot />
    </div>
  </div>
</template>

<script setup lang="ts">
interface Props {
  loading?: boolean
  error?: Error | null
  empty?: boolean
  loadingText?: string
  errorTitle?: string
  errorMessage?: string
  emptyTitle?: string
  emptyMessage?: string
  showDismiss?: boolean
  showAction?: boolean
  actionText?: string
  action?: () => void
  retry?: () => void
  dismiss?: () => void
}

const props = withDefaults(defineProps<Props>(), {
  showDismiss: true,
  showAction: false,
})
</script>

<style scoped>
.state-container {
  @apply min-h-[200px];
}

.state-loading,
.state-error,
.state-empty {
  @apply flex flex-col items-center justify-center py-12;
}

.default-loading i {
  @apply mb-4;
}

.loading-text {
  @apply text-gray-600;
}

.default-error {
  @apply text-center;
}

.error-icon {
  @apply mb-4;
}

.error-title {
  @apply text-lg font-semibold text-gray-900 mb-2;
}

.error-message {
  @apply text-gray-600 mb-4 max-w-md text-center;
}

.error-actions {
  @apply flex gap-2;
}

.default-empty {
  @apply text-center;
}

.empty-icon {
  @apply mb-4;
}

.empty-title {
  @apply text-lg font-semibold text-gray-900 mb-2;
}

.empty-message {
  @apply text-gray-600 mb-4 max-w-md text-center;
}

.state-content {
  @apply w-full;
}
</style>
```

## 4. 使用示例

### 在页面中使用
```vue
<template>
  <div class="user-management">
    <!-- 搜索栏 -->
    <div class="search-bar">
      <input v-model="searchQuery" placeholder="搜索用户..." class="search-input">
      <button @click="handleSearch" class="search-btn">
        <i class="i-search" />
      </button>
    </div>

    <!-- 用户列表 -->
    <StateContainer
      :loading="loading"
      :error="error"
      :empty="users.length === 0 && !loading"
      empty-title="暂无用户数据"
      empty-message="请创建第一个用户"
      action-text="创建用户"
      :action="openCreateModal"
      :retry="fetchUsers"
    >
      <div class="user-list">
        <div v-for="user in users" :key="user.id" class="user-item">
          <img :src="user.avatar" alt="avatar" class="user-avatar">
          <div class="user-info">
            <h4 class="user-name">{{ user.name }}</h4>
            <p class="user-email">{{ user.email }}</p>
          </div>
          <div class="user-actions">
            <button @click="editUser(user)" class="btn-icon">
              <i class="i-edit" />
            </button>
          </div>
        </div>
      </div>
    </StateContainer>

    <!-- 全屏加载 -->
    <Loading
      v-if="submitting"
      :fullscreen="true"
      text="提交中..."
      description="正在保存用户数据，请稍候..."
    />
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import StateContainer from '@/components/base/StateContainer.vue'
import Loading from '@/components/base/Loading.vue'
import { userApi } from '@/api/user'

const searchQuery = ref('')
const loading = ref(false)
const submitting = ref(false)
const error = ref<Error | null>(null)
const users = ref([])

const handleSearch = () => {
  fetchUsers()
}

const fetchUsers = async () => {
  loading.value = true
  error.value = null

  try {
    const response = await userApi.getList({ keyword: searchQuery.value })
    users.value = response.data
  } catch (err) {
    error.value = err
  } finally {
    loading.value = false
  }
}

const openCreateModal = () => {
  // 打开创建用户模态框
}

const editUser = (user: any) => {
  // 编辑用户
}
</script>

<style scoped>
.search-bar {
  @apply flex gap-2 mb-4;
}

.search-input {
  @apply flex-1 px-4 py-2 border border-gray-300 rounded-lg;
}

.search-btn {
  @apply px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700;
}

.user-list {
  @apply space-y-2;
}

.user-item {
  @apply flex items-center p-4 bg-white border border-gray-200 rounded-lg;
}

.user-avatar {
  @apply w-12 h-12 rounded-full object-cover;
}

.user-info {
  @apply flex-1 ml-4;
}

.user-name {
  @apply font-medium text-gray-900;
}

.user-email {
  @apply text-sm text-gray-500;
}

.user-actions {
  @apply flex gap-2;
}

.btn-icon {
  @apply p-2 text-gray-600 hover:text-gray-900 hover:bg-gray-100 rounded;
}
</style>
```

## 5. 最佳实践

### 1. 加载状态
- 提供明确的加载提示
- 不阻塞用户其他操作
- 使用骨架屏提升感知体验

### 2. 错误处理
- 提供友好的错误信息
- 提供重试机制
- 区分不同类型的错误

### 3. 空状态
- 提供清晰的空状态提示
- 提供创建或操作入口
- 引导用户进行下一步

### 4. 状态管理
- 使用统一的容器组件
- 保持状态的一致性
- 合理处理状态转换

违反这些规则的代码将不会被接受！