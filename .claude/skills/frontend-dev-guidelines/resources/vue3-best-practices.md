# Vue3 最佳实践指南

## 核心原则

- **组合式API优先**：充分利用Vue3的Composition API
- **TypeScript强制**：确保类型安全
- **性能意识**：避免不必要的重渲染和内存泄漏
- **组件设计**：单一职责，高内聚低耦合
- **可维护性**：代码清晰，易于理解和修改

## 1. 组件设计原则

### 单一职责原则
```vue
<!-- ✅ 好的示例：职责单一的用户头像组件 -->
<template>
  <div class="avatar" :class="[sizeClass]">
    <img
      v-if="src"
      :src="src"
      :alt="alt"
      @error="handleError"
    >
    <div v-else class="avatar-placeholder">
      <i :class="placeholderIcon" />
    </div>
  </div>
</template>

<script setup lang="ts">
interface Props {
  src?: string
  alt?: string
  size?: 'xs' | 'sm' | 'md' | 'lg' | 'xl'
  placeholderIcon?: string
}

const props = withDefaults(defineProps<Props>(), {
  size: 'md',
  placeholderIcon: 'i-user',
})

const sizeClass = computed(() => {
  const sizeMap = {
    xs: 'w-6 h-6',
    sm: 'w-8 h-8',
    md: 'w-10 h-10',
    lg: 'w-12 h-12',
    xl: 'w-16 h-16',
  }
  return sizeMap[props.size]
})

const handleError = (e: Event) => {
  const img = e.target as HTMLImageElement
  img.style.display = 'none'
}
</script>

<style scoped>
.avatar {
  @apply rounded-full overflow-hidden bg-gray-100;
}

.avatar-placeholder {
  @apply w-full h-full flex items-center justify-center text-gray-400;
}
</style>
```

### Props 设计
```vue
<script setup lang="ts">
// ✅ 使用接口定义 Props
interface UserInfo {
  id: number
  username: string
  email: string
  avatar?: string
  status: 'active' | 'inactive' | 'banned'
}

interface Props {
  // 基础属性
  user: UserInfo
  // 显示配置
  showEmail?: boolean
  showStatus?: boolean
  // 样式配置
  variant?: 'card' | 'list' | 'compact'
  // 事件回调
  onClick?: (user: UserInfo) => void
}

// ✅ 使用 withDefaults 设置默认值
const props = withDefaults(defineProps<Props>(), {
  showEmail: true,
  showStatus: true,
  variant: 'card',
})

// ✅ 定义 Emits
interface Emits {
  click: [user: UserInfo]
  avatarClick: [user: UserInfo]
}

const emit = defineEmits<Emits>()

// ✅ 计算属性优化
const statusColor = computed(() => {
  const colorMap = {
    active: 'text-green-600 bg-green-100',
    inactive: 'text-gray-600 bg-gray-100',
    banned: 'text-red-600 bg-red-100',
  }
  return colorMap[props.user.status]
})
</script>
```

### 插槽设计
```vue
<!-- ✅ 灵活的卡片组件 -->
<template>
  <div class="card" :class="[variantClass]">
    <!-- 默认插槽 -->
    <slot />

    <!-- 具名插槽 -->
    <div v-if="$slots.header" class="card-header">
      <slot name="header" />
    </div>

    <div v-if="$slots.body" class="card-body">
      <slot name="body" />
    </div>

    <div v-if="$slots.footer" class="card-footer">
      <slot name="footer" />
    </div>

    <!-- 作用域插槽 -->
    <div v-if="$slots.actions" class="card-actions">
      <slot name="actions" :item="item" :actions="availableActions" />
    </div>
  </div>
</template>

<script setup lang="ts">
interface Props {
  variant?: 'default' | 'bordered' | 'shadow'
  item?: any
}

const props = withDefaults(defineProps<Props>(), {
  variant: 'default',
})

const variantClass = computed(() => {
  const variantMap = {
    default: '',
    bordered: 'border border-gray-200',
    shadow: 'shadow-md',
  }
  return variantMap[props.variant]
})

const availableActions = computed(() => {
  // 根据当前项目返回可用操作
  return []
})
</script>
```

## 2. 响应式数据最佳实践

### ref vs reactive
```typescript
// ✅ 基础类型使用 ref
const count = ref(0)
const message = ref('')
const loading = ref(false)

// ✅ 对象使用 reactive
const user = reactive({
  id: 1,
  name: 'John',
  profile: {
    email: 'john@example.com',
    avatar: '',
  },
})

// ✅ 复杂数据结构使用 ref + reactive
const users = ref<User[]>([])
const formData = ref({
  username: '',
  password: '',
})

// ✅ 避免解构 reactive
// ❌ 错误
const { name } = user
name = 'New Name' // 不会触发响应式更新

// ✅ 正确
const userName = computed(() => user.name)

// ✅ 使用 toRefs 解构（需要保持响应式时）
const { id, name, profile } = toRefs(user)
```

### 计算属性优化
```typescript
// ✅ 简单计算属性
const fullName = computed(() => {
  return `${user.firstName} ${user.lastName}`
})

// ✅ 带缓存的计算属性
const expensiveValue = computed(() => {
  // 只有 dependencies 变化时才会重新计算
  return someExpensiveCalculation(props.data)
})

// ✅ 可写的计算属性
const searchQuery = ref('')
const filteredItems = computed({
  get() {
    return items.value.filter(item =>
      item.name.toLowerCase().includes(searchQuery.value.toLowerCase())
    )
  },
  set(value) {
    // 可以实现双向绑定逻辑
    searchQuery.value = ''
    items.value = value
  }
})

// ✅ 计算属性中使用 watchEffect
const processedData = computed(() => {
  const result = []

  // 使用 watchEffect 处理副作用
  watchEffect(() => {
    if (props.data.length > 100) {
      console.warn('数据量过大，可能影响性能')
    }
  })

  // 处理数据
  for (const item of props.data) {
    result.push(processItem(item))
  }

  return result
})
```

### watch 使用技巧
```typescript
// ✅ 基础监听
watch(
  () => props.userId,
  (newId, oldId) => {
    fetchUserData(newId)
  }
)

// ✅ 监听多个源
watch(
  [searchQuery, category],
  ([query, cat], [oldQuery, oldCat]) => {
    fetchData({ query, category: cat })
  }
)

// ✅ 深度监听
watch(
  formData,
  (newForm) => {
    validateForm(newForm)
  },
  { deep: true }
)

// ✅ 立即执行
watch(
  route,
  (newRoute) => {
    updatePageTitle(newRoute)
  },
  { immediate: true }
)

// ✅ 使用 flush 控制执行时机
watch(
  source,
  callback,
  { flush: 'post' } // 在 DOM 更新后执行
)

// ✅ 监听对象属性
watch(
  () => user.profile.email,
  (newEmail) => {
    validateEmail(newEmail)
  }
)

// ✅ 使用 watchEffect 进行依赖追踪
watchEffect(() => {
  // 自动追踪响应式依赖
  if (user.isLoggedIn) {
    loadUserData()
  }
})

// ✅ 停止监听
const stopWatch = watch(
  source,
  callback
)

// 在组件卸载时停止
onUnmounted(() => {
  stopWatch()
})
```

## 3. 生命周期管理

### 组合式API生命周期
```typescript
// ✅ 生命周期钩子使用
import {
  onMounted,
  onBeforeMount,
  onBeforeUpdate,
  onUpdated,
  onBeforeUnmount,
  onUnmounted,
  onErrorCaptured,
  onActivated,
  onDeactivated
} from 'vue'

// 组件挂载前
onBeforeMount(() => {
  console.log('组件即将挂载')
})

// 组件挂载后
onMounted(() => {
  // 初始化数据
  fetchData()

  // 添加事件监听
  window.addEventListener('resize', handleResize)

  // 启动定时器
  timer = setInterval(updateTime, 1000)
})

// 组件更新前
onBeforeUpdate(() => {
  console.log('组件即将更新')
})

// 组件更新后
onUpdated(() => {
  console.log('组件已更新')
})

// 组件卸载前
onBeforeUnmount(() => {
  console.log('组件即将卸载')
})

// 组件卸载后（清理工作）
onUnmounted(() => {
  // 移除事件监听
  window.removeEventListener('resize', handleResize)

  // 清除定时器
  if (timer) {
    clearInterval(timer)
  }

  // 取消请求
  if (abortController) {
    abortController.abort()
  }
})

// 错误捕获
onErrorCaptured((error, instance, info) => {
  console.error('组件错误:', error)
  console.error('错误信息:', info)

  // 可以返回 false 阻止错误继续向上传播
  return false
})

// keep-alive 缓存激活
onActivated(() => {
  console.log('组件被激活')
  refreshData()
})

// keep-alive 缓存停用
onDeactivated(() => {
  console.log('组件被停用')
  pauseTimer()
})
```

### 异步组件
```vue
<script setup lang="ts">
// ✅ 异步加载组件
import { defineAsyncComponent } from 'vue'

// 基础异步组件
const AsyncComponent = defineAsyncComponent(() =>
  import('./AsyncComponent.vue')
)

// 带选项的异步组件
const AsyncComponentWithOptions = defineAsyncComponent({
  loader: () => import('./AsyncComponent.vue'),
  loadingComponent: LoadingSpinner,
  errorComponent: ErrorMessage,
  delay: 200,
  timeout: 3000,
})

// 使用 Suspense 处理异步组件
</script>

<template>
  <!-- 基础使用 -->
  <AsyncComponent />

  <!-- 配置选项 -->
  <AsyncComponentWithOptions />

  <!-- 使用 Suspense -->
  <Suspense>
    <template #default>
      <AsyncComponent />
    </template>
    <template #fallback>
      <div class="flex justify-center p-8">
        <i class="i-loading animate-spin text-2xl" />
      </div>
    </template>
  </Suspense>
</template>
```

## 4. 性能优化技巧

### 组件懒加载
```typescript
// ✅ 路由懒加载
const routes = [
  {
    path: '/user',
    component: () => import('@/views/user/index.vue'),
    children: [
      {
        path: 'profile',
        component: () => import('@/views/user/Profile.vue'),
      },
    ],
  },
]

// ✅ 异步组件
const HeavyComponent = defineAsyncComponent({
  loader: () => import('./HeavyComponent.vue'),
  loadingComponent: LoadingSpinner,
  delay: 200,
})

// ✅ 条件渲染优化
<template>
  <!-- 使用 v-show 频繁切换 -->
  <div v-show="isVisible" class="expensive-component">
    复杂组件
  </div>

  <!-- 使用 v-if 销毁重建 -->
  <div v-if="shouldShow" class="expensive-component">
    复杂组件
  </div>
</template>
```

### 虚拟滚动
```vue
<template>
  <!-- 大列表使用虚拟滚动 -->
  <VirtualList
    :items="items"
    :item-height="50"
    :container-height="400"
    #default="{ item, index }"
  >
    <div class="flex items-center p-2 border-b">
      <span>{{ index + 1 }}</span>
      <span class="ml-4">{{ item.name }}</span>
    </div>
  </VirtualList>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'

const items = ref(Array.from({ length: 10000 }, (_, i) => ({
  id: i,
  name: `Item ${i + 1}`,
})))

// 使用 IntersectionObserver 实现虚拟滚动
const { visibleItems, containerProps } = useVirtualList({
  items,
  itemHeight: 50,
  containerHeight: 400,
})
</script>
```

### 防抖和节流
```typescript
// ✅ 使用防抖优化搜索
import { debounce } from 'lodash-es'

const handleSearch = debounce((query: string) => {
  fetchSearchResults(query)
}, 300)

// ✅ 使用 useDebounce composable
const debouncedQuery = useDebounce(searchQuery, 300)

watch(debouncedQuery, (newQuery) => {
  fetchSearchResults(newQuery)
})

// ✅ 使用节流优化滚动事件
import { throttle } from 'lodash-es'

const handleScroll = throttle((e: Event) => {
  updateScrollPosition(e)
}, 100)

onMounted(() => {
  window.addEventListener('scroll', handleScroll)
})
```

### 计算属性缓存
```typescript
// ✅ 避免在模板中使用复杂表达式
<template>
  <!-- ❌ 错误 -->
  <div>
    {{ items.map(item => item.name).filter(name => name.startsWith('A')).join(', ') }}
  </div>

  <!-- ✅ 正确 -->
  <div>
    {{ filteredNames }}
  </div>
</template>

<script setup lang="ts">
const filteredNames = computed(() => {
  return items.value
    .map(item => item.name)
    .filter(name => name.startsWith('A'))
    .join(', ')
})
</script>
```

### 避免不必要的响应式
```typescript
// ✅ 使用 markRaw 标记不需要响应式的对象
import { markRaw } from 'vue'

const staticConfig = markRaw({
  api: 'https://api.example.com',
  timeout: 5000,
})

// ✅ 使用 shallowRef 减少深层响应式
const shallowData = shallowRef({
  // 只有第一层是响应式的
  level1: {
    level2: {
      level3: 'value'
    }
  }
})

// ✅ 使用 readonly 防止意外修改
const readonlyData = readonly(immutableData)
```

## 5. 状态管理

### Pinia 最佳实践
```typescript
// stores/user.ts
export const useUserStore = defineStore('user', () => {
  // State
  const user = ref<User | null>(null)
  const token = ref('')
  const permissions = ref<string[]>([])

  // Getters
  const isLoggedIn = computed(() => !!token.value)
  const hasPermission = computed(() => (permission: string) => {
    return permissions.value.includes(permission)
  })

  // Actions
  const login = async (credentials: LoginCredentials) => {
    try {
      const res = await authApi.login(credentials)
      token.value = res.token
      user.value = res.user
      permissions.value = res.permissions
      return true
    } catch (error) {
      console.error('Login failed:', error)
      return false
    }
  }

  const logout = () => {
    token.value = ''
    user.value = null
    permissions.value = []
  }

  // Actions 中的异步操作
  const fetchUser = async (id: number) => {
    try {
      const res = await userApi.get(id)
      user.value = res.data
    } catch (error) {
      console.error('Fetch user failed:', error)
    }
  }

  return {
    // State
    user: readonly(user),
    token: readonly(token),
    permissions: readonly(permissions),

    // Getters
    isLoggedIn,
    hasPermission,

    // Actions
    login,
    logout,
    fetchUser,
  }
})
```

### 组合式 Store
```typescript
// composables/useAuth.ts
export function useAuth() {
  const userStore = useUserStore()

  // 组合多个 store
  const settingsStore = useSettingsStore()

  // 派生状态
  const displayName = computed(() =>
    userStore.user?.nickname || userStore.user?.username
  )

  // 混合状态
  const theme = computed(() =>
    settingsStore.theme === 'auto'
      ? (window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light')
      : settingsStore.theme
  )

  // 混合操作
  const loginWithTheme = async (credentials: LoginCredentials) => {
    const success = await userStore.login(credentials)
    if (success && theme.value) {
      document.documentElement.classList.toggle('dark', theme.value === 'dark')
    }
    return success
  }

  return {
    // Store 状态
    user: computed(() => userStore.user),
    token: computed(() => userStore.token),

    // 派生状态
    displayName,
    theme,

    // 混合操作
    loginWithTheme,

    // Store 操作
    logout: userStore.logout,
  }
}
```

## 6. 错误处理

### 错误边界
```vue
<!-- ErrorBoundary.vue -->
<template>
  <slot v-if="!hasError" />
  <div v-else class="error-boundary">
    <h2>出现了一些问题</h2>
    <p>{{ error?.message }}</p>
    <button @click="retry">重试</button>
  </div>
</template>

<script setup lang="ts">
import { ref, onErrorCaptured } from 'vue'

const hasError = ref(false)
const error = ref<Error | null>(null)

const retry = () => {
  hasError.value = false
  error.value = null
}

onErrorCaptured((err) => {
  hasError.value = true
  error.value = err
  console.error('Error caught by boundary:', err)
  return false
})
</script>
```

### 异步错误处理
```typescript
// ✅ 使用 try-catch
const fetchUserData = async () => {
  loading.value = true
  error.value = null

  try {
    const data = await api.fetchUser(userId.value)
    userData.value = data
  } catch (err) {
    error.value = err as Error
    console.error('Failed to fetch user:', err)
  } finally {
    loading.value = false
  }
}

// ✅ 使用 async/await 包装器
const safeAsync = async <T>(
  asyncFn: () => Promise<T>,
  errorFn?: (error: Error) => void
): Promise<[T | null, Error | null]> => {
  try {
    const result = await asyncFn()
    return [result, null]
  } catch (error) {
    const err = error as Error
    errorFn?.(err)
    return [null, err]
  }
}

// 使用
const [user, error] = await safeAsync(
  () => api.fetchUser(userId.value),
  (err) => showErrorToast(err.message)
)
```

## 7. 测试策略

### 单元测试
```typescript
// UserCard.spec.ts
import { mount } from '@vue/test-utils'
import { describe, it, expect } from 'vitest'
import UserCard from './UserCard.vue'

describe('UserCard', () => {
  const mockUser = {
    id: 1,
    username: 'testuser',
    email: 'test@example.com',
    status: 'active' as const,
  }

  it('renders user information correctly', () => {
    const wrapper = mount(UserCard, {
      props: {
        user: mockUser,
        showEmail: true,
      },
    })

    expect(wrapper.text()).toContain('testuser')
    expect(wrapper.text()).toContain('test@example.com')
  })

  it('emits click event when clicked', async () => {
    const wrapper = mount(UserCard, {
      props: { user: mockUser },
    })

    await wrapper.trigger('click')
    expect(wrapper.emitted('click')).toBeTruthy()
    expect(wrapper.emitted('click')[0]).toEqual([mockUser])
  })
})
```

### 组件测试
```typescript
// 测试组合式函数
import { describe, it, expect } from 'vitest'
import { useCounter } from './useCounter'

describe('useCounter', () => {
  it('initializes with default value', () => {
    const { count } = useCounter()
    expect(count.value).toBe(0)
  })

  it('initializes with custom value', () => {
    const { count } = useCounter(10)
    expect(count.value).toBe(10)
  })

  it('increments count', () => {
    const { count, increment } = useCounter()
    increment()
    expect(count.value).toBe(1)
  })

  it('decrements count', () => {
    const { count, decrement } = useCounter(5)
    decrement()
    expect(count.value).toBe(4)
  })
})
```

## 8. 最佳实践总结

### 1. 组件设计
- 保持组件小而专注
- 使用明确的 Props 和 Emits
- 合理使用插槽
- 避免过度嵌套

### 2. 性能优化
- 懒加载路由和组件
- 使用虚拟滚动处理大列表
- 合理使用 computed 和 watch
- 避免不必要的响应式

### 3. 代码组织
- 使用 Composables 复用逻辑
- 合理拆分大型组件
- 保持代码可读性
- 添加适当的注释

### 4. 类型安全
- 充分利用 TypeScript
- 定义清晰的接口
- 使用类型守卫
- 避免使用 any

### 5. 错误处理
- 实现错误边界
- 优雅处理异步错误
- 提供友好的错误提示
- 记录错误日志

违反这些规则的代码将不会被接受！