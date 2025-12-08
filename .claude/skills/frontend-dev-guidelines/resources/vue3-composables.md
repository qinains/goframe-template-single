# Vue3 Composables 最佳实践

## 核心原则

- **组合优于继承**：使用组合式API复用逻辑
- **响应式优先**：充分利用Vue3的响应式系统
- **类型安全**：使用TypeScript确保类型安全
- **生命周期管理**：正确处理组件和资源的生命周期
- **性能优化**：避免不必要的计算和渲染

## 1. 核心Composables

### useRequest - 数据请求
```typescript
// src/composables/useRequest.ts
import { ref, reactive } from 'vue'

interface RequestOptions<T> {
  // 立即执行
  immediate?: boolean
  // 初始数据
  initialData?: T
  // 成功回调
  onSuccess?: (data: T) => void
  // 错误回调
  onError?: (error: Error) => void
  // 完成回调
  onComplete?: () => void
  // 重试次数
  retryCount?: number
  // 重试延迟
  retryDelay?: number
}

interface RequestState<T> {
  data: T | null
  loading: boolean
  error: Error | null
  success: boolean
}

export function useRequest<T = any>(
  service: (...args: any[]) => Promise<T>,
  options: RequestOptions<T> = {}
) {
  // 状态
  const state = reactive<RequestState<T>>({
    data: options.initialData || null,
    loading: false,
    error: null,
    success: false,
  })

  // 当前重试次数
  let currentRetry = 0

  // 执行请求
  const execute = async (...args: any[]): Promise<T> => {
    state.loading = true
    state.error = null
    state.success = false

    try {
      const data = await service(...args)
      state.data = data
      state.success = true

      // 成功回调
      options.onSuccess?.(data)

      // 重置重试计数
      currentRetry = 0

      return data
    } catch (error) {
      state.error = error as Error
      state.success = false

      // 错误回调
      options.onError?.(error as Error)

      // 重试逻辑
      if (currentRetry < (options.retryCount || 0)) {
        currentRetry++
        setTimeout(() => {
          execute(...args)
        }, options.retryDelay || 1000)
      }

      throw error
    } finally {
      state.loading = false
      options.onComplete?.()
    }
  }

  // 重置
  const reset = () => {
    state.data = options.initialData || null
    state.loading = false
    state.error = null
    state.success = false
    currentRetry = 0
  }

  // 刷新
  const refresh = (...args: any[]) => {
    return execute(...args)
  }

  // 立即执行
  if (options.immediate) {
    execute()
  }

  return {
    // 状态
    ...toRefs(state),

    // 方法
    execute,
    reset,
    refresh,
  }
}
```

### useFetch - HTTP请求
```typescript
// src/composables/useFetch.ts
import { ref, computed } from 'vue'
import { http, type ApiResponse } from '@/api/request'

interface FetchOptions {
  // 请求配置
  immediate?: boolean
  // 请求参数
  params?: Record<string, any>
  // 请求体
  data?: any
  // 请求头
  headers?: Record<string, string>
  // 超时时间
  timeout?: number
  // 请求缓存
  cache?: boolean
  // 缓存时间（毫秒）
  cacheTime?: number
}

interface FetchState<T> {
  data: T | null
  loading: boolean
  error: string | null
  success: boolean
}

export function useFetch<T = any>(
  url: string,
  options: FetchOptions = {}
) {
  // 状态
  const state = ref<FetchState<T>>({
    data: null,
    loading: false,
    error: null,
    success: false,
  })

  // 缓存
  const cache = new Map<string, { data: T; timestamp: number }>()

  // 获取缓存数据
  const getCachedData = (key: string) => {
    const cached = cache.get(key)
    if (cached && Date.now() - cached.timestamp < (options.cacheTime || 300000)) {
      return cached.data
    }
    return null
  }

  // 设置缓存
  const setCachedData = (key: string, data: T) => {
    if (options.cache) {
      cache.set(key, { data, timestamp: Date.now() })
    }
  }

  // 执行请求
  const execute = async (overrideOptions?: Partial<FetchOptions>) => {
    // 合并选项
    const finalOptions = { ...options, ...overrideOptions }

    // 检查缓存
    const cacheKey = JSON.stringify({ url, params: finalOptions.params })
    const cachedData = getCachedData(cacheKey)
    if (cachedData) {
      state.value.data = cachedData
      state.value.success = true
      return cachedData
    }

    // 开始请求
    state.value.loading = true
    state.value.error = null
    state.value.success = false

    try {
      const res = await http.get<T>(url, finalOptions.params)

      state.value.data = res.data
      state.value.success = true

      // 缓存数据
      setCachedData(cacheKey, res.data)

      return res.data
    } catch (error: any) {
      state.value.error = error.message || '请求失败'
      state.value.success = false
      throw error
    } finally {
      state.value.loading = false
    }
  }

  // POST请求
  const post = async (data?: any, overrideOptions?: Partial<FetchOptions>) => {
    state.value.loading = true
    state.value.error = null

    try {
      const res = await http.post<ApiResponse<T>>(url, data, {
        headers: options.headers,
        ...overrideOptions,
      })

      state.value.data = res.data
      state.value.success = true

      return res.data
    } catch (error: any) {
      state.value.error = error.message || '请求失败'
      state.value.success = false
      throw error
    } finally {
      state.value.loading = false
    }
  }

  // PUT请求
  const put = async (data?: any, overrideOptions?: Partial<FetchOptions>) => {
    state.value.loading = true
    state.value.error = null

    try {
      const res = await http.put<ApiResponse<T>>(url, data, {
        headers: options.headers,
        ...overrideOptions,
      })

      state.value.data = res.data
      state.value.success = true

      return res.data
    } catch (error: any) {
      state.value.error = error.message || '请求失败'
      state.value.success = false
      throw error
    } finally {
      state.value.loading = false
    }
  }

  // DELETE请求
  const del = async (overrideOptions?: Partial<FetchOptions>) => {
    state.value.loading = true
    state.value.error = null

    try {
      const res = await http.delete<ApiResponse<T>>(url, {
        headers: options.headers,
        ...overrideOptions,
      })

      state.value.data = res.data
      state.value.success = true

      return res.data
    } catch (error: any) {
      state.value.error = error.message || '请求失败'
      state.value.success = false
      throw error
    } finally {
      state.value.loading = false
    }
  }

  // 立即执行
  if (options.immediate) {
    execute()
  }

  return {
    // 状态
    data: computed(() => state.value.data),
    loading: computed(() => state.value.loading),
    error: computed(() => state.value.error),
    success: computed(() => state.value.success),

    // 方法
    execute,
    post,
    put,
    delete: del,
  }
}
```

### useLocalStorage - 本地存储
```typescript
// src/composables/useLocalStorage.ts
import { ref, watch, computed } from 'vue'
import type { Ref } from 'vue'

export function useLocalStorage<T>(
  key: string,
  defaultValue: T,
  options: {
    serializer?: {
      read: (value: string) => T
      write: (value: T) => string
    }
    deep?: boolean
  } = {}
) {
  // 默认序列化器
  const serializer = {
    read: (value: string) => {
      try {
        return JSON.parse(value)
      } catch {
        return value
      }
    },
    write: (value: T) => JSON.stringify(value),
    ...options.serializer,
  }

  // 读取初始值
  const read = (): T => {
    try {
      const value = localStorage.getItem(key)
      return value ? serializer.read(value) : defaultValue
    } catch {
      return defaultValue
    }
  }

  // 创建响应式引用
  const storedValue = ref<T>(read())

  // 监听变化
  watch(
    storedValue,
    (value) => {
      try {
        localStorage.setItem(key, serializer.write(value))
      } catch (error) {
        console.error('Failed to save to localStorage:', error)
      }
    },
    {
      deep: options.deep,
    }
  )

  // 清除
  const clear = () => {
    localStorage.removeItem(key)
    storedValue.value = defaultValue
  }

  // 监听其他窗口的变化
  const handleStorageChange = (e: StorageEvent) => {
    if (e.key === key && e.newValue !== null) {
      storedValue.value = serializer.read(e.newValue)
    } else if (e.key === key && e.newValue === null) {
      storedValue.value = defaultValue
    }
  }

  window.addEventListener('storage', handleStorageChange)

  // 返回
  return {
    value: storedValue,
    clear,
  }
}

// 使用示例
const { value: theme } = useLocalStorage('theme', 'light')
const { value: settings } = useLocalStorage('app-settings', { language: 'zh-CN' })
```

### useDebounce - 防抖
```typescript
// src/composables/useDebounce.ts
import { ref, watch, unref, onUnmounted } from 'vue'

export function useDebounce<T>(
  value: Ref<T> | T,
  delay: number
): Ref<T> {
  const debouncedValue = ref(unref(value)) as Ref<T>
  let timer: ReturnType<typeof setTimeout> | null = null

  const update = (newValue: T) => {
    if (timer) clearTimeout(timer)
    timer = setTimeout(() => {
      debouncedValue.value = newValue
    }, delay)
  }

  // 监听值变化
  if (typeof value === 'object' && 'value' in value) {
    watch(value, (newValue) => {
      update(newValue)
    }, { deep: true })
  } else {
    update(value as T)
  }

  // 清理
  onUnmounted(() => {
    if (timer) clearTimeout(timer)
  })

  return debouncedValue
}

// 防抖函数
export function useDebounceFn<T extends (...args: any[]) => any>(
  fn: T,
  delay: number
): T {
  let timer: ReturnType<typeof setTimeout> | null = null

  const debouncedFn = ((...args: Parameters<T>) => {
    if (timer) clearTimeout(timer)
    timer = setTimeout(() => {
      fn(...args)
    }, delay)
  }) as T

  // 立即执行
  debouncedFn.flush = () => {
    if (timer) {
      clearTimeout(timer)
      timer = null
      fn(...(args as any))
    }
  }

  // 取消
  debouncedFn.cancel = () => {
    if (timer) {
      clearTimeout(timer)
      timer = null
    }
  }

  // 清理
  onUnmounted(() => {
    debouncedFn.cancel()
  })

  return debouncedFn
}
```

### useThrottle - 节流
```typescript
// src/composables/useThrottle.ts
import { ref, watch, unref, onUnmounted } from 'vue'

export function useThrottle<T>(
  value: Ref<T> | T,
  delay: number
): Ref<T> {
  const throttledValue = ref(unref(value)) as Ref<T>
  let lastCall = 0
  let timer: ReturnType<typeof setTimeout> | null = null

  const update = (newValue: T) => {
    const now = Date.now()
    const remaining = delay - (now - lastCall)

    if (remaining <= 0 || remaining > delay) {
      if (timer) {
        clearTimeout(timer)
        timer = null
      }
      lastCall = now
      throttledValue.value = newValue
    } else if (!timer) {
      timer = setTimeout(() => {
        lastCall = Date.now()
        timer = null
        throttledValue.value = newValue
      }, remaining)
    }
  }

  // 监听值变化
  if (typeof value === 'object' && 'value' in value) {
    watch(value, (newValue) => {
      update(newValue)
    }, { deep: true })
  } else {
    update(value as T)
  }

  // 清理
  onUnmounted(() => {
    if (timer) clearTimeout(timer)
  })

  return throttledValue
}

// 节流函数
export function useThrottleFn<T extends (...args: any[]) => any>(
  fn: T,
  delay: number,
  options: {
    leading?: boolean // 是否在开始时调用
    trailing?: boolean // 是否在结束时调用
  } = {}
): T {
  let lastCall = 0
  let timer: ReturnType<typeof setTimeout> | null = null
  let lastArgs: Parameters<T> | null = null

  const invokeFn = (args: Parameters<T>) => {
    fn(...args)
    lastCall = Date.now()
  }

  const throttledFn = ((...args: Parameters<T>) => {
    const now = Date.now()
    const remaining = delay - (now - lastCall)

    // 保存最新的参数
    lastArgs = args

    // 开始时调用
    if (options.leading && !timer) {
      invokeFn(args)
      return
    }

    if (remaining <= 0 || remaining > delay) {
      if (timer) {
        clearTimeout(timer)
        timer = null
      }
      if (options.leading) {
        invokeFn(args)
      }
    } else if (!timer && options.trailing) {
      timer = setTimeout(() => {
        if (options.trailing && lastArgs) {
          invokeFn(lastArgs)
        }
        timer = null
        lastArgs = null
      }, remaining)
    }
  }) as T

  // 清理
  onUnmounted(() => {
    if (timer) {
      clearTimeout(timer)
      timer = null
    }
  })

  return throttledFn
}
```

### useIntersectionObserver - 交叉观察器
```typescript
// src/composables/useIntersectionObserver.ts
import { ref, onMounted, onUnmounted } from 'vue'

export function useIntersectionObserver(
  target: Ref<HTMLElement | null>,
  callback: (entries: IntersectionObserverEntry[]) => void,
  options: IntersectionObserverInit = {}
) {
  const isSupported = ref(false)
  let observer: IntersectionObserver | null = null

  // 创建观察器
  const createObserver = () => {
    if (!window.IntersectionObserver) {
      isSupported.value = false
      return
    }

    isSupported.value = true
    observer = new IntersectionObserver(callback, options)

    // 观察目标
    if (target.value) {
      observer.observe(target.value)
    }
  }

  // 停止观察
  const stop = () => {
    if (observer) {
      observer.disconnect()
      observer = null
    }
  }

  // 监听目标变化
  const watchTarget = () => {
    if (!observer) return

    // 先停止观察
    observer.disconnect()

    // 观察新目标
    if (target.value) {
      observer.observe(target.value)
    }
  }

  // 监听目标变化
  watch(target, watchTarget)

  onMounted(createObserver)
  onUnmounted(stop)

  return {
    isSupported,
    stop,
  }
}

// 无限滚动
export function useInfiniteScroll(
  loadMore: () => Promise<void>,
  options: {
    threshold?: number
    distance?: number
    disabled?: Ref<boolean>
  } = {}
) {
  const target = ref<HTMLElement | null>(null)
  const loading = ref(false)
  const finished = ref(false)

  const { stop } = useIntersectionObserver(
    target,
    async ([entry]) => {
      if (
        entry.isIntersecting &&
        !loading.value &&
        !finished.value &&
        !options.disabled?.value
      ) {
        loading.value = true

        try {
          await loadMore()
        } finally {
          loading.value = false
        }
      }
    },
    {
      threshold: options.threshold || 0,
      rootMargin: `${options.distance || 100}px`,
    }
  )

  return {
    target,
    loading,
    finished,
    stop,
  }
}

// 图片懒加载
export function useLazyLoad(
  src: Ref<string>,
  options: {
    threshold?: number
    placeholder?: string
  } = {}
) {
  const target = ref<HTMLElement | null>(null)
  const loaded = ref(false)
  const error = ref(false)
  const currentSrc = ref(options.placeholder || '')

  const { stop } = useIntersectionObserver(
    target,
    async ([entry]) => {
      if (entry.isIntersecting && !loaded.value) {
        try {
          const img = new Image()
          img.src = src.value

          await new Promise((resolve, reject) => {
            img.onload = resolve
            img.onerror = reject
          })

          currentSrc.value = src.value
          loaded.value = true
        } catch {
          error.value = true
          currentSrc.value = options.placeholder || ''
        }

        // 停止观察
        stop()
      }
    },
    {
      threshold: options.threshold || 0,
    }
  )

  return {
    target,
    currentSrc,
    loaded,
    error,
  }
}
```

## 2. 高级Composables

### useVirtualList - 虚拟列表
```typescript
// src/composables/useVirtualList.ts
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'

export interface VirtualListOptions {
  // 列表数据
  list: any[]
  // 容器高度
  containerHeight: number
  // 项目高度
  itemHeight: number
  // 缓冲区大小（渲染额外的项目数）
  bufferSize?: number
  // 获取项目key
  getItemKey?: (item: any, index: number) => any
}

export function useVirtualList(options: VirtualListOptions) {
  // 滚动位置
  const scrollTop = ref(0)
  const containerRef = ref<HTMLElement>()

  // 缓冲区大小
  const bufferSize = options.bufferSize || 5

  // 计算可见范围
  const visibleRange = computed(() => {
    const startIndex = Math.max(
      0,
      Math.floor(scrollTop.value / options.itemHeight) - bufferSize
    )
    const endIndex = Math.min(
      options.list.length - 1,
      Math.ceil((scrollTop.value + options.containerHeight) / options.itemHeight) + bufferSize
    )
    return { startIndex, endIndex }
  })

  // 可见项目
  const visibleItems = computed(() => {
    const { startIndex, endIndex } = visibleRange.value
    return options.list.slice(startIndex, endIndex + 1).map((item, index) => {
      const originalIndex = startIndex + index
      return {
        item,
        index: originalIndex,
        key: options.getItemKey
          ? options.getItemKey(item, originalIndex)
          : originalIndex,
        style: {
          position: 'absolute' as const,
          top: `${originalIndex * options.itemHeight}px`,
          height: `${options.itemHeight}px`,
          width: '100%',
        },
      }
    })
  })

  // 总高度
  const totalHeight = computed(() => {
    return options.list.length * options.itemHeight
  })

  // 处理滚动
  const handleScroll = (e: Event) => {
    scrollTop.value = (e.target as HTMLElement).scrollTop
  }

  // 滚动到指定索引
  const scrollToIndex = (index: number, alignment: 'start' | 'center' | 'end' = 'start') => {
    if (!containerRef.value) return

    const itemTop = index * options.itemHeight
    let scrollTop = itemTop

    switch (alignment) {
      case 'center':
        scrollTop = itemTop - (options.containerHeight - options.itemHeight) / 2
        break
      case 'end':
        scrollTop = itemTop - options.containerHeight + options.itemHeight
        break
    }

    scrollTop = Math.max(0, Math.min(scrollTop, totalHeight.value - options.containerHeight))
    containerRef.value.scrollTop = scrollTop
  }

  // 滚动到指定项目
  const scrollToItem = (item: any, alignment: 'start' | 'center' | 'end' = 'start') => {
    const index = options.list.indexOf(item)
    if (index > -1) {
      scrollToIndex(index, alignment)
    }
  }

  // 监听数据变化
  watch(
    () => options.list.length,
    () => {
      // 如果数据变化，调整滚动位置
      if (scrollTop.value > totalHeight.value - options.containerHeight) {
        scrollTop.value = Math.max(0, totalHeight.value - options.containerHeight)
      }
    }
  )

  // 生命周期
  onMounted(() => {
    containerRef.value?.addEventListener('scroll', handleScroll)
  })

  onUnmounted(() => {
    containerRef.value?.removeEventListener('scroll', handleScroll)
  })

  return {
    // DOM引用
    containerRef,

    // 数据
    visibleItems,
    totalHeight,

    // 方法
    scrollToIndex,
    scrollToItem,
  }
}
```

### useDraggable - 拖拽
```typescript
// src/composables/useDraggable.ts
import { ref, onMounted, onUnmounted } from 'vue'

export interface DraggableOptions {
  // 初始位置
  initialValue?: { x: number; y: number }
  // 边界
  bounds?: {
    left?: number
    right?: number
    top?: number
    bottom?: number
  }
  // 拖拽手柄
  handle?: string
  // 是否限制在容器内
  container?: Ref<HTMLElement | null>
  // 开始拖拽回调
  onDragStart?: (position: { x: number; y: number }) => void
  // 拖拽中回调
  onDrag?: (position: { x: number; y: number }) => void
  // 结束拖拽回调
  onDragEnd?: (position: { x: number; y: number }) => void
}

export function useDraggable(target: Ref<HTMLElement | null>, options: DraggableOptions = {}) {
  // 位置
  const position = ref(options.initialValue || { x: 0, y: 0 })
  const dragging = ref(false)

  // 开始位置
  let startPos = { x: 0, y: 0 }
  let startMousePos = { x: 0, y: 0 }

  // 获取边界
  const getBounds = () => {
    const bounds = {
      left: 0,
      right: window.innerWidth,
      top: 0,
      bottom: window.innerHeight,
      ...options.bounds,
    }

    if (options.container?.value) {
      const rect = options.container.value.getBoundingClientRect()
      bounds.left = rect.left
      bounds.right = rect.right
      bounds.top = rect.top
      bounds.bottom = rect.bottom
    }

    return bounds
  }

  // 获取元素初始位置
  const getInitialPosition = () => {
    if (!target.value) return { x: 0, y: 0 }

    const rect = target.value.getBoundingClientRect()
    return {
      x: rect.left,
      y: rect.top,
    }
  }

  // 限制位置在边界内
  const constrainPosition = (pos: { x: number; y: number }) => {
    const bounds = getBounds()
    const elementSize = target.value ? {
      width: target.value.offsetWidth,
      height: target.value.offsetHeight,
    } : { width: 0, height: 0 }

    return {
      x: Math.max(bounds.left, Math.min(pos.x, bounds.right - elementSize.width)),
      y: Math.max(bounds.top, Math.min(pos.y, bounds.bottom - elementSize.height)),
    }
  }

  // 更新位置
  const updatePosition = (clientX: number, clientY: number) => {
    const deltaX = clientX - startMousePos.x
    const deltaY = clientY - startMousePos.y

    const newPos = {
      x: startPos.x + deltaX,
      y: startPos.y + deltaY,
    }

    // 限制在边界内
    const constrainedPos = constrainPosition(newPos)
    position.value = constrainedPos

    // 更新元素位置
    if (target.value) {
      target.value.style.transform = `translate(${constrainedPos.x}px, ${constrainedPos.y}px)`
    }

    options.onDrag?.(constrainedPos)
  }

  // 处理鼠标按下
  const handleMouseDown = (e: MouseEvent) => {
    // 检查是否按下手柄
    if (options.handle && !e.target.closest(options.handle)) {
      return
    }

    e.preventDefault()
    dragging.value = true

    // 记录起始位置
    startPos = { ...position.value }
    startMousePos = { x: e.clientX, y: e.clientY }

    options.onDragStart?.(position.value)

    // 添加事件监听
    document.addEventListener('mousemove', handleMouseMove)
    document.addEventListener('mouseup', handleMouseUp)
  }

  // 处理鼠标移动
  const handleMouseMove = (e: MouseEvent) => {
    if (!dragging.value) return

    updatePosition(e.clientX, e.clientY)
  }

  // 处理鼠标释放
  const handleMouseUp = (e: MouseEvent) => {
    if (!dragging.value) return

    dragging.value = false

    updatePosition(e.clientX, e.clientY)

    options.onDragEnd?.(position.value)

    // 移除事件监听
    document.removeEventListener('mousemove', handleMouseMove)
    document.removeEventListener('mouseup', handleMouseUp)
  }

  // 生命周期
  onMounted(() => {
    if (target.value) {
      // 设置初始位置
      if (options.initialValue) {
        position.value = options.initialValue
        target.value.style.transform = `translate(${position.value.x}px, ${position.value.y}px)`
      } else {
        const rect = target.value.getBoundingClientRect()
        position.value = { x: rect.left, y: rect.top }
      }

      // 设置样式
      target.value.style.position = 'absolute'
      target.value.style.cursor = 'move'
      target.value.style.userSelect = 'none'

      // 添加事件监听
      target.value.addEventListener('mousedown', handleMouseDown)
    }
  })

  onUnmounted(() => {
    document.removeEventListener('mousemove', handleMouseMove)
    document.removeEventListener('mouseup', handleMouseUp)

    if (target.value) {
      target.value.removeEventListener('mousedown', handleMouseDown)
    }
  })

  return {
    position,
    dragging,
    reset: () => {
      position.value = options.initialValue || { x: 0, y: 0 }
      if (target.value) {
        target.value.style.transform = `translate(${position.value.x}px, ${position.value.y}px)`
      }
    },
  }
}
```

## 3. 实用工具Composables

### useClipboard - 剪贴板
```typescript
// src/composables/useClipboard.ts
import { ref } from 'vue'

export function useClipboard() {
  const copied = ref(false)
  const error = ref<string | null>(null)

  const copy = async (text: string) => {
    try {
      // 优先使用 Clipboard API
      if (navigator.clipboard) {
        await navigator.clipboard.writeText(text)
      } else {
        // 降级方案
        const textArea = document.createElement('textarea')
        textArea.value = text
        textArea.style.position = 'fixed'
        textArea.style.opacity = '0'
        document.body.appendChild(textArea)
        textArea.select()
        document.execCommand('copy')
        document.body.removeChild(textArea)
      }

      copied.value = true
      error.value = null

      // 2秒后重置
      setTimeout(() => {
        copied.value = false
      }, 2000)
    } catch (err) {
      error.value = '复制失败'
      copied.value = false
    }
  }

  return {
    copy,
    copied,
    error,
  }
}
```

### useCountdown - 倒计时
```typescript
// src/composables/useCountdown.ts
import { ref, computed, onUnmounted } from 'vue'

export function useCountdown(
  seconds: number,
  options: {
    interval?: number
    onEnd?: () => void
    onTick?: (remaining: number) => void
  } = {}
) {
  const remaining = ref(seconds)
  const running = ref(false)
  const interval = options.interval || 1000

  let timer: ReturnType<typeof setInterval> | null = null

  const isFinished = computed(() => remaining.value <= 0)

  const start = () => {
    if (running.value || isFinished.value) return

    running.value = true

    timer = setInterval(() => {
      remaining.value--

      options.onTick?.(remaining.value)

      if (remaining.value <= 0) {
        stop()
        options.onEnd?.()
      }
    }, interval)
  }

  const stop = () => {
    running.value = false
    if (timer) {
      clearInterval(timer)
      timer = null
    }
  }

  const reset = (newSeconds?: number) => {
    stop()
    remaining.value = newSeconds !== undefined ? newSeconds : seconds
  }

  onUnmounted(() => {
    stop()
  })

  return {
    remaining,
    running,
    isFinished,
    start,
    stop,
    reset,
  }
}
```

## 4. 最佳实践

### 1. 命名规范
- 以 `use` 开头
- 使用动词或动词短语
- 遵循驼峰命名法
- 例如：`useRequest`、`useLocalStorage`、`useDraggable`

### 2. 参数设计
- 使用配置对象作为第二个参数
- 提供合理的默认值
- 支持响应式参数
- 使用 TypeScript 定义类型

### 3. 返回值设计
- 返回响应式数据（使用 `ref` 或 `reactive`）
- 返回操作方法
- 返回状态信息（loading、error 等）
- 使用 `toRefs` 保持响应式

### 4. 生命周期管理
- 在 `onUnmounted` 中清理资源
- 正确移除事件监听器
- 取消未完成的请求
- 清理定时器

### 5. 错误处理
- 提供错误状态
- 支持错误回调
- 记录错误日志
- 提供重试机制

### 6. 性能优化
- 避免不必要的计算
- 使用防抖节流
- 合理使用缓存
- 懒加载资源

违反这些规则的代码将不会被接受！