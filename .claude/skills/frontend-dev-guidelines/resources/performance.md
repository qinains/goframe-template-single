# Vue3 性能优化

## 核心原则

- **按需加载**：只加载当前需要的内容
- **缓存策略**：合理使用缓存减少重复计算
- **优化渲染**：避免不必要的重渲染
- **资源优化**：压缩和合并资源文件

## 1. 组件懒加载

### 路由懒加载
```typescript
// router/index.ts
import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  {
    path: '/',
    component: () => import('@/views/Home.vue'),
  },
  {
    path: '/about',
    component: () => import('@/views/About.vue'),
  },
  {
    path: '/users',
    component: () => import('@/views/users/index.vue'),
    children: [
      {
        path: 'create',
        component: () => import('@/views/users/Create.vue'),
      },
      {
        path: ':id',
        component: () => import('@/views/users/Detail.vue'),
      },
    ],
  },
]
```

### 异步组件
```vue
<!-- 使用 defineAsyncComponent -->
<template>
  <div>
    <Suspense>
      <AsyncComponent />
      <template #fallback>
        <div class="component-loading">
          <i class="i-loading animate-spin" />
          <span>组件加载中...</span>
        </div>
      </template>
    </Suspense>
  </div>
</template>

<script setup lang="ts">
import { defineAsyncComponent } from 'vue'

const AsyncComponent = defineAsyncComponent({
  loader: () => import('./HeavyComponent.vue'),
  loadingComponent: () => import('./LoadingSpinner.vue'),
  errorComponent: () => import('./ErrorComponent.vue'),
  delay: 200,
  timeout: 10000,
})
</script>
```

### 条件渲染
```vue
<template>
  <div>
    <!-- 使用 v-if 条件渲染 -->
    <HeavyComponent v-if="showComponent" />

    <!-- 或使用动态组件 -->
    <component :is="currentComponent" />
  </div>
</template>

<script setup lang="ts">
import { shallowRef, markRaw } from 'vue'

const showComponent = ref(false)
const currentComponent = shallowRef(null)

const loadComponent = async () => {
  if (currentComponent.value) return

  showComponent.value = true
  currentComponent.value = markRaw(defineAsyncComponent({
    loader: () => import('./HeavyComponent.vue'),
  }))
}
</script>
```

## 2. 虚拟滚动

### 大列表虚拟滚动
```vue
<!-- components/base/VirtualList.vue -->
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
        :key="item.key"
        class="virtual-list-item"
        :style="{ height: itemHeight + 'px' }"
      >
        <slot :item="item" :index="item.index" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
interface Props {
  items: any[]
  itemHeight: number
  containerHeight: number
  bufferSize?: number
  itemKey?: string | ((item: any) => any)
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

  return props.items.slice(startIndex, endIndex + 1).map((item, index) => {
    const originalIndex = startIndex + index
    const key = typeof props.itemKey === 'function'
      ? props.itemKey(item)
      : item[props.itemKey || 'id']

    return {
      key,
      index: originalIndex,
      data: item,
      style: {
        position: 'absolute',
        top: `${originalIndex * props.itemHeight}px`,
        left: '0',
        right: '0',
        height: `${props.itemHeight}px`,
      },
    }
  })
})

// 总高度
const totalHeight = computed(() => {
  return props.items.length * props.itemHeight
})

// 偏移量
const offsetY = computed(() => {
  const { startIndex } = visibleRange.value
  return startIndex * props.itemHeight
})

// 滚动处理
const handleScroll = (e: Event) => {
  const target = e.target as HTMLElement
  scrollTop.value = target.scrollTop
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
  const index = props.items.findIndex((i) => {
    const key = typeof props.itemKey === 'function'
      ? props.itemKey(i)
      : i[props.itemKey || 'id']
    return key === (typeof props.itemKey === 'function'
      ? props.itemKey(item)
      : item[props.itemKey || 'id'])
  })

  if (index > -1) {
    scrollToIndex(index)
  }
}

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

.virtual-list-phantom {
  @apply absolute left-0 right-0;
}

.virtual-list-content {
  @apply relative;
}
</style>
```

### 表格虚拟滚动
```vue
<!-- components/base/VirtualTable.vue -->
<template>
  <div class="virtual-table">
    <!-- 表头 -->
    <div class="table-header">
      <table class="table">
        <thead>
          <tr>
            <th
              v-for="column in columns"
              :key="column.key"
              :style="{ width: column.width + 'px' }"
              class="table-header-cell"
            >
              {{ column.title }}
            </th>
          </tr>
        </thead>
      </table>
    </div>

    <!-- 虚拟列表容器 -->
    <div
      ref="tableBodyRef"
      class="table-body"
      :style="{ height: containerHeight + 'px' }"
      @scroll="handleScroll"
    >
      <div class="table-phantom" :style="{ height: totalHeight + 'px' }" />
      <table class="table">
        <tbody>
          <tr
            v-for="row in visibleRows"
            :key="row.key"
            class="table-row"
            :style="{ height: rowHeight + 'px' }"
          >
            <td
              v-for="column in columns"
              :key="column.key"
              :style="{ width: column.width + 'px' }"
              class="table-cell"
            >
              <slot :name="column.key" :row="row.data" :column="column" />
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'

interface Column {
  key: string
  title: string
  width: number
  render?: (h: any, { row: any, column: Column }) => any
}

interface Props {
  columns: Column[]
  data: any[]
  rowHeight?: number
  containerHeight?: number
  bufferSize?: number
}

const props = withDefaults(defineProps<Props>(), {
  rowHeight: 50,
  containerHeight: 400,
  bufferSize: 10,
})

const tableBodyRef = ref<HTMLElement>()
const scrollTop = ref(0)

// 计算可见行
const visibleRows = computed(() => {
  const startIndex = Math.max(
    0,
    Math.floor(scrollTop.value / props.rowHeight) - props.bufferSize
  )
  const endIndex = Math.min(
    props.data.length - 1,
    Math.ceil((scrollTop.value + props.containerHeight) / props.rowHeight) + props.bufferSize
  )

  return props.data.slice(startIndex, endIndex + 1).map((row, index) => ({
    key: row.id || index,
    data: row,
    index: startIndex + index,
  }))
})

// 总高度
const totalHeight = computed(() => {
  return props.data.length * props.rowHeight
})

// 滚动处理
const handleScroll = (e: Event) => {
  const target = e.target as HTMLElement
  scrollTop.value = target.scrollTop
}
</script>

<style scoped>
.virtual-table {
  @apply border border-gray-200 rounded-lg overflow-hidden;
}

.table-header {
  @apply sticky top-0 z-10 bg-white;
}

.table-body {
  @apply overflow-auto;
}

.table-phantom {
  @apply absolute left-0 right-0;
}

.table {
  @apply w-full;
}

.table-header-cell,
.table-cell {
  @apply px-4 py-3 border-b border-gray-200 text-left;
}

.table-header-cell {
  @apply bg-gray-50 font-medium text-gray-900;
}
</style>
```

## 3. 图片优化

### 图片懒加载
```vue
<!-- components/base/LazyImage.vue -->
<template>
  <div class="lazy-image" :class="{ loaded, error }">
    <img
      v-if="!error"
      ref="imageRef"
      :src="loaded ? src : placeholder"
      :alt="alt"
      :class="imageClass"
      @load="handleLoad"
      @error="handleError"
      @click="handleClick"
    >

    <!-- 加载占位 -->
    <div v-if="!loaded && !error" class="image-placeholder">
      <i class="i-image text-gray-400" />
    </div>

    <!-- 错误占位 -->
    <div v-if="error" class="image-error">
      <i class="i-image-broken text-red-400" />
      <p v-if="showErrorText">图片加载失败</p>
    </div>
  </div>
</template>

<script setup lang="ts">
interface Props {
  src: string
  alt?: string
  placeholder?: string
  imageClass?: string
  showErrorText?: boolean
  intersectionOptions?: IntersectionObserverInit
}

const props = withDefaults(defineProps<Props>(), {
  showErrorText: true,
  placeholder: '/placeholder.png',
  intersectionOptions: {
    rootMargin: '50px',
  },
})

const imageRef = ref<HTMLImageElement>()
const loaded = ref(false)
const error = ref(false)
const observer = ref<IntersectionObserver | null>(null)

// 处理加载完成
const handleLoad = () => {
  loaded.value = true
  error.value = false
}

// 处理加载错误
const handleError = () => {
  error.value = true
  loaded.value = false
}

// 处理点击
const handleClick = () => {
  if (!loaded.value && !error.value) {
    imageRef.value?.click()
  }
}

// 使用 Intersection Observer 实现懒加载
onMounted(() => {
  if ('IntersectionObserver' in window) {
    observer.value = new IntersectionObserver((entries) => {
      entries.forEach((entry) => {
        if (entry.isIntersecting) {
          const img = entry.target as HTMLImageElement
          const src = img.dataset.src
          if (src) {
            img.src = src
          }
        }
      })
    }, props.intersectionOptions)

    if (imageRef.value) {
      observer.value.observe(imageRef.value)
    }
  }
})

onUnmounted(() => {
  if (observer.value) {
    observer.value.disconnect()
  }
})

// 设置图片源
watch(
  () => props.src,
  (newSrc) => {
    if (imageRef.value) {
      if (loaded.value || !newSrc) {
        imageRef.value.src = newSrc
      } else {
        imageRef.value.dataset.src = newSrc
      }
    }
  },
  { immediate: true }
)
</script>

<style scoped>
.lazy-image {
  @apply inline-block overflow-hidden rounded-lg;
}

.lazy-image.loaded img {
  @apply w-full h-full object-cover;
}

.image-placeholder,
.image-error {
  @apply w-full h-full flex flex-col items-center justify-center bg-gray-100;
}

.image-error {
  @apply bg-red-50;
}

.image-placeholder i,
.image-error i {
  @apply text-3xl;
}
</style>
```

### WebP 格式支持
```vue
<!-- utils/image.ts -->
export const isWebPSupported = (() => {
  const canvas = document.createElement('canvas')
  canvas.width = 1
  canvas.height = 1
  return canvas.toDataURL('image/webp').indexOf('data:image/webp') === 0
})()

export const getOptimalImageUrl = (url: string, options?: {
  width?: number
  height?: number
  format?: string
  quality?: number
}) => {
  // 如果不支持 WebP，使用默认格式
  if (!isWebPSupported && !options?.format) {
    return url
  }

  // 根据 URL 自动选择格式
  if (!options?.format) {
    if (url.includes('.jpg') || url.includes('.jpeg')) {
      // 尝试使用 WebP
      return url.replace(/\.(jpg|jpeg)$/i, '.webp')
    }
  }

  // 如果有明确的格式要求
  if (options?.format) {
    const extension = options.format.toLowerCase()
    const urlWithoutExt = url.replace(/\.[^.]+$/i, '')
    return `${urlWithoutExt}.${extension}`
  }

  return url
}
```

### 图片压缩和优化
```vue
<!-- utils/image-optimizer.ts -->
export class ImageOptimizer {
  private static compressImage(file: File, quality: number = 0.8): Promise<File> {
    return new Promise((resolve, reject) => {
      const canvas = document.createElement('canvas')
      const ctx = canvas.getContext('2d')
      const img = new Image()

      img.onload = () => {
        canvas.width = img.width
        canvas.height = img.height
        ctx.drawImage(img, 0, 0)

        canvas.toBlob((blob) => {
          if (blob) {
            resolve(new File([blob], file.name, { type: 'image/jpeg' }))
          } else {
            reject(new Error('压缩失败'))
          }
        }, 'image/jpeg', quality)
      }

      img.src = URL.createObjectURL(file)
      img.onerror = () => {
        URL.revokeObjectURL(img.src)
        reject(new Error('图片加载失败'))
      }
    })
  }

  static resizeImage(file: File, width: number, height: number): Promise<File> {
    return new Promise((resolve, reject) => {
      const canvas = document.createElement('canvas')
      const ctx = canvas.getContext('2d')
      const img = new Image()

      img.onload = () => {
        // 计算缩放比例
        const scale = Math.min(width / img.width, height / img.height)
        canvas.width = img.width * scale
        canvas.height = img.height * scale
        ctx.drawImage(img, 0, 0)

        canvas.toBlob((blob) => {
          if (blob) {
            resolve(new File([blob], file.name, { type: 'image/jpeg' }))
          } else {
            reject(new Error('调整大小失败'))
          }
        }, 'image/jpeg', 0.9)
      }

      img.src = URL.createObjectURL(file)
      img.onerror = () => {
        URL.revokeObjectURL(img.src)
        reject(new Error('图片加载失败'))
      }
    })
  }
}

// 使用示例
const optimizeImage = async (file: File) => {
  try {
    // 压缩图片
    const resizedFile = await ImageOptimizer.resizeImage(file, 800, 600)

    // 压缩图片质量
    const compressedFile = await ImageOptimizer.compressImage(resizedFile, 0.7)

    return compressedFile
  } catch (error) {
    console.error('图片优化失败:', error)
    return file
  }
}
```

## 4. 列表优化

### 列表分页
```vue
<template>
  <div>
    <!-- 数据列表 -->
    <div class="list-container">
      <div
        v-for="item in visibleItems"
        :key="item.id"
        class="list-item"
      >
        <slot name="item" :item="item" />
      </div>
    </div>

    <!-- 分页控件 -->
    <div v-if="total > 0" class="pagination">
      <span class="pagination-info">
        显示第 {{ (currentPage - 1) * pageSize + 1 }} -
        {{ Math.min(currentPage * pageSize, total) }} 条，
        共 {{ total }} 条
      </span>

      <button
        :disabled="currentPage <= 1"
        @click="changePage(currentPage - 1)"
      >
        上一页
      </button>

      <select
        v-model="pageSize"
        class="page-size-select"
        @change="changePageSize"
      >
        <option :value="10">10条/页</option>
        <option :value="20">20条/页</option>
        <option :value="50">50条/页</option>
        <option :value="100">100条/页</option>
      </select>

      <button
        :disabled="currentPage >= totalPages"
        @click="changePage(currentPage + 1)"
      >
        下一页
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
interface Props {
  items: any[]
  total: number
  pageSize?: number
  currentPage?: number
  onPageChange?: (page: number, pageSize: number) => void
}

const props = withDefaults(defineProps<Props>(), {
  pageSize: 20,
  currentPage: 1,
})

const emit = defineEmits<{
  'page-change': [page: number, pageSize: number]
}>()

// 计算属性
const totalPages = computed(() => {
  return Math.ceil(props.total / props.pageSize)
})

const visibleItems = computed(() => {
  const start = (props.currentPage - 1) * props.pageSize
  const end = start + props.pageSize
  return props.items.slice(start, end)
})

// 方法
const changePage = (page: number) => {
  if (page < 1 || page > totalPages.value) return

  emit('page-change', page, props.pageSize)
  props.onPageChange?.(0, page, props.pageSize)
}

const changePageSize = (event: Event) => {
  const newPageSize = parseInt((event.target as HTMLSelectElement).value)
  const newPage = 1

  emit('page-change', newPage, newPageSize)
  props.onPageChange?.(0, newPage, newPageSize)
}
</script>

<style scoped>
.pagination {
  @apply flex items-center justify-between mt-4;
}

.pagination-info {
  @apply text-sm text-gray-600;
}

.page-size-select {
  @apply mx-3 px-3 py-1 border border-gray-300 rounded-md text-sm;
}

button:disabled {
  @apply opacity-50 cursor-not-allowed;
}
</style>
```

### 无限滚动加载
```vue
<template>
  <div class="infinite-scroll-container">
    <div class="list-container">
      <div
        v-for="item in items"
        :key="item.id"
        class="list-item"
      >
        <slot name="item" :item="item" />
      </div>
    </div>

    <!-- 加载更多 -->
    <div v-if="loading" class="loading-more">
      <i class="i-loading animate-spin" />
      <span>加载中...</span>
    </div>

    <!-- 没有更多数据 -->
    <div v-if="!hasMore && !loading" class="no-more">
      <p>没有更多数据了</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'

interface Props {
  loadMore: () => Promise<any[]>
  hasMore?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  hasMore: true,
})

const items = ref([])
const loading = ref(false)
const page = ref(1)

// 加载更多数据
const loadMoreItems = async () => {
  if (loading.value || !props.hasMore) return

  loading.value = true

  try {
    const newItems = await props.loadMore()
    items.value.push(...newItems)
    page.value++
  } catch (error) {
    console.error('加载失败:', error)
  } finally {
    loading.value = false
  }
}

// 滚动监听
const handleScroll = () => {
  const { scrollTop, scrollHeight, clientHeight } = document.documentElement

  // 当滚动到底部 100px 时加载更多
  if (scrollTop + clientHeight >= scrollHeight - 100) {
    loadMoreItems()
  }
}

onMounted(() => {
  window.addEventListener('scroll', handleScroll)

  // 初始加载
  loadMoreItems()
})

onUnmounted(() => {
  window.removeEventListener('scroll', handleScroll)
})
</script>

<style scoped>
.infinite-scroll-container {
  @apply p-4;
}

.list-container {
  @apply space-y-4;
}

.loading-more,
.no-more {
  @apply text-center py-4 text-gray-500;
}

.loading-more i {
  @apply inline-block mr-2;
}
</style>
```

## 5. 计算属性优化

### 使用缓存
```vue
<script setup lang="ts">
import { computed, ref, shallowRef } from 'vue'

// 使用 computed 创建缓存的计算属性
const expensiveValue = computed(() => {
  // 复杂的计算逻辑
  return heavyCalculation(data.value)
})

// 使用 ref + 缓存变量
const cache = new Map()
const memoizedValue = ref(null)

const getValue = (key: string) => {
  if (cache.has(key)) {
    return cache.get(key)
  }

  const result = expensiveCalculation(key)
  cache.set(key, result)
  return result
}

// 使用 shallowRef 减少深层响应式
const shallowData = shallowRef({})
</script>
```

### 使用 v-memo
```vue
<template>
  <div>
    <!-- 只有当 dependencies 改变时才重新渲染 -->
    <ExpensiveComponent
      v-for="item in items"
      :key="item.id"
      :user="user"
      v-memo="[item.id, user.id]"
    />

    <!-- 复杂列表使用 v-memo -->
    <div
      v-for="item in items"
      :key="item.id"
      v-memo="item.id"
    >
      <ComplexComponent :data="item" />
    </div>
  </div>
</template>
```

### 避免不必要的响应式
```vue
<script setup lang="ts">
import { markRaw } from 'vue'

// 不需要响应式的数据使用 markRaw
const staticConfig = markRaw({
  apiEndpoint: 'https://api.example.com',
  version: '1.0.0',
  features: ['feature1', 'feature2'],
})

// 使用 shallowRef
const shallowData = shallowRef({
  level1: {
    value: 1,
  },
  level2: {
    deep: {
      nested: 'value',
    },
  },
})
</script>
```

## 6. Bundle 优化

### 动态导入
```typescript
// utils/dynamic-imports.ts
export const loadModule = async <T>(modulePath: string): Promise<T> => {
  const module = await import(modulePath)
  return module.default || module
}

// 使用示例
const loadChart = () => loadModule('./charts/line-chart')

// 条件内动态导入
<script setup lang="ts">
const HeavyComponent = defineAsyncComponent(() =>
  import('./components/HeavyComponent.vue')
)
</script>
```

### 代码分割
```javascript
// vite.config.ts
export default defineConfig({
  build: {
    rollupOptions: {
      output: {
        manualChunks: {
          'vendor': ['vue', 'vue-router', 'pinia'],
          'element-plus': ['element-plus'],
          'echarts': ['echarts'],
          'lodash': ['lodash-es'],
          'utils': ['./src/utils/index.ts'],
        },
      },
    },
  },
  optimizeDeps: {
    include: [
      'vue',
      'vue-router',
      'pinia',
      'axios',
      'lodash-es',
    ],
  },
})
```

## 7. 性能监控

### 性能指标监控
```typescript
// utils/performance.ts
export class PerformanceMonitor {
  private static observers = new Map<string, PerformanceObserver>()

  static observe(name: string, callback: PerformanceCallback) {
    if ('PerformanceObserver' in window) {
      const observer = new PerformanceObserver((list) => {
        callback(list.getEntries()[0])
      })

      this.observers.set(name, observer)
      observer.observe({ entryTypes: ['measure'] })
    }
  }

  static start(name: string) {
    this.observers.get(name)?.observe({ entryTypes: ['measure'] })
  }

  static stop(name: string) {
    this.observers.get(name)?.disconnect()
  }

  static measure(name: string, fn: () => void, callback?: PerformanceCallback) {
    this.start(name)
    fn()
    this.stop(name)

    if (callback) {
      setTimeout(() => {
        const entries = performance.getEntriesByName(name)
        const entry = entries[entries.length - 1]
        if (entry) {
          callback(entry)
        }
      }, 0)
    }
  }
}

// 使用示例
PerformanceMonitor.measure('render-list', () => {
  renderLargeList()
}, (entry) => {
  console.log('List render time:', entry.duration)
})
```

### 内存泄漏监控
```typescript
// utils/memory-leak-detector.ts
export class MemoryLeakDetector {
  private static observers = new Set<Node | Window>()

  static observeNode(node: Node) {
    this.observers.add(node)

    // 使用 WeakRef 避免强引用
    const weakRef = new WeakRef(node)

    // 检测 DOM 节点泄漏
    const observer = new MutationObserver((mutations) => {
      mutations.forEach((mutation) => {
        mutation.removedNodes.forEach((node) => {
          if (this.observers.has(node)) {
            console.warn('Detached node leak:', node)
          }
        })
      })
    })

    observer.observe(node, { childList: true, subtree: true })
  }

  static checkMemoryLeaks() {
    if (performance.memory) {
      const memory = performance.memory
      console.log('Memory Usage:', {
        used: formatBytes(memory.usedJSHeapSize),
        total: formatBytes(memory.totalJSHeapSize),
        limit: formatBytes(memory.jsHeapSizeLimit),
      })

      if (memory.usedJSHeapSize > memory.jsHeapSizeLimit * 0.9) {
        console.warn('Memory usage is high!')
      }
    }
  }
}

function formatBytes(bytes: number): string {
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  if (bytes === 0) return '0 B'
  const i = Math.floor(Math.log(bytes) / Math.log(1024))
  return Math.round(bytes / Math.pow(1024, i) * 100) / 100 + ' ' + sizes[i]
}
```

## 8. 最佳实践总结

1. **懒加载策略**
   - 路由和组件懒加载
   - 图片懒加载
   - 按需加载第三方库

2. **虚拟化技术**
   - 大列表虚拟滚动
   - 表格虚拟化
   - 无限滚动加载

3. **缓存机制**
   - 计算属性缓存
   - HTTP 请求缓存
   - 组件缓存

4. **资源优化**
   - 图片压缩和格式优化
   - Bundle 分割
   - Tree shaking

5. **性能监控**
   - 性能指标监控
   - 内存泄漏检测
   - 用户交互性能

违反这些规则的代码将不会被接受！