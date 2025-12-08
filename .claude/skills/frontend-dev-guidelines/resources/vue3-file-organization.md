# Vue3 文件组织规范

## 核心原则

- **分层清晰**：按功能模块组织
- **命名规范**：统一且有意义的命名
- **文件拆分**：避免过大文件
- **易于维护**：清晰的目录结构
- **可扩展性**：便于功能扩展

## 1. 项目目录结构

```
src/
├── api/                    # API 接口
│   ├── modules/           # API 模块
│   │   ├── user.ts        # 用户相关接口
│   │   ├── auth.ts        # 认证相关接口
│   │   └── system.ts      # 系统相关接口
│   ├── request.ts         # 请求封装
│   └── index.ts           # 统一导出
│
├── assets/                # 静态资源
│   ├── images/           # 图片
│   ├── icons/            # 图标
│   └── fonts/            # 字体
│
├── components/            # 组件
│   ├── base/             # 基础组件
│   │   ├── Button.vue
│   │   ├── Input.vue
│   │   ├── Modal.vue
│   │   └── index.ts
│   ├── business/         # 业务组件
│   │   ├── UserCard.vue
│   │   ├── DataList.vue
│   │   └── SearchForm.vue
│   └── layout/           # 布局组件
│       ├── Header.vue
│       ├── Sidebar.vue
│       └── Footer.vue
│
├── composables/          # 组合式函数
│   ├── useRequest.ts     # 请求处理
│   ├── useTable.ts       # 表格处理
│   ├── useForm.ts        # 表单处理
│   └── index.ts
│
├── config/               # 配置文件
│   ├── env.ts            # 环境配置
│   ├── constants.ts      # 常量定义
│   └── index.ts
│
├── directives/           # 自定义指令
│   ├── permission.ts     # 权限指令
│   ├── loading.ts        # 加载指令
│   └── index.ts
│
├── hooks/                # Vue3 Hooks（废弃，使用 composables）
│
├── layouts/              # 页面布局
│   ├── Default.vue       # 默认布局
│   ├── Auth.vue          # 认证布局
│   └── Blank.vue         # 空白布局
│
├── plugins/              # 插件
│   ├── axios.ts          # Axios 插件
│   ├── element-plus.ts   # Element Plus 插件
│   └── index.ts
│
├── router/               # 路由
│   ├── modules/          # 路由模块
│   │   ├── user.ts       # 用户路由
│   │   ├── system.ts     # 系统路由
│   │   └── index.ts
│   ├── guards.ts         # 路由守卫
│   └── index.ts
│
├── stores/               # Pinia 状态管理
│   ├── user.ts           # 用户状态
│   ├── app.ts            # 应用状态
│   ├── modules/          # 状态模块
│   └── index.ts
│
├── styles/               # 样式文件
│   ├── index.scss        # 主样式
│   ├── variables.scss    # 变量定义
│   ├── mixins.scss       # 混入
│   └── reset.scss        # 重置样式
│
├── types/                # TypeScript 类型
│   ├── api.ts            # API 类型
│   ├── components.ts     # 组件类型
│   ├── global.d.ts       # 全局类型
│   ├── user.ts           # 用户类型
│   └── index.ts
│
├── utils/                # 工具函数
│   ├── request.ts        # 请求工具
│   ├── storage.ts        # 存储工具
│   ├── auth.ts           # 认证工具
│   ├── format.ts         # 格式化工具
│   └── index.ts
│
├── views/                # 页面视图
│   ├── home/             # 首页
│   │   ├── index.vue
│   │   └── components/    # 页面组件
│   ├── user/             # 用户模块
│   │   ├── index.vue     # 列表页
│   │   ├── detail.vue    # 详情页
│   │   └── create.vue    # 创建页
│   └── [module]/         # 其他模块
│
└── main.ts               # 入口文件
```

## 2. 命名规范

### 文件命名
```typescript
// 组件文件：PascalCase
Button.vue
UserCard.vue
DataTable.vue

// 组合式函数：use + PascalCase
useRequest.ts
useTable.ts
useForm.ts

// 工具函数：camelCase
formatDate.ts
validateForm.ts
storage.ts

// 类型文件：camelCase
user.ts
api.ts
components.ts

// 常量文件：UPPER_SNAKE_CASE
CONSTANTS.ts
API_ENDPOINTS.ts
ERROR_CODES.ts

// 配置文件：camelCase
env.ts
router.ts
store.ts
```

### 组件命名
```vue
<!-- 组件文件名 -->
UserList.vue

<!-- 组件内部 name -->
<script>
export default {
  name: 'UserList' // 必须与文件名一致
}
</script>

<!-- 使用组件 -->
<template>
  <UserList /> <!-- PascalCase -->
</template>
```

### 变量命名
```typescript
// 常量：UPPER_SNAKE_CASE
const API_BASE_URL = 'https://api.example.com'
const MAX_RETRY_COUNT = 3

// 变量：camelCase
const userName = 'john'
const isLoading = false

// 函数：camelCase
const getUserInfo = () => {}
const handleSubmit = () => {}

// 类：PascalCase
class UserService {}
class HttpError {}

// 接口：PascalCase
interface UserData {}
interface ApiResponse {}

// 类型别名：PascalCase
type Status = 'active' | 'inactive'
type EventHandler = (event: Event) => void

// 枚举：PascalCase
enum UserStatus {
  Active = 'active',
  Inactive = 'inactive'
}
```

## 3. 导入导出规范

### 统一导出
```typescript
// api/index.ts
export { userApi } from './modules/user'
export { authApi } from './modules/auth'
export { systemApi } from './modules/system'

// 默认导出（推荐命名导出）
export default {
  user: userApi,
  auth: authApi,
  system: systemApi,
}

// utils/index.ts
export * from './request'
export * from './storage'
export * from './format'
export * from './auth'

// composables/index.ts
export { useRequest } from './useRequest'
export { useTable } from './useTable'
export { useForm } from './useForm'
```

### 导入顺序
```typescript
// 1. Vue 相关
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useStore } from 'pinia'

// 2. 第三方库
import axios from 'axios'
import { ElMessage } from 'element-plus'

// 3. 项目内部模块
import { userApi } from '@/api'
import { User } from '@/types'
import { formatDate } from '@/utils'
import { useRequest } from '@/composables'

// 4. 相对路径导入
import { validateEmail } from './utils'
import { UserCard } from './components'
```

### 动态导入
```typescript
// 路由懒加载
const routes = [
  {
    path: '/user',
    component: () => import('@/views/user/index.vue'),
  },
]

// 组件懒加载
const HeavyComponent = defineAsyncComponent(() => import('./HeavyComponent.vue'))

// 条件导入
const loadModule = async () => {
  if (process.env.NODE_ENV === 'development') {
    const { devTools } = await import('./dev-tools')
    devTools.init()
  }
}
```

## 4. 组件组织

### 单文件组件结构
```vue
<template>
  <!-- 模板 -->
</template>

<script setup lang="ts">
// 1. 导入
import { ref, computed, onMounted } from 'vue'
import type { User } from '@/types'
import { userApi } from '@/api'

// 2. Props 定义
interface Props {
  userId: number
  showDetails?: boolean
}
const props = withDefaults(defineProps<Props>(), {
  showDetails: true,
})

// 3. Emits 定义
interface Emits {
  update: [user: User]
  delete: [id: number]
}
const emit = defineEmits<Emits>()

// 4. 响应式数据
const user = ref<User | null>(null)
const loading = ref(false)

// 5. 计算属性
const fullName = computed(() => {
  return user.value ? `${user.value.firstName} ${user.value.lastName}` : ''
})

// 6. 方法
const loadUser = async () => {
  loading.value = true
  try {
    user.value = await userApi.getDetail(props.userId)
  } finally {
    loading.value = false
  }
}

const handleDelete = () => {
  emit('delete', props.userId)
}

// 7. 生命周期
onMounted(() => {
  loadUser()
})

// 8. 暴露
defineExpose({
  user,
  refresh: loadUser,
})
</script>

<style scoped>
/* 样式 */
</style>
```

### 组件拆分
```vue
<!-- UserList.vue 主组件 -->
<template>
  <div class="user-list">
    <!-- 搜索区域 -->
    <SearchForm @search="handleSearch" />

    <!-- 操作区域 -->
    <ActionToolbar
      :selected="selectedUsers"
      @refresh="loadUsers"
    />

    <!-- 表格区域 -->
    <UserTable
      :users="users"
      :loading="loading"
      @selection-change="handleSelectionChange"
    />

    <!-- 分页区域 -->
    <Pagination
      v-model:page="pagination.page"
      v-model:page-size="pagination.size"
      :total="pagination.total"
      @change="handlePageChange"
    />
  </div>
</template>

<script setup lang="ts">
// 导入子组件
import SearchForm from './components/SearchForm.vue'
import ActionToolbar from './components/ActionToolbar.vue'
import UserTable from './components/UserTable.vue'
import Pagination from './components/Pagination.vue'

// 其他逻辑...
</script>
```

## 5. 类型定义组织

### 类型文件拆分
```typescript
// types/user.ts
export interface User {
  id: number
  username: string
  email: string
  status: UserStatus
  createdAt: string
}

export interface UserCreateParams {
  username: string
  email: string
  password: string
}

export interface UserUpdateParams {
  username?: string
  email?: string
}

export enum UserStatus {
  Active = 'active',
  Inactive = 'inactive',
  Banned = 'banned',
}

// types/components.ts
export interface BaseProps {
  id?: string
  class?: string
  style?: string | Record<string, any>
}

export interface ButtonProps extends BaseProps {
  type?: 'primary' | 'secondary'
  size?: 'small' | 'medium' | 'large'
  disabled?: boolean
}

export type ButtonSize = 'small' | 'medium' | 'large'

// types/api.ts
export interface ApiResponse<T = any> {
  code: number
  msg?: string
  data: T
}

export interface PageResponse<T> {
  list: T[]
  total: number
  page: number
  size: number
}
```

### 全局类型声明
```typescript
// types/global.d.ts
declare global {
  interface Window {
    // 扩展 window 对象
    __APP_CONFIG__: AppConfig
  }

  // 全局组件类型
  interface ComponentCustomProperties {
    // 添加全局组件类型
    $t: (key: string) => string
  }

  // 全局指令类型
  interface ComponentCustom directives {
    // 添加全局指令类型
    permission: any
  }
}

export {}
```

## 6. 工具函数组织

### 模块化组织
```typescript
// utils/request.ts - 请求相关
export const http = { ... }

// utils/storage.ts - 存储相关
export const storage = { ... }

// utils/auth.ts - 认证相关
export const auth = { ... }

// utils/format.ts - 格式化相关
export const format = { ... }

// utils/validate.ts - 验证相关
export const validate = { ... }

// utils/index.ts - 统一导出
export { http } from './request'
export { storage } from './storage'
export { auth } from './auth'
export { format } from './format'
export { validate } from './validate'
```

### 按功能组织
```typescript
// utils/user.ts - 用户相关工具
export const userUtils = {
  formatName(user) { ... },
  getAvatarUrl(user) { ... },
  hasPermission(user, permission) { ... },
}

// utils/date.ts - 日期相关工具
export const dateUtils = {
  format(date, format) { ... },
  isValid(date) { ... },
  addDays(date, days) { ... },
}
```

## 7. 最佳实践

### 1. 文件大小控制
- 单个文件不超过 300 行
- 组件超过 200 行考虑拆分
- 工具函数按模块组织
- 类型定义合理拆分

### 2. 依赖管理
- 避免循环依赖
- 清晰的依赖关系
- 合理使用懒加载
- 减少不必要的导入

### 3. 代码复用
- 提取公共组件
- 使用 composables
- 创建工具函数
- 定义通用类型

### 4. 维护性
- 清晰的目录结构
- 统一的命名规范
- 完善的注释文档
- 合理的版本控制

违反这些规则的代码将不会被接受！