---
name: frontend-dev-guidelines
description: Vue3 + UnoCSS 前端开发指南。包含组合式API、TypeScript、UnoCSS原子化CSS、Pinia状态管理、Vue Router路由等最佳实践。
triggers:
  keywords:
    - "前端"
    - "Vue3"
    - "组件"
    - "页面"
    - "样式"
    - "UnoCSS"
    - "组合式API"
    - "setup"
  file_patterns:
    - "src/**/*.vue"
    - "src/**/*.ts"
    - "src/**/*.js"
  intent_patterns:
    - "创建.*组件"
    - "编写.*页面"
    - "样式.*设计"
    - "如何.*Vue3"
enforcement_level: block
---

# Vue3 + UnoCSS 前端开发指南

## 目标

建立 Vue3 + UnoCSS 项目的一致性和最佳实践，使用现代化的前端开发模式。

## 何时使用此技能

当处理以下任务时自动激活：
- 创建或修改 Vue 组件
- 构建页面布局
- 编写样式和交互
- 设置路由和状态管理
- 数据请求和处理
- 组件通信和复用

---

## 快速开始

### 新组件开发清单

- [ ] **使用 `<script setup>` 语法**
- [ ] **TypeScript 类型定义**
- [ ] **UnoCSS 原子化类名**
- [ ] **响应式设计**
- [ ] **错误处理**
- [ ] **加载状态**

### 组件模板

```vue
<script setup lang="ts">
// 导入
import { ref, computed, onMounted } from 'vue'

// Props 类型定义
interface Props {
  title: string
  count?: number
  disabled?: boolean
}

// Emits 类型定义
interface Emits {
  update: [value: number]
  submit: [data: FormData]
}

// 定义 props 和 emits
const props = withDefaults(defineProps<Props>(), {
  count: 0,
  disabled: false
})

const emit = defineEmits<Emits>()

// 响应式数据
const count = ref(0)
const loading = ref(false)

// 计算属性
const doubleCount = computed(() => count.value * 2)

// 方法
const increment = () => {
  count.value++
}

// 生命周期
onMounted(() => {
  console.log('Component mounted')
})
</script>

<template>
  <div class="p-4 bg-white rounded-lg shadow">
    <h2 class="text-xl font-bold mb-4">{{ props.title }}</h2>
    <button
      class="px-4 py-2 bg-blue-500 text-white rounded hover:bg-blue-600 disabled:bg-gray-300"
      :disabled="props.disabled || loading"
      @click="increment"
    >
      Count: {{ count }}
    </button>
    <p class="mt-2 text-gray-600">Double: {{ doubleCount }}</p>
  </div>
</template>
```

---

## 核心最佳实践

### 1. Composition API 使用

```vue
<script setup lang="ts">
// ✅ 使用组合式函数
import { useCounter } from '@/composables/useCounter'
import { useFetch } from '@/composables/useFetch'

const { count, increment } = useCounter(10)
const { data, loading, error } = useFetch('/api/users')
</script>
```

### 2. TypeScript 类型定义

```typescript
// 类型定义文件 types/user.ts
export interface User {
  id: number
  name: string
  email: string
  avatar?: string
  createdAt: string
}

export interface ApiResponse<T> {
  data: T
  message: string
  success: boolean
}
```

### 3. UnoCSS 样式规范

```vue
<template>
  <!-- ✅ 使用原子化类名 -->
  <div class="flex items-center justify-between p-4 bg-white rounded-lg shadow-sm">
    <div class="flex items-center space-x-4">
      <img class="w-10 h-10 rounded-full object-cover" :src="user.avatar" />
      <div>
        <h3 class="font-semibold text-gray-900">{{ user.name }}</h3>
        <p class="text-sm text-gray-500">{{ user.email }}</p>
      </div>
    </div>
    <button class="btn-primary">编辑</button>
  </div>
</template>

<style>
/* ✅ 特殊样式使用 scoped */
.special-effect {
  backdrop-filter: blur(8px);
}
</style>
```

### 4. Pinia 状态管理

```typescript
// stores/user.ts
import { defineStore } from 'pinia'
import type { User } from '@/types/user'

export const useUserStore = defineStore('user', {
  state: () => ({
    user: null as User | null,
    loading: false
  }),

  getters: {
    isLoggedIn: (state) => !!state.user
  },

  actions: {
    async login(credentials: LoginCredentials) {
      this.loading = true
      try {
        const response = await api.login(credentials)
        this.user = response.data
      } catch (error) {
        throw error
      } finally {
        this.loading = false
      }
    },

    logout() {
      this.user = null
    }
  }
})
```

### 5. Vue Router 路由

```typescript
// router/index.ts
import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    name: 'Home',
    component: () => import('@/views/Home.vue')
  },
  {
    path: '/users/:id',
    name: 'UserDetail',
    component: () => import('@/views/UserDetail.vue'),
    props: (route) => ({ id: Number(route.params.id) })
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router
```

---

## 常见模式

### 1. 数据请求模式

```vue
<script setup lang="ts">
import { ref, watchEffect } from 'vue'

const props = defineProps<{
  userId: number
}>()

const user = ref<User | null>(null)
const loading = ref(false)
const error = ref<string | null>(null)

const fetchUser = async (id: number) => {
  loading.value = true
  error.value = null

  try {
    user.value = await api.getUser(id)
  } catch (err) {
    error.value = err.message
  } finally {
    loading.value = false
  }
}

// 监听 props 变化
watchEffect(() => {
  if (props.userId) {
    fetchUser(props.userId)
  }
})
</script>
```

### 2. 表单处理

```vue
<script setup lang="ts">
interface FormData {
  name: string
  email: string
  message: string
}

const form = ref<FormData>({
  name: '',
  email: '',
  message: ''
})

const errors = ref<Partial<Record<keyof FormData, string>>>({})

const validateForm = () => {
  errors.value = {}

  if (!form.value.name) {
    errors.value.name = '姓名不能为空'
  }

  if (!form.value.email) {
    errors.value.email = '邮箱不能为空'
  } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.value.email)) {
    errors.value.email = '邮箱格式不正确'
  }

  return Object.keys(errors.value).length === 0
}

const submit = async () => {
  if (!validateForm()) return

  try {
    await api.submitForm(form.value)
    // 成功处理
  } catch (error) {
    // 错误处理
  }
}
</script>
```

---

## 资源文件

更多详细内容请查看 resources 目录：

- [Vue3 + UnoCSS 开发指南](./resources/vue3-unocss-guide.md)
- [Vue3 TypeScript 标准](./resources/vue3-typescript-standards.md)
- [Vue3 组件模式](./resources/vue3-component-patterns.md)
- [Vue3 数据获取](./resources/vue3-data-fetching.md)
- [Vue3 文件组织](./resources/vue3-file-organization.md)
- [Vue3 Composables](./resources/vue3-composables.md)
- [Vue3 最佳实践](./resources/vue3-best-practices.md)
- [UnoCSS 实用配方](./resources/unocss-recipes.md)

---

## 开发工具推荐

- **VSCode 插件**: Volar, TypeScript, UnoCSS
- **浏览器插件**: Vue Devtools
- **代码规范**: ESLint + Prettier
- **类型检查**: TypeScript strict mode
- **样式调试**: UnoCSS inspector

---

## 注意事项

1. **性能考虑**：
   - 使用 `v-memo` 优化复杂列表
   - 合理使用 `computed` 和 `watch`
   - 懒加载路由和组件

2. **可访问性**：
   - 使用语义化 HTML 标签
   - 添加适当的 ARIA 属性
   - 确保键盘导航支持

3. **SEO 优化**：
   - 使用 `useHead` 管理页面 meta
   - 实现服务端渲染（如需要）
   - 优化页面加载性能