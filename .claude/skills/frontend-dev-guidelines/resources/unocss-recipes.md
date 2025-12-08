# UnoCSS 实用配方集

## 核心原则

- **原子化优先**：使用原子类而非自定义类
- **响应式设计**：使用断点前缀适配不同屏幕
- **状态驱动**：通过条件类名实现状态样式
- **主题系统**：使用 CSS 变量实现主题切换
- **性能优化**：按需生成，避免无效 CSS

## 1. 布局配方

### 弹性布局
```vue
<!-- 水平居中 -->
<div class="flex justify-center">
  <div class="w-32 h-32 bg-blue-500" />
</div>

<!-- 垂直居中 -->
<div class="flex items-center h-64">
  <div class="w-32 h-32 bg-blue-500" />
</div>

<!-- 水平垂直居中 -->
<div class="flex items-center justify-center h-64">
  <div class="w-32 h-32 bg-blue-500" />
</div>

<!-- 两端对齐 -->
<div class="flex justify-between p-4">
  <div class="w-20 h-20 bg-red-500" />
  <div class="w-20 h-20 bg-green-500" />
  <div class="w-20 h-20 bg-blue-500" />
</div>

<!-- 等间距分布 -->
<div class="flex justify-around p-4">
  <div class="w-20 h-20 bg-red-500" />
  <div class="w-20 h-20 bg-green-500" />
  <div class="w-20 h-20 bg-blue-500" />
</div>

<!-- 等间距 -->
<div class="flex justify-evenly p-4">
  <div class="w-20 h-20 bg-red-500" />
  <div class="w-20 h-20 bg-green-500" />
  <div class="w-20 h-20 bg-blue-500" />
</div>

<!-- 自定义间距 -->
<div class="flex gap-4 p-4">
  <div class="w-20 h-20 bg-red-500" />
  <div class="w-20 h-20 bg-green-500" />
  <div class="w-20 h-20 bg-blue-500" />
</div>
```

### 网格布局
```vue
<!-- 基础网格 -->
<div class="grid grid-cols-3 gap-4">
  <div class="aspect-square bg-blue-500 rounded" />
  <div class="aspect-square bg-blue-500 rounded" />
  <div class="aspect-square bg-blue-500 rounded" />
  <div class="aspect-square bg-blue-500 rounded" />
  <div class="aspect-square bg-blue-500 rounded" />
  <div class="aspect-square bg-blue-500 rounded" />
</div>

<!-- 响应式网格 -->
<div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4">
  <div class="aspect-video bg-gray-200 rounded" />
  <div class="aspect-video bg-gray-200 rounded" />
  <div class="aspect-video bg-gray-200 rounded" />
  <div class="aspect-video bg-gray-200 rounded" />
  <div class="aspect-video bg-gray-200 rounded" />
  <div class="aspect-video bg-gray-200 rounded" />
  <div class="aspect-video bg-gray-200 rounded" />
  <div class="aspect-video bg-gray-200 rounded" />
</div>

<!-- 自定义列宽 -->
<div class="grid grid-cols-4 gap-4">
  <div class="col-span-2 bg-blue-500 h-32 rounded" />
  <div class="col-span-1 bg-green-500 h-32 rounded" />
  <div class="col-span-1 bg-red-500 h-32 rounded" />
</div>

<!-- 自定义行高 -->
<div class="grid grid-rows-3 gap-2">
  <div class="row-span-2 bg-purple-500 rounded" />
  <div class="bg-pink-500 rounded" />
</div>

<!-- 瀑布流布局 -->
<div class="columns-1 sm:columns-2 md:columns-3 lg:columns-4 gap-4">
  <div class="mb-4 break-inside-avoid">
    <img class="w-full rounded" src="https://picsum.photos/200/300" alt="">
  </div>
  <div class="mb-4 break-inside-avoid">
    <img class="w-full rounded" src="https://picsum.photos/200/250" alt="">
  </div>
  <div class="mb-4 break-inside-avoid">
    <img class="w-full rounded" src="https://picsum.photos/200/400" alt="">
  </div>
  <div class="mb-4 break-inside-avoid">
    <img class="w-full rounded" src="https://picsum.photos/200/280" alt="">
  </div>
</div>
```

## 2. 组件样式配方

### 卡片
```vue
<!-- 基础卡片 -->
<template>
  <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
    <h3 class="text-lg font-semibold text-gray-900 mb-2">卡片标题</h3>
    <p class="text-gray-600">这是卡片内容，使用简洁的设计风格。</p>
  </div>
</template>

<!-- 悬停效果卡片 -->
<template>
  <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6 transition-all duration-200 hover:shadow-md hover:-translate-y-1">
    <h3 class="text-lg font-semibold text-gray-900 mb-2">卡片标题</h3>
    <p class="text-gray-600">悬停时会轻微上浮并加深阴影。</p>
  </div>
</template>

<!-- 可点击卡片 -->
<template>
  <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6 cursor-pointer active:scale-95 transition-all duration-200">
    <h3 class="text-lg font-semibold text-gray-900 mb-2">卡片标题</h3>
    <p class="text-gray-600">点击时有缩放效果。</p>
  </div>
</template>

<!-- 渐变卡片 -->
<template>
  <div class="relative overflow-hidden rounded-xl p-6 bg-gradient-to-br from-blue-500 to-purple-600 text-white">
    <h3 class="text-xl font-bold mb-2">渐变卡片</h3>
    <p class="text-blue-100">使用渐变背景增加视觉层次。</p>
    <!-- 装饰性元素 -->
    <div class="absolute -top-10 -right-10 w-32 h-32 bg-white opacity-10 rounded-full" />
    <div class="absolute -bottom-6 -left-6 w-24 h-24 bg-white opacity-10 rounded-full" />
  </div>
</template>
```

### 按钮
```vue
<!-- 主要按钮 -->
<template>
  <button class="px-6 py-2.5 bg-blue-600 text-white rounded-lg font-medium hover:bg-blue-700 active:bg-blue-800 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2 transition-colors duration-200">
    主要按钮
  </button>
</template>

<!-- 次要按钮 -->
<template>
  <button class="px-6 py-2.5 bg-white text-gray-700 rounded-lg font-medium border border-gray-300 hover:bg-gray-50 active:bg-gray-100 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2 transition-colors duration-200">
    次要按钮
  </button>
</template>

<!-- 危险按钮 -->
<template>
  <button class="px-6 py-2.5 bg-red-600 text-white rounded-lg font-medium hover:bg-red-700 active:bg-red-800 focus:outline-none focus:ring-2 focus:ring-red-500 focus:ring-offset-2 transition-colors duration-200">
    删除
  </button>
</template>

<!-- 幽灵按钮 -->
<template>
  <button class="px-6 py-2.5 text-blue-600 rounded-lg font-medium border border-blue-600 hover:bg-blue-50 active:bg-blue-100 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2 transition-colors duration-200">
    幽灵按钮
  </button>
</template>

<!-- 图标按钮 -->
<template>
  <button class="p-2.5 text-gray-600 rounded-lg hover:bg-gray-100 active:bg-gray-200 focus:outline-none focus:ring-2 focus:ring-gray-500 focus:ring-offset-2 transition-colors duration-200">
    <i class="i-search text-xl" />
  </button>
</template>

<!-- 加载按钮 -->
<template>
  <button class="px-6 py-2.5 bg-blue-600 text-white rounded-lg font-medium flex items-center gap-2 cursor-not-allowed opacity-60" disabled>
    <i class="i-loading animate-spin" />
    加载中...
  </button>
</template>
```

### 输入框
```vue
<!-- 基础输入框 -->
<template>
  <input
    type="text"
    placeholder="请输入内容"
    class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all duration-200"
  >
</template>

<!-- 带标签输入框 -->
<template>
  <div>
    <label class="block text-sm font-medium text-gray-700 mb-1">用户名</label>
    <input
      type="text"
      placeholder="请输入用户名"
      class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all duration-200"
    >
  </div>
</template>

<!-- 错误状态 -->
<template>
  <div>
    <label class="block text-sm font-medium text-gray-700 mb-1">密码</label>
    <input
      type="password"
      placeholder="请输入密码"
      class="w-full px-3 py-2 border border-red-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-red-500 focus:border-red-500 transition-all duration-200"
    >
    <p class="mt-1 text-sm text-red-600">密码不能为空</p>
  </div>
</template>

<!-- 带图标输入框 -->
<template>
  <div class="relative">
    <i class="i-search absolute left-3 top-1/2 -translate-y-1/2 text-gray-400" />
    <input
      type="text"
      placeholder="搜索..."
      class="w-full pl-10 pr-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all duration-200"
    >
  </div>
</template>

<!-- 文本域 -->
<template>
  <textarea
    placeholder="请输入内容..."
    rows="4"
    class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent resize-none transition-all duration-200"
  ></textarea>
</template>
```

### 导航
```vue
<!-- 垂直导航 -->
<template>
  <nav class="w-64 bg-gray-900 min-h-screen">
    <div class="p-4">
      <h2 class="text-xl font-bold text-white mb-8">导航菜单</h2>
      <ul class="space-y-2">
        <li>
          <a href="#" class="flex items-center gap-3 px-4 py-2 text-gray-300 rounded-lg hover:bg-gray-800 hover:text-white transition-colors duration-200">
            <i class="i-home text-xl" />
            <span>首页</span>
          </a>
        </li>
        <li>
          <a href="#" class="flex items-center gap-3 px-4 py-2 text-white bg-gray-800 rounded-lg">
            <i class="i-dashboard text-xl" />
            <span>仪表板</span>
          </a>
        </li>
        <li>
          <a href="#" class="flex items-center gap-3 px-4 py-2 text-gray-300 rounded-lg hover:bg-gray-800 hover:text-white transition-colors duration-200">
            <i class="i-settings text-xl" />
            <span>设置</span>
          </a>
        </li>
      </ul>
    </div>
  </nav>
</template>

<!-- 水平导航 -->
<template>
  <nav class="bg-white shadow-sm border-b border-gray-200">
    <div class="container mx-auto px-4">
      <div class="flex items-center justify-between h-16">
        <div class="flex items-center space-x-8">
          <div class="text-xl font-bold text-gray-900">Logo</div>
          <div class="hidden md:flex items-center space-x-4">
            <a href="#" class="px-3 py-2 text-gray-700 rounded-lg hover:bg-gray-100 transition-colors duration-200">首页</a>
            <a href="#" class="px-3 py-2 text-white bg-blue-600 rounded-lg">产品</a>
            <a href="#" class="px-3 py-2 text-gray-700 rounded-lg hover:bg-gray-100 transition-colors duration-200">关于</a>
          </div>
        </div>
      </div>
    </div>
  </nav>
</template>

<!-- 标签页 -->
<template>
  <div class="border-b border-gray-200">
    <nav class="flex space-x-8">
      <button class="px-1 py-4 border-b-2 border-blue-500 text-blue-600 font-medium">
        标签页1
      </button>
      <button class="px-1 py-4 border-b-2 border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300 transition-colors duration-200">
        标签页2
      </button>
      <button class="px-1 py-4 border-b-2 border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300 transition-colors duration-200">
        标签页3
      </button>
    </nav>
  </div>
</template>
```

## 3. 动画配方

### 过渡效果
```vue
<!-- 淡入淡出 -->
<template>
  <Transition
    enter-active-class="transition-opacity duration-300"
    enter-from-class="opacity-0"
    enter-to-class="opacity-100"
    leave-active-class="transition-opacity duration-300"
    leave-from-class="opacity-100"
    leave-to-class="opacity-0"
  >
    <div v-if="show" class="w-32 h-32 bg-blue-500" />
  </Transition>
</template>

<!-- 滑动效果 -->
<template>
  <Transition
    enter-active-class="transition-all duration-300 ease-out"
    enter-from-class="transform translate-y-4 opacity-0"
    enter-to-class="transform translate-y-0 opacity-100"
    leave-active-class="transition-all duration-300 ease-in"
    leave-from-class="transform translate-y-0 opacity-100"
    leave-to-class="transform translate-y-4 opacity-0"
  >
    <div v-if="show" class="w-32 h-32 bg-green-500 rounded" />
  </Transition>
</template>

<!-- 缩放效果 -->
<template>
  <Transition
    enter-active-class="transition-all duration-300"
    enter-from-class="transform scale-0 opacity-0"
    enter-to-class="transform scale-100 opacity-100"
    leave-active-class="transition-all duration-300"
    leave-from-class="transform scale-100 opacity-100"
    leave-to-class="transform scale-0 opacity-0"
  >
    <div v-if="show" class="w-32 h-32 bg-purple-500 rounded" />
  </Transition>
</template>

<!-- 弹跳效果 -->
<template>
  <Transition
    enter-active-class="transition-all duration-500"
    enter-from-class="transform scale-0"
    enter-to-class="transform scale-110"
    leave-active-class="transition-all duration-300"
    leave-from-class="transform scale-110"
    leave-to-class="transform scale-0"
  >
    <div v-if="show" class="w-32 h-32 bg-red-500 rounded" />
  </Transition>
</template>
```

### 动画效果
```vue
<!-- 旋转动画 -->
<template>
  <div class="w-32 h-32 bg-blue-500 rounded animate-spin" />
</template>

<!-- 脉冲动画 -->
<template>
  <div class="w-32 h-32 bg-green-500 rounded animate-pulse" />
</template>

<!-- 弹跳动画 -->
<template>
  <div class="w-32 h-32 bg-purple-500 rounded animate-bounce" />
</template>

<!-- 自定义动画 -->
<template>
  <style>
    @keyframes slideIn {
      from {
        transform: translateX(-100%);
      }
      to {
        transform: translateX(0);
      }
    }
    .slide-in {
      animation: slideIn 0.3s ease-out;
    }
  </style>

  <div class="w-32 h-32 bg-red-500 rounded slide-in" />
</template>

<!-- 悬停动画 -->
<template>
  <div class="w-32 h-32 bg-blue-500 rounded transition-transform duration-300 hover:scale-110" />
</template>

<!-- 渐变动画 -->
<template>
  <div class="w-32 h-32 bg-gradient-to-r from-blue-500 to-purple-500 rounded animate-pulse" />
</template>
```

## 4. 响应式配方

### 隐藏/显示
```vue
<!-- 响应式显示 -->
<div class="block sm:hidden">只在手机显示</div>
<div class="hidden sm:block md:hidden">只在平板显示</div>
<div class="hidden md:block lg:hidden">只在桌面显示</div>
<div class="hidden lg:block">只在宽屏显示</div>

<!-- 响应式间距 -->
<div class="p-2 sm:p-4 md:p-6 lg:p-8">
  响应式内边距
</div>

<!-- 响应式字体 -->
<h1 class="text-xl sm:text-2xl md:text-3xl lg:text-4xl">
  响应式标题
</h1>

<!-- 响应式网格 -->
<div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4">
  <div class="aspect-video bg-gray-200 rounded" />
</div>
```

### 移动端优化
```vue
<!-- 可点击区域 -->
<template>
  <button class="min-h-[44px] min-w-[44px] p-2">按钮</button>
</template>

<!-- 触摸优化 -->
<template>
  <div class="touch-manipulation">触摸优化的元素</div>
</template>

<!-- 安全区域 -->
<template>
  <div class="pt-safe pb-safe pl-safe pr-safe">
    带安全区域的内容
  </div>
</template>
```

## 5. 暗黑模式配方

### 主题切换
```vue
<!-- 自动适配 -->
<template>
  <div class="bg-white dark:bg-gray-900 text-gray-900 dark:text-gray-100">
    <h1 class="text-2xl font-bold dark:text-white">标题</h1>
    <p class="text-gray-600 dark:text-gray-300">内容</p>
    <div class="bg-gray-100 dark:bg-gray-800 rounded-lg p-4">
      <p class="text-gray-800 dark:text-gray-200">卡片内容</p>
    </div>
  </div>
</template>

<!-- 手动切换 -->
<template>
  <div :class="isDark ? 'dark' : ''">
    <div class="bg-white dark:bg-gray-900 text-gray-900 dark:text-gray-100">
      内容
    </div>
    <button @click="toggleDark" class="p-2 rounded bg-gray-200 dark:bg-gray-700">
      <i :class="isDark ? 'i-sun' : 'i-moon'" />
    </button>
  </div>
</template>

<script setup>
import { useDark, useToggle } from '@vueuse/core'

const isDark = useDark()
const toggleDark = useToggle(isDark)
</script>
```

## 6. 高级技巧

### 属性化模式
```vue
<!-- 使用属性化模式 -->
<template>
  <div text="xl gray-700" font="bold" p="4" bg="gray-100">
    属性化模式写法
  </div>
</template>

<!-- 等价于 -->
<template>
  <div class="text-xl text-gray-700 font-bold p-4 bg-gray-100">
    标准写法
  </div>
</template>
```

### 分组语法
```vue
<!-- 使用分组语法 -->
<template>
  <div class="hover:(bg-gray-100 scale-105) focus:(outline-none ring-2 ring-blue-500)">
    分组语法
  </div>
</template>

<!-- 等价于 -->
<template>
  <div class="hover:bg-gray-100 hover:scale-105 focus:outline-none focus:ring-2 focus:ring-blue-500">
    分组语法
  </div>
</template>
```

### 变量使用
```vue
<!-- 在 UnoCSS 中定义变量 -->
<template>
  <div class="bg-primary text-primary-foreground hover:bg-primary/90">
    使用变量
  </div>
</template>

<!-- 对应的 CSS 变量 -->
<style>
:root {
  --un-color-primary: #3b82f6;
  --un-color-primary-foreground: #ffffff;
}
</style>
```

## 7. 最佳实践

### 1. 性能优化
- 避免使用太具体的选择器
- 使用 JIT 模式按需生成
- 合理使用 `safelist` 避免意外清除
- 压缩生成的 CSS

### 2. 可维护性
- 使用统一的间距系统
- 遵循命名规范
- 合理组织快捷方式
- 使用类型提示

### 3. 响应式设计
- 移动端优先
- 合理使用断点
- 优化触摸体验
- 考虑安全区域

### 4. 暗黑模式
- 使用 CSS 变量
- 保持一致性
- 测试所有组件
- 支持系统偏好

违反这些规则的代码将不会被接受！