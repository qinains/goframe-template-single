# Vue3 TypeScript 标准

## 核心原则

- **严格模式**：启用所有严格类型检查
- **禁止 any**：不允许使用 `any` 类型
- **明确空值**：明确处理 `null` 和 `undefined`
- **类型安全**：确保类型安全，避免运行时错误

## 1. TypeScript 配置

### tsconfig.json
```json
{
  "compilerOptions": {
    // 严格模式
    "strict": true,
    "noImplicitAny": true,
    "strictNullChecks": true,
    "strictFunctionTypes": true,
    "strictPropertyInitialization": true,
    "noImplicitReturns": true,
    "noFallthroughCasesInSwitch": true,
    "noUncheckedIndexedAccess": true,

    // 基础配置
    "target": "ES2020",
    "lib": ["ES2020", "DOM", "DOM.Iterable"],
    "module": "ESNext",
    "skipLibCheck": true,
    "esModuleInterop": true,
    "allowSyntheticDefaultImports": true,
    "forceConsistentCasingInFileNames": true,
    "moduleResolution": "node",
    "resolveJsonModule": true,
    "isolatedModules": true,
    "noEmit": true,
    "jsx": "preserve",

    // 路径映射
    "baseUrl": ".",
    "paths": {
      "@/*": ["src/*"],
      "@/components/*": ["src/components/*"],
      "@/composables/*": ["src/composables/*"],
      "@/stores/*": ["src/stores/*"],
      "@/utils/*": ["src/utils/*"],
      "@/types/*": ["src/types/*"]
    },

    // Vue 支持
    "types": ["vite/client", "vitest/globals"],
    "allowJs": false
  },
  "include": [
    "src/**/*.ts",
    "src/**/*.d.ts",
    "src/**/*.tsx",
    "src/**/*.vue",
    "vite.config.ts",
    "vitest.config.ts"
  ],
  "exclude": ["node_modules", "dist"]
}
```

### 环境声明
```typescript
// src/env.d.ts
/// <reference types="vite/client" />

declare module '*.vue' {
  import type { DefineComponent } from 'vue'
  const component: DefineComponent<{}, {}, any>
  export default component
}

// 扩展环境类型
declare global {
  interface Window {
    // 添加自定义属性
    __APP_CONFIG__: App.Config
  }
}

export {}
```

## 2. 类型定义

### 基础类型
```typescript
// src/types/common.ts

// 通用响应类型
export interface ApiResponse<T = any> {
  code: number
  msg?: string
  data: T
}

// 分页响应
export interface PageResponse<T> {
  list: T[]
  total: number
  page: number
  size: number
}

// ID 类型
export type ID = string | number

// 状态类型
export type Status = 'active' | 'inactive' | 'pending' | 'disabled'

// 性别类型
export type Gender = 'male' | 'female' | 'other'

// 日期类型
export type DateString = string // YYYY-MM-DD
export type DateTimeString = string // YYYY-MM-DD HH:mm:ss

// 颜色类型
export type Color = string

// 尺寸类型
export type Size = 'xs' | 'sm' | 'md' | 'lg' | 'xl'

// 对齐类型
export type Align = 'left' | 'center' | 'right'
export type VerticalAlign = 'top' | 'middle' | 'bottom'

// 主题类型
export type Theme = 'light' | 'dark' | 'auto'

// 语言类型
export type Language = 'zh-CN' | 'en-US' | 'ja-JP'

// 排序类型
export type SortOrder = 'asc' | 'desc'

// 键值对类型
export type KeyValuePair<T = any> = Record<string, T>

// 选择器类型
export type SelectOption<T = any> = {
  label: string
  value: T
  disabled?: boolean
  children?: SelectOption<T>[]
}

// 树形节点类型
export type TreeNode<T = any> = {
  key: string | number
  title: string
  data?: T
  children?: TreeNode<T>[]
  expanded?: boolean
  selected?: boolean
  disabled?: boolean
}
```

### 组件 Props 类型
```typescript
// src/types/components.ts
export interface BaseProps {
  // 基础属性
  id?: string
  class?: string
  style?: string | Record<string, any>
}

// 按钮组件
export interface ButtonProps extends BaseProps {
  type?: 'primary' | 'secondary' | 'danger' | 'ghost' | 'link'
  size?: Size
  disabled?: boolean
  loading?: boolean
  icon?: string
  block?: boolean
  round?: boolean
  circle?: boolean
}

// 输入框组件
export interface InputProps extends BaseProps {
  type?: 'text' | 'password' | 'email' | 'number' | 'tel'
  value?: string | number
  placeholder?: string
  disabled?: boolean
  readonly?: boolean
  clearable?: boolean
  showPassword?: boolean
  maxlength?: number
  size?: Size
}

// 表格列配置
export interface TableColumn<T = any> {
  key: string
  title: string
  width?: number | string
  align?: Align
  sortable?: boolean
  filterable?: boolean
  resizable?: boolean
  fixed?: 'left' | 'right'
  formatter?: (value: any, row: T) => string
  render?: (h: any, { row, column, value, index }: any) => any
}

// 树形组件
export interface TreeProps extends BaseProps {
  data: TreeNode[]
  checkable?: boolean
  draggable?: boolean
  expandOnClickNode?: boolean
  defaultExpandedKeys?: (string | number)[]
  defaultCheckedKeys?: (string | number)[]
  nodeKey?: string
  props?: {
    children?: string
    label?: string
    disabled?: string
  }
}
```

### 业务类型
```typescript
// src/types/user.ts
export interface User {
  id: ID
  username: string
  email: string
  nickname?: string
  avatar?: string
  phone?: string
  gender?: Gender
  birthday?: DateString
  status: Status
  roles: string[]
  permissions: string[]
  createdAt: DateTimeString
  updatedAt: DateTimeString
}

export interface UserCreateParams {
  username: string
  email: string
  password: string
  nickname?: string
  phone?: string
  gender?: Gender
  roles?: string[]
}

export interface UserUpdateParams {
  nickname?: string
  phone?: string
  gender?: Gender
  avatar?: string
  roles?: string[]
}

export interface UserListParams {
  page?: number
  size?: number
  status?: Status
  keyword?: string
  startDate?: DateString
  endDate?: DateString
}
```

## 3. 类型工具

### 实用类型
```typescript
// src/types/utils.ts
import type { Component, VNode } from 'vue'

// 部分必需
export type PartialRequired<T, K extends keyof T> = Required<Pick<T, K>> & Partial<Omit<T, K>>

// 必需但可空
export type Nullable<T> = T | null

// 必需但可为空
export type OptionalNullable<T, K extends keyof T> = Omit<T, K> & {
  [P in K]: T[P] | null | undefined
}

// 深度部分
export type DeepPartial<T> = {
  [P in keyof T]?: T[P] extends object ? DeepPartial<T[P]> : T[P]
}

// 提取属性类型
export type ExtractPropType<T> = T extends Component<infer P> ? P : never

// 提取返回类型
export type ExtractReturnType<T> = T extends (...args: any[]) => infer R ? R : never

// 异步返回类型
export type AsyncReturnType<T> = T extends (...args: any[]) => Promise<infer R> ? R : never

// 组件 Emits 类型
export type EmitsToProps<T> = T extends (event: infer E, ...args: any[]) => void
  ? E extends string
    ? { [K in E]: (...args: Parameters<T>) => void }
    : never
  : never

// VNode 类型
export type VNodeArray = VNode[]

// 枚举转联合类型
export type EnumToUnion<T> = T[keyof T]

// 元组转联合类型
export type TupleToUnion<T> = T extends (infer U)[] ? U : never

// 条件类型
export type If<C extends boolean, T, F> = C extends true ? T : F
```

### 类型守卫
```typescript
// src/types/guards.ts
import type { User } from './user'

// 类型谓词
export function isString(value: unknown): value is string {
  return typeof value === 'string'
}

export function isNumber(value: unknown): value is number {
  return typeof value === 'number' && !isNaN(value)
}

export function isBoolean(value: unknown): value is boolean {
  return typeof value === 'boolean'
}

export function isObject(value: unknown): value is Record<string, any> {
  return value !== null && typeof value === 'object' && !Array.isArray(value)
}

export function isArray<T = any>(value: unknown): value is T[] {
  return Array.isArray(value)
}

export function isFunction(value: unknown): value is Function {
  return typeof value === 'function'
}

export function isDate(value: unknown): value is Date {
  return value instanceof Date && !isNaN(value.getTime())
}

export function isEmpty(value: unknown): boolean {
  if (value === null || value === undefined) return true
  if (typeof value === 'string') return value.trim() === ''
  if (Array.isArray(value)) return value.length === 0
  if (isObject(value)) return Object.keys(value).length === 0
  return false
}

// 自定义类型守卫
export function isUser(value: unknown): value is User {
  return isObject(value) &&
    typeof value.id === 'number' &&
    typeof value.username === 'string' &&
    typeof value.email === 'string'
}

// 字面量类型守卫
export function isStatus(value: unknown): value is Status {
  return ['active', 'inactive', 'pending', 'disabled'].includes(value as string)
}
```

## 4. 最佳实践

### 避免 any
```typescript
// ❌ 错误
const data: any = await fetchData()
console.log(data.name) // 可能报错

// ✅ 正确 - 使用 unknown
const data = await fetchData() as unknown
if (isObject(data) && isString(data.name)) {
  console.log(data.name)
}

// ✅ 正确 - 定义类型
interface Data {
  name: string
}
const data = await fetchData() as Data
console.log(data.name)

// ✅ 正确 - 使用泛型
async function fetchData<T>(): Promise<T> {
  const response = await http.get<T>('/api/data')
  return response.data
}
```

### 明确空值处理
```typescript
// ❌ 错误
const user: User | null = await getUser()
console.log(user.name) // 可能为 null

// ✅ 正确 - 使用可选链
const user: User | null = await getUser()
console.log(user?.name)

// ✅ 正确 - 条件检查
const user: User | null = await getUser()
if (user) {
  console.log(user.name)
}

// ✅ 正确 - 使用断言
const user: User | null = await getUser()
console.log(user!.name) // 确保不为 null 时使用

// ✅ 正确 - 提供默认值
const user: User | null = await getUser()
const userName = user?.name ?? 'Unknown'
```

### 使用类型推断
```typescript
// ✅ 利用类型推断
const users = ref<User[]>([]) // 自动推断为 Ref<User[]>
const count = ref(0) // 自动推断为 Ref<number>

// ✅ 函数返回类型推断
function createUser(data: UserCreateParams) {
  return {
    id: Date.now(),
    ...data,
    createdAt: new Date().toISOString(),
  }
}
// 自动推断返回类型为 User

// ✅ 使用 const 断言
const STATUSES = ['active', 'inactive', 'pending'] as const
// 类型为 readonly ["active", "inactive", "pending"]
type Status = typeof STATUSES[number]
```

### 使用泛型
```typescript
// ✅ 泛型函数
async function fetchList<T>(
  url: string,
  params?: Record<string, any>
): Promise<PageResponse<T>> {
  const response = await http.get<PageResponse<T>>(url, params)
  return response.data
}

// 使用
const users = await fetchList<User>('/users')
const products = await fetchList<Product>('/products')

// ✅ 泛型组件
<script setup lang="ts" generic="T extends { id: ID }">
interface Props {
  items: T[]
  itemKey: keyof T
  onSelect: (item: T) => void
}

const props = defineProps<Props>()
</script>
```

## 5. 常见错误

### 1. 类型断言过度使用
```typescript
// ❌ 错误
const data = response.data as any // 丢失类型安全
const user = {} as User // 可能导致运行时错误

// ✅ 正确
const data = response.data as ApiResponse<User>
const user: User = {
  id: 1,
  username: 'test',
  email: 'test@example.com',
  status: 'active',
  roles: [],
  permissions: [],
  createdAt: new Date().toISOString(),
  updatedAt: new Date().toISOString(),
}
```

### 2. 忽略类型错误
```typescript
// ❌ 错误
// @ts-ignore
const value = data.property

// ✅ 正确
if (data && typeof data.property === 'string') {
  const value = data.property
}
```

### 3. 使用不安全的索引访问
```typescript
// ❌ 错误
const firstItem = list[0] // 可能为 undefined

// ✅ 正确
const firstItem = list[0] ?? defaultValue
// 或
if (list.length > 0) {
  const firstItem = list[0]
}
```

违反这些规则的代码将不会被接受！