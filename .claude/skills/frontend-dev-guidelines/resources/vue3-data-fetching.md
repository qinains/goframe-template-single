# Vue3 数据获取指南

## 核心原则

- **统一请求封装**：使用统一的请求处理
- **错误处理**：完善的错误捕获和处理
- **加载状态**：提供清晰的加载反馈
- **缓存策略**：合理使用缓存提升性能
- **类型安全**：完整的 TypeScript 支持

## 1. HTTP 请求封装

### 请求配置
```typescript
// src/api/request.ts
import axios, { AxiosInstance, AxiosRequestConfig, AxiosResponse } from 'axios'
import { useUserStore } from '@/stores/user'
import { ElMessage } from 'element-plus'

// 响应接口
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

// 请求配置
interface RequestConfig extends AxiosRequestConfig {
  // 是否显示加载提示
  loading?: boolean
  // 是否显示错误提示
  showError?: boolean
  // 自定义错误处理
  errorHandler?: (error: any) => void
  // 重试次数
  retryCount?: number
  // 重试延迟
  retryDelay?: number
}

// 创建 axios 实例
const service: AxiosInstance = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '/api',
  timeout: 15000,
  headers: {
    'Content-Type': 'application/json',
  },
})

// 请求拦截器
service.interceptors.request.use(
  (config) => {
    // 添加请求 ID
    config.headers['X-Request-ID'] = generateRequestId()

    // 添加认证 token
    const userStore = useUserStore()
    if (userStore.token) {
      config.headers.Authorization = `Bearer ${userStore.token}`
    }

    // 添加时间戳防止缓存
    if (config.method?.toLowerCase() === 'get') {
      config.params = {
        ...config.params,
        _t: Date.now(),
      }
    }

    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// 响应拦截器
service.interceptors.response.use(
  (response: AxiosResponse<ApiResponse>) => {
    const { code, msg } = response.data

    // 请求成功
    if (code === 0) {
      return response.data
    }

    // 业务错误
    handleBusinessError(code, msg)
    return Promise.reject(new Error(msg || '请求失败'))
  },
  (error) => {
    // HTTP 错误
    handleHttpError(error)
    return Promise.reject(error)
  }
)

// 生成请求 ID
function generateRequestId(): string {
  return `${Date.now()}-${Math.random().toString(36).substr(2, 9)}`
}

// 处理业务错误
function handleBusinessError(code: number, msg?: string) {
  const message = msg || '操作失败'

  // 特殊错误码处理
  switch (code) {
    case 401:
      ElMessage.error('登录已过期，请重新登录')
      const userStore = useUserStore()
      userStore.logout()
      router.push('/login')
      break
    case 403:
      ElMessage.error('没有权限访问该资源')
      break
    case 404:
      ElMessage.error('请求的资源不存在')
      break
    default:
      ElMessage.error(message)
  }
}

// 处理 HTTP 错误
function handleHttpError(error: any) {
  let message = '网络错误'

  if (error.response) {
    // 服务器响应错误
    const { status, data } = error.response
    message = data?.msg || getStatusMessage(status)
  } else if (error.request) {
    // 请求发送失败
    message = '网络连接失败，请检查网络'
  } else {
    // 其他错误
    message = error.message || '未知错误'
  }

  ElMessage.error(message)
}

// 获取状态码对应的错误信息
function getStatusMessage(status: number): string {
  const messages: Record<number, string> = {
    400: '请求参数错误',
    401: '未授权访问',
    403: '禁止访问',
    404: '资源不存在',
    405: '请求方法不允许',
    408: '请求超时',
    500: '服务器内部错误',
    502: '网关错误',
    503: '服务不可用',
    504: '网关超时',
  }

  return messages[status] || '请求失败'
}

// 导出请求方法
export const http = {
  get: <T = any>(url: string, params?: any, config?: RequestConfig) => {
    return request<T>('get', url, { params }, config)
  },

  post: <T = any>(url: string, data?: any, config?: RequestConfig) => {
    return request<T>('post', url, data, config)
  },

  put: <T = any>(url: string, data?: any, config?: RequestConfig) => {
    return request<T>('put', url, data, config)
  },

  delete: <T = any>(url: string, params?: any, config?: RequestConfig) => {
    return request<T>('delete', url, { params }, config)
  },

  patch: <T = any>(url: string, data?: any, config?: RequestConfig) => {
    return request<T>('patch', url, data, config)
  },

  // 文件上传
  upload: <T = any>(url: string, formData: FormData, config?: RequestConfig) => {
    return request<T>('post', url, formData, {
      ...config,
      headers: {
        'Content-Type': 'multipart/form-data',
        ...config?.headers,
      },
    })
  },
}

// 核心请求方法
async function request<T>(
  method: string,
  url: string,
  data?: any,
  config?: RequestConfig
): Promise<ApiResponse<T>> {
  const {
    loading = false,
    showError = true,
    errorHandler,
    retryCount = 0,
    retryDelay = 1000,
    ...axiosConfig
  } = config || {}

  // 加载提示
  let loadingInstance: any
  if (loading) {
    loadingInstance = ElMessage.loading({
      message: '加载中...',
      duration: 0,
    })
  }

  try {
    const response = await service.request<ApiResponse<T>>({
      method,
      url,
      data,
      ...axiosConfig,
    })

    return response
  } catch (error: any) {
    // 自定义错误处理
    if (errorHandler) {
      errorHandler(error)
    }

    // 重试逻辑
    if (retryCount > 0 && shouldRetry(error)) {
      await delay(retryDelay)
      return request(method, url, data, {
        ...config,
        retryCount: retryCount - 1,
      })
    }

    throw error
  } finally {
    if (loadingInstance) {
      loadingInstance.close()
    }
  }
}

// 判断是否应该重试
function shouldRetry(error: any): boolean {
  // 网络错误或 5xx 错误可以重试
  return !error.response || (error.response.status >= 500 && error.response.status < 600)
}

// 延迟函数
function delay(ms: number): Promise<void> {
  return new Promise(resolve => setTimeout(resolve, ms))
}
```

### API 模块
```typescript
// src/api/user.ts
import { http, type ApiResponse, type PageResponse } from './request'
import type { User, UserCreateParams, UserUpdateParams, UserListParams } from '@/types/user'

export const userApi = {
  // 获取用户列表
  getList: (params: UserListParams) => {
    return http.get<PageResponse<User>>('/users', params)
  },

  // 获取用户详情
  getDetail: (id: ID) => {
    return http.get<User>(`/user/${id}`)
  },

  // 创建用户
  create: (data: UserCreateParams) => {
    return http.post<{ userId: ID }>('/user', data, { loading: true })
  },

  // 更新用户
  update: (id: ID, data: UserUpdateParams) => {
    return http.put(`/user/${id}`, data, { loading: true })
  },

  // 删除用户
  delete: (id: ID) => {
    return http.delete(`/user/${id}`, {}, { loading: true })
  },

  // 批量操作
  batchUpdateStatus: (userIds: ID[], status: Status) => {
    return http.post('/users/batch-status', { userIds, status }, { loading: true })
  },

  // 导出用户数据
  export: (params: UserListParams) => {
    return http.get('/users/export', params, {
      responseType: 'blob',
    }).then(response => {
      // 处理文件下载
      const blob = new Blob([response], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' })
      const url = window.URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = url
      link.download = `用户数据_${new Date().toLocaleDateString()}.xlsx`
      link.click()
      window.URL.revokeObjectURL(url)
    })
  },
}
```

## 2. 数据获取 Composables

### useRequest
```typescript
// src/composables/useRequest.ts
import { ref, reactive, computed } from 'vue'

interface RequestOptions<T, P extends any[] = []> {
  // 立即执行
  immediate?: boolean
  // 初始数据
  initialData?: T
  // 成功回调
  onSuccess?: (data: T, params: P) => void
  // 错误回调
  onError?: (error: Error, params: P) => void
  // 完成回调
  onComplete?: (params: P) => void
  // 重试次数
  retryCount?: number
  // 重试延迟
  retryDelay?: number
  // 手动触发
  manual?: boolean
  // 轮询间隔
  pollingInterval?: number
  // 依赖刷新
  refreshDeps?: any[]
  // 防抖延迟
  debounceWait?: number
  // 节流等待
  throttleWait?: number
}

interface RequestState<T> {
  data: T | null
  loading: boolean
  error: Error | null
  success: boolean
}

export function useRequest<T = any, P extends any[] = []>(
  service: (...args: P) => Promise<T>,
  options: RequestOptions<T, P> = {}
) {
  // 状态
  const state = reactive<RequestState<T>>({
    data: options.initialData || null,
    loading: false,
    error: null,
    success: false,
  })

  // 参数缓存
  const paramsCache = ref<P>()

  // 定时器
  let timer: ReturnType<typeof setTimeout> | null = null
  let retryTimer: ReturnType<typeof setTimeout> | null = null
  let currentRetry = 0

  // 执行请求
  const execute = async (...args: P): Promise<T> => {
    state.loading = true
    state.error = null
    state.success = false
    paramsCache.value = args

    try {
      const data = await service(...args)
      state.data = data
      state.success = true

      // 成功回调
      options.onSuccess?.(data, args)

      // 重置重试计数
      currentRetry = 0

      return data
    } catch (error) {
      state.error = error as Error
      state.success = false

      // 错误回调
      options.onError?.(error as Error, args)

      // 重试逻辑
      if (currentRetry < (options.retryCount || 0)) {
        currentRetry++
        retryTimer = setTimeout(() => {
          execute(...args)
        }, options.retryDelay || 1000)
      }

      throw error
    } finally {
      state.loading = false
      options.onComplete?.(args)
    }
  }

  // 刷新
  const refresh = () => {
    if (paramsCache.value) {
      return execute(...paramsCache.value)
    }
  }

  // 重置
  const reset = () => {
    state.data = options.initialData || null
    state.loading = false
    state.error = null
    state.success = false
    currentRetry = 0

    // 清除定时器
    if (timer) {
      clearTimeout(timer)
      timer = null
    }
    if (retryTimer) {
      clearTimeout(retryTimer)
      retryTimer = null
    }
  }

  // 轮询
  const startPolling = (interval?: number) => {
    stopPolling()
    const pollingInterval = interval || options.pollingInterval
    if (pollingInterval) {
      timer = setInterval(() => {
        if (paramsCache.value) {
          execute(...paramsCache.value)
        }
      }, pollingInterval)
    }
  }

  const stopPolling = () => {
    if (timer) {
      clearInterval(timer)
      timer = null
    }
  }

  // 取消请求
  const cancel = () => {
    reset()
    stopPolling()
  }

  // 监听依赖变化
  if (options.refreshDeps) {
    watch(
      options.refreshDeps,
      () => {
        if (paramsCache.value) {
          execute(...paramsCache.value)
        }
      },
      { deep: true }
    )
  }

  // 立即执行
  if (!options.manual && options.immediate !== false) {
    // 对于没有参数的请求，需要传递空数组
    execute([] as unknown as P)
  }

  // 组件卸载时清理
  onUnmounted(() => {
    cancel()
  })

  return {
    // 状态
    ...toRefs(state),

    // 方法
    execute,
    refresh,
    reset,
    cancel,
    startPolling,
    stopPolling,
  }
}
```

### useFetch
```typescript
// src/composables/useFetch.ts
import { ref, computed, watch } from 'vue'
import { http } from '@/api/request'

interface FetchOptions {
  // 查询参数
  params?: Record<string, any>
  // 请求体
  data?: any
  // 立即执行
  immediate?: boolean
  // 防抖延迟
  debounceWait?: number
  // 节流延迟
  throttleWait?: number
  // 缓存
  cache?: boolean
  // 缓存时间
  cacheTime?: number
  // 依赖
  ready?: Ref<boolean>
}

export function useFetch<T = any>(
  url: string,
  options: FetchOptions = {}
) {
  // 状态
  const data = ref<T | null>(null)
  const loading = ref(false)
  const error = ref<Error | null>(null)
  const success = ref(false)

  // 缓存
  const cache = new Map<string, { data: T; timestamp: number }>()
  const getCachedData = (key: string) => {
    const cached = cache.get(key)
    if (cached && Date.now() - cached.timestamp < (options.cacheTime || 300000)) {
      return cached.data
    }
    return null
  }
  const setCachedData = (key: string, value: T) => {
    if (options.cache) {
      cache.set(key, { data: value, timestamp: Date.now() })
    }
  }

  // 执行 GET 请求
  const get = async (overrideOptions?: Partial<FetchOptions>) => {
    const finalOptions = { ...options, ...overrideOptions }

    // 检查准备状态
    if (finalOptions.ready?.value === false) {
      return
    }

    // 检查缓存
    const cacheKey = JSON.stringify({ url, params: finalOptions.params })
    const cachedData = getCachedData(cacheKey)
    if (cachedData) {
      data.value = cachedData
      success.value = true
      return cachedData
    }

    loading.value = true
    error.value = null
    success.value = false

    try {
      const res = await http.get<T>(url, finalOptions.params)
      data.value = res.data
      success.value = true

      // 缓存数据
      setCachedData(cacheKey, res.data)

      return res.data
    } catch (err: any) {
      error.value = err
      success.value = false
      throw err
    } finally {
      loading.value = false
    }
  }

  // 执行 POST 请求
  const post = async (data?: any, overrideOptions?: Partial<FetchOptions>) => {
    loading.value = true
    error.value = null
    success.value = false

    try {
      const res = await http.post<T>(url, data, {
        params: options.params,
        ...overrideOptions,
      })
      data.value = res.data
      success.value = true
      return res.data
    } catch (err: any) {
      error.value = err
      success.value = false
      throw err
    } finally {
      loading.value = false
    }
  }

  // 执行 PUT 请求
  const put = async (data?: any, overrideOptions?: Partial<FetchOptions>) => {
    loading.value = true
    error.value = null
    success.value = false

    try {
      const res = await http.put<T>(url, data, {
        params: options.params,
        ...overrideOptions,
      })
      data.value = res.data
      success.value = true
      return res.data
    } catch (err: any) {
      error.value = err
      success.value = false
      throw err
    } finally {
      loading.value = false
    }
  }

  // 执行 DELETE 请求
  const del = async (overrideOptions?: Partial<FetchOptions>) => {
    loading.value = true
    error.value = null
    success.value = false

    try {
      const res = await http.delete<T>(url, options.params, overrideOptions)
      data.value = res.data
      success.value = true
      return res.data
    } catch (err: any) {
      error.value = err
      success.value = false
      throw err
    } finally {
      loading.value = false
    }
  }

  // 刷新
  const refresh = () => {
    return get()
  }

  // 重置
  const reset = () => {
    data.value = null
    loading.value = false
    error.value = null
    success.value = false
  }

  // 立即执行
  if (options.immediate) {
    get()
  }

  return {
    data,
    loading,
    error,
    success,
    get,
    post,
    put,
    delete: del,
    refresh,
    reset,
  }
}
```

## 3. 数据管理

### 表格数据
```typescript
// src/composables/useTableData.ts
interface TableDataOptions<T, P extends Record<string, any> = {}> {
  // API 函数
  fetch: (params: P & { page: number; size: number }) => Promise<PageResponse<T>>
  // 初始参数
  initialParams?: P
  // 默认页大小
  defaultPageSize?: number
  // 立即加载
  immediate?: boolean
  // 选择配置
  selection?: {
    type: 'checkbox' | 'radio'
    defaultSelected?: T[]
    onChange?: (selected: T[]) => void
  }
}

export function useTableData<T extends { id: ID }, P extends Record<string, any> = {}>(
  options: TableDataOptions<T, P>
) {
  // 分页信息
  const pagination = reactive({
    current: 1,
    pageSize: options.defaultPageSize || 20,
    total: 0,
  })

  // 数据和状态
  const data = ref<T[]>([])
  const loading = ref(false)
  const error = ref<Error | null>(null)

  // 查询参数
  const searchParams = ref<P>({ ...options.initialParams } as P)

  // 选择状态
  const selectedRows = ref<T[]>(options.selection?.defaultSelected || [])
  const selectedRowKeys = ref<ID[]>([])
  const indeterminate = ref(false)
  const selectAll = ref(false)

  // 构建请求参数
  const buildParams = () => {
    return {
      ...searchParams.value,
      page: pagination.current,
      size: pagination.pageSize,
    }
  }

  // 加载数据
  const load = async (resetPage = false) => {
    if (resetPage) {
      pagination.current = 1
    }

    loading.value = true
    error.value = null

    try {
      const params = buildParams()
      const result = await options.fetch(params as any)

      data.value = result.list
      pagination.total = result.total
    } catch (err) {
      error.value = err as Error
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
    searchParams.value = { ...options.initialParams } as P
    pagination.current = 1
    selectedRows.value = []
    selectedRowKeys.value = []
    load(true)
  }

  // 搜索
  const search = (params: Partial<P>) => {
    Object.assign(searchParams.value, params)
    load(true)
  }

  // 分页变化
  const handlePageChange = (page: number) => {
    pagination.current = page
    load(false)
  }

  const handleSizeChange = (size: number) => {
    pagination.pageSize = size
    pagination.current = 1
    load(false)
  }

  // 选择相关
  const updateSelection = (rows: T[]) => {
    selectedRows.value = rows
    selectedRowKeys.value = rows.map(row => row.id)

    // 更新全选状态
    if (data.value.length === 0) {
      selectAll.value = false
      indeterminate.value = false
    } else if (selectedRows.value.length === 0) {
      selectAll.value = false
      indeterminate.value = false
    } else if (selectedRows.value.length === data.value.length) {
      selectAll.value = true
      indeterminate.value = false
    } else {
      selectAll.value = false
      indeterminate.value = true
    }

    options.selection?.onChange?.(rows)
  }

  const handleSelectAll = (checked: boolean) => {
    if (checked) {
      updateSelection([...data.value])
    } else {
      updateSelection([])
    }
  }

  const handleSelect = (row: T, checked: boolean) => {
    const newSelection = checked
      ? [...selectedRows.value, row]
      : selectedRows.value.filter(r => r.id !== row.id)
    updateSelection(newSelection)
  }

  // 获取选中的 ID
  const getSelectedIds = () => {
    return selectedRows.value.map(row => row.id)
  }

  // 清除选择
  const clearSelection = () => {
    updateSelection([])
  }

  // 批量操作
  const batchDelete = async () => {
    if (selectedRows.value.length === 0) {
      ElMessage.warning('请选择要删除的数据')
      return
    }

    try {
      // 调用删除接口
      await userApi.batchDelete(getSelectedIds())

      ElMessage.success('删除成功')
      clearSelection()
      refresh()
    } catch (error) {
      console.error('批量删除失败:', error)
    }
  }

  // 立即加载
  if (options.immediate !== false) {
    load()
  }

  return {
    // 数据
    data,
    loading,
    error,

    // 分页
    pagination,
    searchParams,

    // 选择
    selectedRows,
    selectedRowKeys,
    selectAll,
    indeterminate,

    // 方法
    load,
    refresh,
    reset,
    search,
    handlePageChange,
    handleSizeChange,
    handleSelectAll,
    handleSelect,
    updateSelection,
    getSelectedIds,
    clearSelection,
    batchDelete,
  }
}
```

## 4. 最佳实践

### 1. 错误处理
- 统一的错误拦截
- 友好的错误提示
- 错误重试机制
- 错误日志记录

### 2. 加载状态
- 请求加载状态
- 局部加载提示
- 防止重复提交
- 加载动画反馈

### 3. 缓存策略
- 内存缓存
- 持久化缓存
- 缓存过期管理
- 缓存更新机制

### 4. 数据同步
- 轮询更新
- WebSocket 实时更新
- 手动刷新
- 自动刷新

### 5. 性能优化
- 请求防抖
- 请求节流
- 并发控制
- 数据预加载

违反这些规则的代码将不会被接受！