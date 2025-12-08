# Vue3 + UnoCSS 开发指南

## 核心原则

- **组合式API优先**：全面使用Vue3的Composition API
- **TypeScript强制**：所有代码必须使用TypeScript
- **UnoCSS原子化**：完全使用UnoCSS原子化CSS类
- **性能优化**：利用Vue3的特性和UnoCSS的按需生成
- **组件化思维**：高度模块化的组件设计

## 1. 环境配置

### UnoCSS配置
```typescript
// uno.config.ts
import { defineConfig, presetUno, presetAttributify, presetIcons } from 'unocss'
import { transformerDirectives, transformerVariantGroup } from 'unocss'

export default defineConfig({
  // 预设
  presets: [
    presetUno(), // 默认预设
    presetAttributify(), // 属性化模式
    presetIcons({ scale: 1.2, warn: true }), // 图标预设
  ],

  // 转换器
  transformers: [
    transformerDirectives(), // @apply指令
    transformerVariantGroup(), // 分组语法
  ],

  // 快捷方式
  shortcuts: {
    // 布局
    'flex-center': 'flex items-center justify-center',
    'flex-between': 'flex items-center justify-between',
    'flex-col-center': 'flex flex-col items-center justify-center',

    // 卡片
    'card': 'bg-white rounded-lg shadow-sm border border-gray-200 p-4',
    'card-hover': 'hover:shadow-md transition-shadow duration-200',

    // 按钮
    'btn': 'px-4 py-2 rounded-md text-sm font-medium transition-all duration-200 cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed',
    'btn-primary': 'btn bg-blue-500 text-white hover:bg-blue-600 active:bg-blue-700',
    'btn-secondary': 'btn bg-gray-100 text-gray-700 hover:bg-gray-200 active:bg-gray-300',
    'btn-danger': 'btn bg-red-500 text-white hover:bg-red-600 active:bg-red-700',

    // 输入框
    'input': 'px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent',
    'input-error': 'border-red-500 focus:ring-red-500',

    // 表单
    'form-item': 'mb-4',
    'form-label': 'block text-sm font-medium text-gray-700 mb-1',
    'form-error': 'text-sm text-red-600 mt-1',
  },

  // 主题
  theme: {
    colors: {
      primary: {
        50: '#eff6ff',
        100: '#dbeafe',
        500: '#3b82f6',
        600: '#2563eb',
        700: '#1d4ed8',
      },
    },
  },

  // 规则
  rules: [
    // 自定义规则
    [/^text-shadow-(.+)$/, ([, c]) => ({ 'text-shadow': `var(--un-shadow-color) ${c}` })],
    [/^bg-custom-(.+)$/, ([, c]) => ({ 'background-color': `#${c}` })],
  ],
})
```

### Vite配置
```typescript
// vite.config.ts
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import UnoCSS from 'unocss/vite'
import { resolve } from 'path'

export default defineConfig({
  plugins: [
    vue(),
    UnoCSS(),
  ],
  resolve: {
    alias: {
      '@': resolve(__dirname, 'src'),
      '@/components': resolve(__dirname, 'src/components'),
      '@/composables': resolve(__dirname, 'src/composables'),
      '@/stores': resolve(__dirname, 'src/stores'),
      '@/utils': resolve(__dirname, 'src/utils'),
      '@/types': resolve(__dirname, 'src/types'),
    },
  },
  css: {
    preprocessorOptions: {
      scss: {
        additionalData: '@import "@/styles/variables.scss";',
      },
    },
  },
})
```

## 2. 组件开发模式

### 基础组件模板
```vue
<!-- src/components/base/Button.vue -->
<template>
  <button
    :class="buttonClasses"
    :disabled="disabled || loading"
    @click="handleClick"
  >
    <!-- 加载图标 -->
    <i v-if="loading" class="i-loading animate-spin mr-2" />

    <!-- 自定义图标 -->
    <i v-if="icon && !loading" :class="iconClasses" />

    <!-- 按钮内容 -->
    <span v-if="$slots.default">
      <slot />
    </span>
  </button>
</template>

<script setup lang="ts">
import { computed } from 'vue'

// Props定义
interface Props {
  // 类型
  type?: 'primary' | 'secondary' | 'danger' | 'ghost'
  // 尺寸
  size?: 'sm' | 'md' | 'lg'
  // 图标
  icon?: string
  // 状态
  loading?: boolean
  disabled?: boolean
  // 块级
  block?: boolean
  // 圆角
  round?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  type: 'primary',
  size: 'md',
  loading: false,
  disabled: false,
  block: false,
  round: false,
})

// Emits
const emit = defineEmits<{
  click: [event: MouseEvent]
}>()

// 计算类名
const buttonClasses = computed(() => {
  const classes = []

  // 基础类
  classes.push('btn')

  // 类型样式
  switch (props.type) {
    case 'primary':
      classes.push('btn-primary')
      break
    case 'secondary':
      classes.push('btn-secondary')
      break
    case 'danger':
      classes.push('btn-danger')
      break
    case 'ghost':
      classes.push('border border-gray-300 text-gray-700 hover:bg-gray-50')
      break
  }

  // 尺寸样式
  switch (props.size) {
    case 'sm':
      classes.push('px-3 py-1.5 text-xs')
      break
    case 'lg':
      classes.push('px-6 py-3 text-base')
      break
  }

  // 状态样式
  if (props.disabled || props.loading) {
    classes.push('cursor-not-allowed opacity-60')
  }

  // 布局样式
  if (props.block) {
    classes.push('w-full')
  }

  if (props.round) {
    classes.push('rounded-full')
  }

  return classes
})

// 图标类名
const iconClasses = computed(() => {
  return [props.icon, props.$slots.default ? 'mr-2' : ''].filter(Boolean).join(' ')
})

// 处理点击
const handleClick = (event: MouseEvent) => {
  if (!props.disabled && !props.loading) {
    emit('click', event)
  }
}
</script>

<style scoped>
/* 使用UnoCSS的@apply指令进行样式组合 */
.btn {
  @apply inline-flex items-center justify-center;
  @apply font-medium;
  @apply transition-all duration-200;
  @apply focus:outline-none focus:ring-2 focus:ring-offset-2;
}

.btn:focus {
  @apply ring-blue-500;
}
</style>
```

### 数据表格组件
```vue
<!-- src/components/base/Table.vue -->
<template>
  <div class="table-container">
    <!-- 表格头部工具栏 -->
    <div v-if="$slots.toolbar" class="flex items-center justify-between mb-4">
      <slot name="toolbar" :selection="selection" />
    </div>

    <!-- 表格主体 -->
    <div class="relative overflow-x-auto">
      <table class="w-full">
        <!-- 表头 -->
        <thead>
          <tr class="border-b border-gray-200 bg-gray-50">
            <!-- 选择列 -->
            <th v-if="selectable" class="w-12 px-4 py-3">
              <input
                type="checkbox"
                :checked="isAllSelected"
                :indeterminate="isIndeterminate"
                class="rounded border-gray-300 text-blue-600"
                @change="toggleSelectAll"
              />
            </th>

            <!-- 列头 -->
            <th
              v-for="column in columns"
              :key="column.key"
              :class="columnClasses(column)"
              @click="handleSort(column)"
            >
              <div class="flex items-center space-x-1">
                <span>{{ column.title }}</span>

                <!-- 排序图标 -->
                <div v-if="column.sortable" class="flex flex-col">
                  <i
                    class="i-caret-up text-xs"
                    :class="sortDirection(column.key) === 'asc' ? 'text-blue-600' : 'text-gray-400'"
                  />
                  <i
                    class="i-caret-down text-xs -mt-1"
                    :class="sortDirection(column.key) === 'desc' ? 'text-blue-600' : 'text-gray-400'"
                  />
                </div>
              </div>
            </th>

            <!-- 操作列 -->
            <th v-if="$slots.actions" class="w-24 px-4 py-3 text-right">
              操作
            </th>
          </tr>
        </thead>

        <!-- 表格内容 -->
        <tbody>
          <tr
            v-for="(row, index) in data"
            :key="getRowKey(row, index)"
            :class="rowClasses(row, index)"
          >
            <!-- 选择框 -->
            <td v-if="selectable" class="px-4 py-3">
              <input
                type="checkbox"
                :checked="isSelected(row)"
                class="rounded border-gray-300 text-blue-600"
                @change="toggleSelection(row)"
              />
            </td>

            <!-- 数据列 -->
            <td
              v-for="column in columns"
              :key="column.key"
              :class="columnClasses(column)"
            >
              <!-- 自定义渲染 -->
              <slot
                v-if="$slots.cell"
                :name="`cell-${column.key}`"
                :row="row"
                :column="column"
                :value="getCellValue(row, column)"
              >
                {{ getCellValue(row, column) }}
              </slot>

              <!-- 默认渲染 -->
              <span v-else>
                {{ formatValue(getCellValue(row, column), column) }}
              </span>
            </td>

            <!-- 操作列 -->
            <td v-if="$slots.actions" class="px-4 py-3">
              <slot name="actions" :row="row" :index="index" />
            </td>
          </tr>
        </tbody>
      </table>

      <!-- 空状态 -->
      <div v-if="data.length === 0" class="text-center py-12">
        <i class="i-inbox text-4xl text-gray-400" />
        <p class="mt-2 text-gray-500">暂无数据</p>
      </div>

      <!-- 加载状态 -->
      <div v-if="loading" class="absolute inset-0 bg-white bg-opacity-75 flex items-center justify-center">
        <i class="i-loading text-2xl text-blue-600 animate-spin" />
      </div>
    </div>

    <!-- 分页 -->
    <div v-if="pagination && data.length > 0" class="flex items-center justify-between mt-4">
      <div class="text-sm text-gray-700">
        共 {{ pagination.total }} 条记录
      </div>

      <div class="flex items-center space-x-2">
        <!-- 每页条数 -->
        <select
          :value="pagination.pageSize"
          class="input text-sm w-20"
          @change="changePageSize"
        >
          <option v-for="size in pageSizes" :key="size" :value="size">
            {{ size }} 条/页
          </option>
        </select>

        <!-- 分页按钮 -->
        <div class="flex items-center space-x-1">
          <button
            :disabled="pagination.page <= 1"
            class="p-1 rounded hover:bg-gray-100 disabled:opacity-50 disabled:cursor-not-allowed"
            @click="changePage(pagination.page - 1)"
          >
            <i class="i-chevron-left" />
          </button>

          <span class="text-sm text-gray-700">
            {{ pagination.page }} / {{ totalPages }}
          </span>

          <button
            :disabled="pagination.page >= totalPages"
            class="p-1 rounded hover:bg-gray-100 disabled:opacity-50 disabled:cursor-not-allowed"
            @click="changePage(pagination.page + 1)"
          >
            <i class="i-chevron-right" />
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'

// 类型定义
interface Column {
  key: string
  title: string
  width?: string
  align?: 'left' | 'center' | 'right'
  sortable?: boolean
  formatter?: (value: any, row: any) => string
}

interface Pagination {
  page: number
  pageSize: number
  total: number
}

// Props
interface Props {
  columns: Column[]
  data: any[]
  loading?: boolean
  selectable?: boolean
  rowKey?: string | ((row: any) => any)
  pagination?: Pagination
  pageSizes?: number[]
  rowClassName?: string | ((row: any, index: number) => string)
}

const props = withDefaults(defineProps<Props>(), {
  loading: false,
  selectable: false,
  pageSizes: () => [10, 20, 50, 100],
})

// Emits
const emit = defineEmits<{
  'update:pagination': [pagination: Pagination]
  'sort-change': [column: Column, direction: 'asc' | 'desc']
  'selection-change': [selection: any[]]
}>()

// 响应式数据
const selection = ref<any[]>([])
const sortState = ref<Record<string, 'asc' | 'desc'>>({})

// 计算属性
const isAllSelected = computed(() => {
  return props.data.length > 0 && selection.value.length === props.data.length
})

const isIndeterminate = computed(() => {
  return selection.value.length > 0 && selection.value.length < props.data.length
})

const totalPages = computed(() => {
  if (!props.pagination) return 1
  return Math.ceil(props.pagination.total / props.pagination.pageSize)
})

// 方法
const getRowKey = (row: any, index: number) => {
  if (props.rowKey) {
    return typeof props.rowKey === 'function' ? props.rowKey(row) : row[props.rowKey]
  }
  return index
}

const getCellValue = (row: any, column: Column) => {
  return row[column.key]
}

const formatValue = (value: any, column: Column) => {
  if (column.formatter) {
    return column.formatter(value, row)
  }
  return value
}

const columnClasses = (column: Column) => {
  const classes = ['px-4', 'py-3']

  // 对齐方式
  switch (column.align) {
    case 'center':
      classes.push('text-center')
      break
    case 'right':
      classes.push('text-right')
      break
    default:
      classes.push('text-left')
  }

  // 宽度
  if (column.width) {
    classes.push(`w-[${column.width}]`)
  }

  return classes.join(' ')
}

const rowClasses = (row: any, index: number) => {
  const classes = ['border-b', 'border-gray-100', 'hover:bg-gray-50']

  // 自定义行类名
  if (props.rowClassName) {
    const customClass = typeof props.rowClassName === 'function'
      ? props.rowClassName(row, index)
      : props.rowClassName
    if (customClass) {
      classes.push(customClass)
    }
  }

  return classes.join(' ')
}

const isSelected = (row: any) => {
  const key = getRowKey(row, 0)
  return selection.value.some(item => getRowKey(item, 0) === key)
}

const toggleSelection = (row: any) => {
  const key = getRowKey(row, 0)
  const index = selection.value.findIndex(item => getRowKey(item, 0) === key)

  if (index > -1) {
    selection.value.splice(index, 1)
  } else {
    selection.value.push(row)
  }

  emit('selection-change', selection.value)
}

const toggleSelectAll = () => {
  if (isAllSelected.value) {
    selection.value = []
  } else {
    selection.value = [...props.data]
  }
  emit('selection-change', selection.value)
}

const handleSort = (column: Column) => {
  if (!column.sortable) return

  const currentDirection = sortState.value[column.key]
  const newDirection = currentDirection === 'asc' ? 'desc' : 'asc'

  sortState.value = { [column.key]: newDirection }
  emit('sort-change', column, newDirection)
}

const sortDirection = (key: string) => {
  return sortState.value[key]
}

const changePage = (page: number) => {
  if (props.pagination && page >= 1 && page <= totalPages.value) {
    emit('update:pagination', { ...props.pagination, page })
  }
}

const changePageSize = (event: Event) => {
  const pageSize = parseInt((event.target as HTMLSelectElement).value)
  if (props.pagination) {
    emit('update:pagination', { ...props.pagination, page: 1, pageSize })
  }
}
</script>
```

## 3. 组合式API最佳实践

### useTable Composable
```typescript
// src/composables/useTable.ts
import { ref, reactive, computed, watch } from 'vue'

// 类型定义
export interface TableColumn {
  key: string
  title: string
  width?: string | number
  align?: 'left' | 'center' | 'right'
  sortable?: boolean
  filterable?: boolean
  formatter?: (value: any, row: any) => string
}

export interface Pagination {
  current: number
  pageSize: number
  total: number
  showSizeChanger?: boolean
  showQuickJumper?: boolean
  pageSizeOptions?: number[]
}

export interface TableOptions {
  // API相关
  fetch: (params: any) => Promise<{ data: any[], total: number }>
  // 分页配置
  pagination?: Partial<Pagination>
  // 默认参数
  defaultParams?: Record<string, any>
  // 立即加载
  immediate?: boolean
}

export function useTable(options: TableOptions) {
  // 数据
  const loading = ref(false)
  const data = ref<any[]>([])
  const params = reactive({ ...options.defaultParams })

  // 分页
  const pagination = reactive<Pagination>({
    current: 1,
    pageSize: 20,
    total: 0,
    showSizeChanger: true,
    showQuickJumper: true,
    pageSizeOptions: [10, 20, 50, 100],
    ...options.pagination,
  })

  // 排序
  const sortField = ref<string>('')
  const sortOrder = ref<'asc' | 'desc'>('')

  // 筛选
  const filters = reactive<Record<string, any>>({})

  // 计算属性
  const isEmpty = computed(() => !loading.value && data.value.length === 0)
  const hasData = computed(() => data.value.length > 0)

  // 构建请求参数
  const buildParams = () => {
    return {
      ...params,
      page: pagination.current,
      size: pagination.pageSize,
      sortField: sortField.value,
      sortOrder: sortOrder.value,
      ...filters,
    }
  }

  // 加载数据
  const load = async (reset = false) => {
    if (reset) {
      pagination.current = 1
    }

    loading.value = true

    try {
      const requestParams = buildParams()
      const result = await options.fetch(requestParams)

      data.value = result.data || []
      pagination.total = result.total || 0
    } catch (error) {
      console.error('Load data failed:', error)
      data.value = []
      pagination.total = 0
    } finally {
      loading.value = false
    }
  }

  // 刷新
  const refresh = () => load(false)

  // 重置
  const reset = () => {
    Object.assign(params, options.defaultParams || {})
    Object.keys(filters).forEach(key => delete filters[key])
    sortField.value = ''
    sortOrder.value = ''
    load(true)
  }

  // 处理分页变化
  const handlePageChange = (page: number) => {
    pagination.current = page
    load(false)
  }

  // 处理页大小变化
  const handlePageSizeChange = (pageSize: number) => {
    pagination.pageSize = pageSize
    pagination.current = 1
    load(false)
  }

  // 处理排序
  const handleSort = (field: string, order: 'asc' | 'desc' | '') => {
    sortField.value = field
    sortOrder.value = order
    load(false)
  }

  // 处理筛选
  const handleFilter = (newFilters: Record<string, any>) => {
    Object.assign(filters, newFilters)
    pagination.current = 1
    load(false)
  }

  // 搜索
  const search = (newParams: Record<string, any>) => {
    Object.assign(params, newParams)
    pagination.current = 1
    load(false)
  }

  // 初始化加载
  if (options.immediate !== false) {
    load()
  }

  return {
    // 数据
    loading,
    data,
    isEmpty,
    hasData,

    // 参数
    params,
    filters,

    // 分页
    pagination,

    // 排序
    sortField,
    sortOrder,

    // 方法
    load,
    refresh,
    reset,
    search,

    // 事件处理
    handlePageChange,
    handlePageSizeChange,
    handleSort,
    handleFilter,
  }
}
```

### useForm Composable
```typescript
// src/composables/useForm.ts
import { ref, reactive, watch, computed } from 'vue'

// 类型定义
export interface FormRule {
  required?: boolean
  message?: string
  trigger?: 'blur' | 'change' | 'submit'
  validator?: (value: any, formData: any) => boolean | string
  pattern?: RegExp
  min?: number
  max?: number
}

export interface FormOptions {
  // 初始值
  initialValues?: Record<string, any>
  // 验证规则
  rules?: Record<string, FormRule | FormRule[]>
  // 提交函数
  onSubmit?: (values: any) => Promise<void>
  // 验证成功回调
  onSuccess?: (values: any) => void
  // 验证失败回调
  onError?: (errors: Record<string, string>) => void
}

export function useForm(options: FormOptions = {}) {
  // 表单数据
  const formData = reactive<Record<string, any>>({
    ...options.initialValues,
  })

  // 原始数据
  const originalData = ref<Record<string, any>>({ ...options.initialValues })

  // 验证错误
  const errors = ref<Record<string, string>>({})

  // 提交状态
  const loading = ref(false)

  // 是否已修改
  const isDirty = computed(() => {
    return JSON.stringify(formData) !== JSON.stringify(originalData.value)
  })

  // 获取字段规则
  const getFieldRules = (field: string) => {
    const rules = options.rules?.[field]
    return rules ? (Array.isArray(rules) ? rules : [rules]) : []
  }

  // 验证单个字段
  const validateField = async (field: string): Promise<string | null> => {
    const value = formData[field]
    const rules = getFieldRules(field)

    for (const rule of rules) {
      // 必填验证
      if (rule.required && (!value || String(value).trim() === '')) {
        return rule.message || '此字段为必填项'
      }

      // 正则验证
      if (rule.pattern && value && !rule.pattern.test(value)) {
        return rule.message || '格式不正确'
      }

      // 长度验证
      if (rule.min && value && value.length < rule.min) {
        return rule.message || `长度不能少于${rule.min}个字符`
      }

      if (rule.max && value && value.length > rule.max) {
        return rule.message || `长度不能超过${rule.max}个字符`
      }

      // 自定义验证
      if (rule.validator && value) {
        const result = rule.validator(value, formData)
        if (result !== true) {
          return typeof result === 'string' ? result : rule.message || '验证失败'
        }
      }
    }

    return null
  }

  // 验证整个表单
  const validate = async (): Promise<boolean> => {
    const newErrors: Record<string, string> = {}
    let isValid = true

    // 验证所有字段
    for (const field in options.rules || {}) {
      const error = await validateField(field)
      if (error) {
        newErrors[field] = error
        isValid = false
      }
    }

    errors.value = newErrors

    // 触发回调
    if (isValid) {
      options.onSuccess?.(formData)
    } else {
      options.onError?.(errors.value)
    }

    return isValid
  }

  // 提交表单
  const submit = async (): Promise<void> => {
    // 验证表单
    const isValid = await validate()
    if (!isValid) {
      return
    }

    loading.value = true

    try {
      // 调用提交函数
      await options.onSubmit?.(formData)

      // 更新原始数据
      originalData.value = { ...formData }

      // 清除错误
      errors.value = {}
    } catch (error) {
      console.error('Submit failed:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  // 重置表单
  const reset = (): void => {
    Object.assign(formData, options.initialValues || {})
    originalData.value = { ...options.initialValues }
    errors.value = {}
  }

  // 设置字段值
  const setFieldValue = (field: string, value: any): void => {
    formData[field] = value

    // 清除该字段的错误
    if (errors.value[field]) {
      delete errors.value[field]
    }
  }

  // 批量设置值
  const setFieldsValue = (values: Record<string, any>): void => {
    Object.assign(formData, values)

    // 清除相关错误
    Object.keys(values).forEach(key => {
      if (errors.value[key]) {
        delete errors.value[key]
      }
    })
  }

  // 获取字段值
  const getFieldValue = (field: string): any => {
    return formData[field]
  }

  // 获取所有值
  const getFieldsValue = (): Record<string, any> => {
    return { ...formData }
  }

  // 清除字段错误
  const clearFieldError = (field: string): void => {
    if (errors.value[field]) {
      delete errors.value[field]
    }
  }

  // 清除所有错误
  const clearErrors = (): void => {
    errors.value = {}
  }

  // 监听字段变化，实时验证
  watch(
    formData,
    async (newValues, oldValues) => {
      // 找出变化的字段
      for (const field in newValues) {
        if (newValues[field] !== oldValues?.[field]) {
          const rules = getFieldRules(field)
          const hasBlurTrigger = rules.some(rule => rule.trigger === 'blur')

          // 如果有blur触发器，则不在change时验证
          if (!hasBlurTrigger) {
            const error = await validateField(field)
            if (error) {
              errors.value[field] = error
            } else {
              delete errors.value[field]
            }
          }
        }
      }
    },
    { deep: true }
  )

  return {
    // 数据
    formData,
    errors,
    loading,
    isDirty,

    // 方法
    validate,
    submit,
    reset,
    setFieldValue,
    setFieldsValue,
    getFieldValue,
    getFieldsValue,
    clearFieldError,
    clearErrors,
  }
}
```

## 4. 状态管理（Pinia）

### Store定义
```typescript
// src/stores/user.ts
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { User } from '@/types/user'
import { userApi } from '@/api/user'

export const useUserStore = defineStore('user', () => {
  // 状态
  const token = ref<string>(localStorage.getItem('token') || '')
  const userInfo = ref<User | null>(null)
  const permissions = ref<string[]>([])
  const roles = ref<string[]>([])

  // 计算属性
  const isLoggedIn = computed(() => !!token.value)
  const hasPermission = computed(() => (permission: string) => {
    return permissions.value.includes(permission)
  })
  const hasRole = computed(() => (role: string) => {
    return roles.value.includes(role)
  })
  const displayName = computed(() => {
    return userInfo.value?.nickname || userInfo.value?.username || '未知用户'
  })

  // 登录
  const login = async (credentials: { username: string; password: string }) => {
    try {
      const res = await userApi.login(credentials)

      if (res.code === 0) {
        token.value = res.data.token
        userInfo.value = res.data.user
        permissions.value = res.data.permissions || []
        roles.value = res.data.roles || []

        // 保存token
        localStorage.setItem('token', res.data.token)

        return true
      }

      return false
    } catch (error) {
      console.error('Login failed:', error)
      return false
    }
  }

  // 登出
  const logout = () => {
    token.value = ''
    userInfo.value = null
    permissions.value = []
    roles.value = []

    localStorage.removeItem('token')

    // 跳转到登录页
    router.push('/login')
  }

  // 获取用户信息
  const fetchUserInfo = async () => {
    if (!token.value) return

    try {
      const res = await userApi.getInfo()
      if (res.code === 0) {
        userInfo.value = res.data.user
        permissions.value = res.data.permissions || []
        roles.value = res.data.roles || []
      }
    } catch (error) {
      console.error('Fetch user info failed:', error)
      logout()
    }
  }

  // 更新用户信息
  const updateUserInfo = async (data: Partial<User>) => {
    if (!userInfo.value) return

    try {
      const res = await userApi.update(userInfo.value.id, data)
      if (res.code === 0) {
        Object.assign(userInfo.value, data)
      }
    } catch (error) {
      console.error('Update user info failed:', error)
    }
  }

  // 刷新token
  const refreshToken = async () => {
    if (!token.value) return false

    try {
      const res = await userApi.refreshToken()
      if (res.code === 0) {
        token.value = res.data.token
        localStorage.setItem('token', res.data.token)
        return true
      }
    } catch (error) {
      console.error('Refresh token failed:', error)
    }

    logout()
    return false
  }

  return {
    // 状态
    token,
    userInfo,
    permissions,
    roles,

    // 计算属性
    isLoggedIn,
    hasPermission,
    hasRole,
    displayName,

    // 方法
    login,
    logout,
    fetchUserInfo,
    updateUserInfo,
    refreshToken,
  }
})
```

### 组合式Store使用
```typescript
// src/composables/useAuth.ts
import { computed } from 'vue'
import { useUserStore } from '@/stores/user'
import { router } from '@/router'

export function useAuth() {
  const userStore = useUserStore()

  // 权限检查
  const requireAuth = () => {
    if (!userStore.isLoggedIn) {
      router.push({
        path: '/login',
        query: { redirect: router.currentRoute.value.fullPath }
      })
      return false
    }
    return true
  }

  const requirePermission = (permission: string) => {
    if (!requireAuth()) return false
    if (!userStore.hasPermission(permission)) {
      router.push('/403')
      return false
    }
    return true
  }

  const requireRole = (role: string) => {
    if (!requireAuth()) return false
    if (!userStore.hasRole(role)) {
      router.push('/403')
      return false
    }
    return true
  }

  // 权限指令
  const vPermission = {
    mounted(el: HTMLElement, binding: { value: string | string[] }) {
      const permissions = Array.isArray(binding.value) ? binding.value : [binding.value]
      const hasPermission = permissions.some(p => userStore.hasPermission(p))

      if (!hasPermission) {
        el.style.display = 'none'
      }
    },
    updated(el: HTMLElement, binding: { value: string | string[] }) {
      const permissions = Array.isArray(binding.value) ? binding.value : [binding.value]
      const hasPermission = permissions.some(p => userStore.hasPermission(p))

      el.style.display = hasPermission ? '' : 'none'
    },
  }

  return {
    // Store数据
    user: computed(() => userStore.userInfo),
    permissions: computed(() => userStore.permissions),
    roles: computed(() => userStore.roles),
    isLoggedIn: computed(() => userStore.isLoggedIn),

    // 权限检查
    requireAuth,
    requirePermission,
    requireRole,
    hasPermission: userStore.hasPermission,
    hasRole: userStore.hasRole,

    // 指令
    vPermission,
  }
}
```

## 5. UnoCSS实用技巧

### 响应式设计
```vue
<template>
  <!-- 使用UnoCSS的响应式前缀 -->
  <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4">
    <div class="card">
      <h3 class="text-sm md:text-base lg:text-lg">标题</h3>
      <p class="text-xs sm:text-sm text-gray-600">内容</p>
    </div>
  </div>

  <!-- 条件渲染 -->
  <div class="hidden sm:block lg:hidden">
    只在中等屏幕显示
  </div>

  <!-- 动态间距 -->
  <div class="px-2 sm:px-4 md:px-6 lg:px-8">
    内容
  </div>
</template>
```

### 状态样式
```vue
<template>
  <!-- 不同状态的按钮 -->
  <button
    :class="[
      'btn',
      buttonStateClasses
    ]"
    :disabled="disabled"
  >
    按钮
  </button>

  <!-- 表单输入框 -->
  <input
    v-model="value"
    :class="[
      'input',
      inputStateClasses
    ]"
    @blur="handleBlur"
  />
</template>

<script setup lang="ts">
import { computed } from 'vue'

// 按钮状态
const buttonStateClasses = computed(() => ({
  'bg-blue-500 hover:bg-blue-600 text-white': !disabled,
  'bg-gray-300 cursor-not-allowed opacity-60': disabled,
  'animate-pulse': loading,
}))

// 输入框状态
const inputStateClasses = computed(() => ({
  'border-gray-300 focus:ring-blue-500': !touched || isValid,
  'border-red-500 focus:ring-red-500': touched && !isValid,
}))
</script>
```

### 动画和过渡
```vue
<template>
  <!-- 淡入淡出 -->
  <Transition
    enter-active-class="transition-opacity duration-300"
    enter-from-class="opacity-0"
    enter-to-class="opacity-100"
    leave-active-class="transition-opacity duration-300"
    leave-from-class="opacity-100"
    leave-to-class="opacity-0"
  >
    <div v-if="show" class="card">
      内容
    </div>
  </Transition>

  <!-- 滑动效果 -->
  <Transition
    enter-active-class="transition-all duration-300 ease-out"
    enter-from-class="transform translate-y-4 opacity-0"
    enter-to-class="transform translate-y-0 opacity-100"
    leave-active-class="transition-all duration-300 ease-in"
    leave-from-class="transform translate-y-0 opacity-100"
    leave-to-class="transform translate-y-4 opacity-0"
  >
    <div v-if="show" class="card">
      内容
    </div>
  </Transition>

  <!-- 列表过渡 -->
  <TransitionGroup
    tag="div"
    class="grid gap-4"
    enter-active-class="transition-all duration-300"
    enter-from-class="transform scale-95 opacity-0"
    enter-to-class="transform scale-100 opacity-100"
    leave-active-class="transition-all duration-300"
    leave-from-class="transform scale-100 opacity-100"
    leave-to-class="transform scale-95 opacity-0"
    move-class="transition-transform duration-300"
  >
    <div
      v-for="item in items"
      :key="item.id"
      class="card"
    >
      {{ item.name }}
    </div>
  </TransitionGroup>
</template>
```

### 暗黑模式
```vue
<template>
  <div class="min-h-screen bg-white dark:bg-gray-900 text-gray-900 dark:text-gray-100">
    <!-- 自动适配暗黑模式 -->
    <div class="bg-gray-50 dark:bg-gray-800 rounded-lg p-4 shadow-sm">
      <h2 class="text-xl font-semibold dark:text-white">标题</h2>
      <p class="text-gray-600 dark:text-gray-300">内容</p>
    </div>

    <!-- 手动切换类 -->
    <button
      @click="toggleDark"
      class="p-2 rounded-lg bg-gray-200 dark:bg-gray-700 hover:bg-gray-300 dark:hover:bg-gray-600"
    >
      <i class="i-sun dark:i-moon" />
    </button>
  </div>
</template>

<script setup lang="ts">
import { useDark, useToggle } from '@vueuse/core'

const isDark = useDark()
const toggleDark = useToggle(isDark)
</script>
```

## 6. 性能优化

### 懒加载
```vue
<!-- 路由懒加载 -->
const routes = [
  {
    path: '/user',
    component: () => import('@/views/user/index.vue'),
  },
]

<!-- 组件懒加载 -->
<template>
  <div>
    <LazyComponent v-if="showComponent" />
  </div>
</template>

<script setup lang="ts">
import { defineAsyncComponent } from 'vue'

const LazyComponent = defineAsyncComponent(() => import('./HeavyComponent.vue'))
</script>
```

### 虚拟滚动
```vue
<!-- src/components/VirtualList.vue -->
<template>
  <div class="virtual-list" :style="{ height: containerHeight + 'px' }">
    <div class="virtual-list-phantom" :style="{ height: totalHeight + 'px' }" />
    <div
      class="virtual-list-content"
      :style="{ transform: `translateY(${offsetY}px)` }"
    >
      <div
        v-for="item in visibleItems"
        :key="getItemKey(item)"
        :style="{ height: itemHeight + 'px' }"
        class="virtual-list-item"
      >
        <slot :item="item" :index="item.index" />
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
  itemKey?: string | ((item: any) => any)
}

const props = withDefaults(defineProps<Props>(), {
  itemKey: 'id',
})

// 滚动位置
const scrollTop = ref(0)
const containerRef = ref<HTMLElement>()

// 总高度
const totalHeight = computed(() => props.items.length * props.itemHeight)

// 可见区域数据
const visibleItems = computed(() => {
  const startIndex = Math.floor(scrollTop.value / props.itemHeight)
  const endIndex = Math.min(
    startIndex + Math.ceil(props.containerHeight / props.itemHeight) + 1,
    props.items.length
  )

  return props.items.slice(startIndex, endIndex).map((item, index) => ({
    ...item,
    index: startIndex + index,
  }))
})

// 偏移量
const offsetY = computed(() => {
  const startIndex = Math.floor(scrollTop.value / props.itemHeight)
  return startIndex * props.itemHeight
})

// 获取key
const getItemKey = (item: any) => {
  return typeof props.itemKey === 'function'
    ? props.itemKey(item)
    : item[props.itemKey]
}

// 处理滚动
const handleScroll = (e: Event) => {
  scrollTop.value = (e.target as HTMLElement).scrollTop
}

onMounted(() => {
  containerRef.value?.addEventListener('scroll', handleScroll)
})

onUnmounted(() => {
  containerRef.value?.removeEventListener('scroll', handleScroll)
})
</script>
```

## 7. 最佳实践总结

1. **组件设计原则**：
   - 单一职责
   - Props验证
   - 事件驱动
   - 插槽灵活

2. **样式组织**：
   - 原子化优先
   - 组件样式隔离
   - 主题变量管理
   - 响应式设计

3. **性能优化**：
   - 懒加载路由和组件
   - 虚拟滚动大列表
   - 防抖节流
   - 合理的缓存策略

4. **代码质量**：
   - TypeScript严格模式
   - ESLint + Prettier
   - 组件文档
   - 单元测试

5. **开发体验**：
   - 热重载
   - TypeScript提示
   - Vue DevTools
   - UnoCSS调试

违反这些规则的代码将不会被接受！