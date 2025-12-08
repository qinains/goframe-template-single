# Vue3 组件模式

## 核心原则

- **单一职责**：每个组件只做一件事
- **Props Down, Events Up**：单向数据流
- **组合优于继承**：使用组合复用逻辑
- **可复用性**：设计通用组件
- **可测试性**：组件易于测试

## 1. 基础组件

### 按钮组件
```vue
<!-- src/components/base/Button.vue -->
<template>
  <button
    :class="buttonClasses"
    :disabled="disabled || loading"
    @click="handleClick"
  >
    <i v-if="loading" class="i-loading animate-spin mr-2" />
    <i v-if="icon && !loading" :class="iconClasses" />
    <span v-if="$slots.default">
      <slot />
    </span>
  </button>
</template>

<script setup lang="ts">
interface Props {
  type?: 'primary' | 'secondary' | 'danger' | 'ghost' | 'link'
  size?: 'xs' | 'sm' | 'md' | 'lg'
  icon?: string
  loading?: boolean
  disabled?: boolean
  block?: boolean
  round?: boolean
  circle?: boolean
  href?: string
  target?: string
}

const props = withDefaults(defineProps<Props>(), {
  type: 'primary',
  size: 'md',
  loading: false,
  disabled: false,
  block: false,
  round: false,
  circle: false,
})

const emit = defineEmits<{
  click: [event: MouseEvent]
}>()

// 类型定义
type ButtonType = Props['type']
type ButtonSize = Props['size']

// 按钮类型样式映射
const typeClasses: Record<ButtonType, string> = {
  primary: 'bg-blue-600 text-white hover:bg-blue-700 active:bg-blue-800',
  secondary: 'bg-gray-100 text-gray-700 hover:bg-gray-200 active:bg-gray-300',
  danger: 'bg-red-600 text-white hover:bg-red-700 active:bg-red-800',
  ghost: 'border border-gray-300 text-gray-700 hover:bg-gray-50',
  link: 'text-blue-600 hover:text-blue-700 active:text-blue-800',
}

// 按钮尺寸样式映射
const sizeClasses: Record<ButtonSize, string> = {
  xs: 'px-2 py-1 text-xs',
  sm: 'px-3 py-1.5 text-sm',
  md: 'px-4 py-2 text-sm',
  lg: 'px-6 py-3 text-base',
}

// 计算样式类
const buttonClasses = computed(() => {
  const classes = [
    'inline-flex items-center justify-center',
    'font-medium',
    'transition-all duration-200',
    'focus:outline-none focus:ring-2 focus:ring-offset-2',
    'disabled:opacity-50 disabled:cursor-not-allowed',
    sizeClasses[props.size],
  ]

  // 类型样式
  if (props.type !== 'link') {
    classes.push('rounded-md')
  }
  classes.push(typeClasses[props.type])

  // 聚焦环颜色
  if (props.type === 'primary' || props.type === 'danger') {
    classes.push('focus:ring-blue-500')
  } else {
    classes.push('focus:ring-gray-500')
  }

  // 布局样式
  if (props.block) {
    classes.push('w-full')
  }

  // 形状样式
  if (props.round) {
    classes.push('rounded-full')
  }

  if (props.circle) {
    classes.push('rounded-full', 'p-2')
  }

  // 链接样式移除按钮默认样式
  if (props.type === 'link') {
    classes.push('bg-transparent', 'border-0', 'p-0', 'h-auto')
  }

  return classes
})

// 图标样式
const iconClasses = computed(() => {
  if (props.circle) {
    return props.size === 'lg' ? 'text-2xl' : 'text-xl'
  }
  return props.$slots.default ? 'mr-2' : ''
})

// 处理点击
const handleClick = (event: MouseEvent) => {
  if (props.disabled || props.loading) return

  // 如果是链接按钮
  if (props.href) {
    if (props.target === '_blank') {
      window.open(props.href, '_blank')
    } else {
      window.location.href = props.href
    }
    return
  }

  emit('click', event)
}
</script>
```

### 输入框组件
```vue
<!-- src/components/base/Input.vue -->
<template>
  <div class="input-wrapper">
    <!-- 标签 -->
    <label v-if="label" :for="inputId" class="form-label">
      {{ label }}
      <span v-if="required" class="text-red-500 ml-1">*</span>
    </label>

    <!-- 输入框容器 -->
    <div class="input-container" :class="containerClasses">
      <!-- 前置图标 -->
      <i v-if="prefixIcon" :class="['input-icon', 'input-icon-prefix', prefixIcon]" />

      <!-- 输入框 -->
      <input
        :id="inputId"
        ref="inputRef"
        v-model="modelValue"
        :type="inputType"
        :placeholder="placeholder"
        :disabled="disabled"
        :readonly="readonly"
        :maxlength="maxlength"
        :class="inputClasses"
        @input="handleInput"
        @change="handleChange"
        @blur="handleBlur"
        @focus="handleFocus"
        @keydown="handleKeydown"
      >

      <!-- 后置内容 -->
      <div v-if="$slots.suffix || clearable || type === 'password'" class="input-suffix">
        <!-- 清空按钮 -->
        <button
          v-if="clearable && modelValue && !disabled && !readonly"
          type="button"
          class="input-clear"
          @click="handleClear"
        >
          <i class="i-close-circle text-gray-400 hover:text-gray-600" />
        </button>

        <!-- 密码可见性切换 -->
        <button
          v-if="type === 'password'"
          type="button"
          class="input-password"
          @click="togglePassword"
        >
          <i :class="showPassword ? 'i-eye-off' : 'i-eye'" />
        </button>

        <!-- 插槽 -->
        <slot name="suffix" />
      </div>

      <!-- 后置图标 -->
      <i v-if="suffixIcon" :class="['input-icon', 'input-icon-suffix', suffixIcon]" />
    </div>

    <!-- 帮助文本 -->
    <div v-if="helpText" class="form-help">
      {{ helpText }}
    </div>

    <!-- 错误信息 -->
    <div v-if="error" class="form-error">
      {{ error }}
    </div>
  </div>
</template>

<script setup lang="ts">
interface Props {
  modelValue: string | number
  type?: 'text' | 'password' | 'email' | 'number' | 'tel'
  placeholder?: string
  label?: string
  helpText?: string
  error?: string
  disabled?: boolean
  readonly?: boolean
  required?: boolean
  clearable?: boolean
  prefixIcon?: string
  suffixIcon?: string
  size?: 'sm' | 'md' | 'lg'
  maxlength?: number
}

const props = withDefaults(defineProps<Props>(), {
  type: 'text',
  size: 'md',
})

const emit = defineEmits<{
  'update:modelValue': [value: string | number]
  input: [value: string | number]
  change: [value: string | number]
  blur: [event: FocusEvent]
  focus: [event: FocusEvent]
  clear: []
  keydown: [event: KeyboardEvent]
}>()

// 响应式数据
const inputRef = ref<HTMLInputElement>()
const inputId = `input-${Math.random().toString(36).substr(2, 9)}`
const showPassword = ref(false)
const focused = ref(false)

// 计算属性
const inputType = computed(() => {
  return props.type === 'password' && showPassword.value ? 'text' : props.type
})

const containerClasses = computed(() => {
  const classes = ['relative']

  if (props.error) {
    classes.push('input-error')
  }

  if (props.disabled) {
    classes.push('input-disabled')
  }

  if (props.size) {
    classes.push(`input-${props.size}`)
  }

  return classes
})

const inputClasses = computed(() => {
  const classes = ['input']

  // 尺寸
  switch (props.size) {
    case 'sm':
      classes.push('text-sm', 'px-3', 'py-1.5')
      break
    case 'lg':
      classes.push('text-lg', 'px-4', 'py-3')
      break
    default:
      classes.push('px-3', 'py-2')
  }

  // 图标占位
  if (props.prefixIcon) {
    classes.push('pl-10')
  }
  if (props.suffixIcon || props.clearable || props.type === 'password') {
    classes.push('pr-10')
  }

  return classes
})

// 方法
const handleInput = (event: Event) => {
  const target = event.target as HTMLInputElement
  let value: string | number = target.value

  // 数字类型处理
  if (props.type === 'number') {
    value = Number(value)
    if (isNaN(value)) value = ''
  }

  emit('update:modelValue', value)
  emit('input', value)
}

const handleChange = (event: Event) => {
  const target = event.target as HTMLInputElement
  let value: string | number = target.value

  if (props.type === 'number') {
    value = Number(value)
  }

  emit('change', value)
}

const handleBlur = (event: FocusEvent) => {
  focused.value = false
  emit('blur', event)
}

const handleFocus = (event: FocusEvent) => {
  focused.value = true
  emit('focus', event)
}

const handleKeydown = (event: KeyboardEvent) => {
  emit('keydown', event)
}

const handleClear = () => {
  emit('update:modelValue', '')
  emit('clear')
  inputRef.value?.focus()
}

const togglePassword = () => {
  showPassword.value = !showPassword.value
}

// 暴露方法
defineExpose({
  focus: () => inputRef.value?.focus(),
  blur: () => inputRef.value?.blur(),
  select: () => inputRef.value?.select(),
  inputRef,
})
</script>

<style scoped>
.input-wrapper {
  @apply w-full;
}

.form-label {
  @apply block text-sm font-medium text-gray-700 mb-1;
}

.input-container {
  @apply relative;
}

.input {
  @apply w-full border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent;
  @apply transition-colors duration-200;
}

.input-sm {
  @apply text-sm;
}

.input-lg {
  @apply text-lg;
}

.input-error .input {
  @apply border-red-300 focus:ring-red-500;
}

.input-disabled .input {
  @apply bg-gray-100 cursor-not-allowed;
}

.input-icon {
  @apply absolute top-1/2 -translate-y-1/2 text-gray-400;
}

.input-icon-prefix {
  @apply left-3;
}

.input-icon-suffix {
  @apply right-3;
}

.input-suffix {
  @apply absolute right-3 top-1/2 -translate-y-1/2 flex items-center gap-1;
}

.input-clear,
.input-password {
  @apply p-1 text-gray-400 hover:text-gray-600 focus:outline-none;
}

.form-help {
  @apply mt-1 text-sm text-gray-500;
}

.form-error {
  @apply mt-1 text-sm text-red-600;
}
</style>
```

## 2. 复合组件

### 表单组件
```vue
<!-- src/components/base/Form.vue -->
<template>
  <form :class="formClasses" @submit.prevent="handleSubmit">
    <slot :formData="formData" :errors="errors" :validate="validate" :reset="reset" />
  </form>
</template>

<script setup lang="ts" generic="T extends Record<string, any>>
interface Props {
  modelValue: T
  rules?: FormRules<T>
  labelWidth?: string | number
  labelPosition?: 'left' | 'right' | 'top'
  inline?: boolean
  disabled?: boolean
  size?: 'sm' | 'md' | 'lg'
}

interface FormRules<T> {
  [K in keyof T]?: FormRule[]
}

interface FormRule {
  required?: boolean
  message?: string
  trigger?: 'blur' | 'change'
  validator?: (value: any, formData: T) => boolean | string
  pattern?: RegExp
  min?: number
  max?: number
}

const props = withDefaults(defineProps<Props>(), {
  labelPosition: 'left',
  size: 'md',
})

const emit = defineEmits<{
  'update:modelValue': [value: T]
  submit: [formData: T]
  validate: [valid: boolean, formData: T, errors: Record<keyof T, string>]
}>()

// 响应式数据
const formData = ref<T>({ ...props.modelValue })
const errors = ref<Record<string, string>>({})

// 计算属性
const formClasses = computed(() => {
  const classes = ['form']

  if (props.inline) {
    classes.push('form-inline')
  }

  if (props.size) {
    classes.push(`form-${props.size}`)
  }

  return classes
})

// 方法
const validateField = async (field: keyof T): Promise<string | null> => {
  const value = formData.value[field]
  const rules = props.rules?.[field]

  if (!rules) return null

  for (const rule of rules) {
    // 必填验证
    if (rule.required && (value === null || value === undefined || value === '')) {
      return rule.message || '此字段为必填项'
    }

    // 正则验证
    if (rule.pattern && value && !rule.pattern.test(String(value))) {
      return rule.message || '格式不正确'
    }

    // 长度验证
    if (rule.min && value && String(value).length < rule.min) {
      return rule.message || `长度不能少于${rule.min}个字符`
    }

    if (rule.max && value && String(value).length > rule.max) {
      return rule.message || `长度不能超过${rule.max}个字符`
    }

    // 自定义验证
    if (rule.validator) {
      const result = rule.validator(value, formData.value)
      if (result !== true) {
        return typeof result === 'string' ? result : rule.message || '验证失败'
      }
    }
  }

  return null
}

const validate = async (): Promise<boolean> => {
  const newErrors: Record<string, string> = {}
  let isValid = true

  if (props.rules) {
    for (const field of Object.keys(props.rules) as (keyof T)[]) {
      const error = await validateField(field)
      if (error) {
        newErrors[String(field)] = error
        isValid = false
      }
    }
  }

  errors.value = newErrors
  emit('validate', isValid, formData.value, errors.value as Record<keyof T, string>)

  return isValid
}

const reset = () => {
  Object.assign(formData.value, props.modelValue)
  errors.value = {}
}

const handleSubmit = async () => {
  const isValid = await validate()
  if (isValid) {
    emit('submit', formData.value)
  }
}

// 监听 modelValue 变化
watch(
  () => props.modelValue,
  (newValue) => {
    Object.assign(formData.value, newValue)
  },
  { deep: true }
)

// 监听 formData 变化
watch(
  formData,
  (newValue) => {
    emit('update:modelValue', { ...newValue })
  },
  { deep: true }
)

// 暴露方法
defineExpose({
  validate,
  validateField,
  reset,
  formData,
  errors,
})
</script>

<style scoped>
.form {
  @apply space-y-4;
}

.form-inline {
  @apply flex flex-wrap gap-4;
}

.form-inline .form-item {
  @apply flex-1 min-w-0;
}

.form-sm {
  @apply text-sm;
}

.form-lg {
  @apply text-lg;
}
</style>
```

### 表单项组件
```vue
<!-- src/components/base/FormItem.vue -->
<template>
  <div class="form-item" :class="itemClasses">
    <!-- 标签 -->
    <label
      v-if="label"
      :for="fieldId"
      class="form-label"
      :style="{ width: labelWidth }"
    >
      {{ label }}
      <span v-if="required" class="text-red-500 ml-1">*</span>
    </label>

    <!-- 内容 -->
    <div class="form-content">
      <slot :fieldId="fieldId" :error="error" />
      <!-- 帮助文本 -->
      <div v-if="helpText" class="form-help">
        {{ helpText }}
      </div>
      <!-- 错误信息 -->
      <div v-if="error" class="form-error">
        {{ error }}
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
interface Props {
  label?: string
  helpText?: string
  error?: string
  required?: boolean
  labelWidth?: string | number
  labelPosition?: 'left' | 'right' | 'top'
  prop?: string
}

const props = withDefaults(defineProps<Props>(), {
  labelPosition: 'left',
})

// 计算属性
const fieldId = computed(() => {
  return props.prop ? `field-${props.prop}` : undefined
})

const itemClasses = computed(() => {
  const classes = []

  switch (props.labelPosition) {
    case 'top':
      classes.push('flex-col')
      break
    case 'right':
      classes.push('flex-row-reverse')
      break
    default:
      classes.push('flex-row')
  }

  return classes
})

const labelWidth = computed(() => {
  if (typeof props.labelWidth === 'number') {
    return `${props.labelWidth}px`
  }
  return props.labelWidth
})
</script>

<style scoped>
.form-item {
  @apply flex gap-2;
}

.form-label {
  @apply text-sm font-medium text-gray-700;
  @apply flex items-center;
  @apply shrink-0;
}

.form-content {
  @apply flex-1 min-w-0;
}

.form-help {
  @apply mt-1 text-sm text-gray-500;
}

.form-error {
  @apply mt-1 text-sm text-red-600;
}
</style>
```

## 3. 布局组件

### 网格组件
```vue
<!-- src/components/base/Grid.vue -->
<template>
  <div :class="gridClasses" :style="gridStyle">
    <slot />
  </div>
</template>

<script setup lang="ts">
interface Props {
  cols?: number | Record<string, number>
  gap?: number | string
  rows?: number
  autoFlow?: 'row' | 'col' | 'row dense' | 'col dense'
  autoFit?: {
    min?: string
    max?: string
    columns?: number
  }
}

const props = withDefaults(defineProps<Props>(), {
  cols: 12,
  gap: 4,
})

// 计算属性
const gridClasses = computed(() => {
  const classes = ['grid']

  // 响应式列数
  if (typeof props.cols === 'number') {
    classes.push(`grid-cols-${props.cols}`)
  } else if (typeof props.cols === 'object') {
    Object.entries(props.cols).forEach(([breakpoint, cols]) => {
      if (breakpoint === 'xs') {
        classes.push(`grid-cols-${cols}`)
      } else {
        classes.push(`${breakpoint}:grid-cols-${cols}`)
      }
    })
  }

  // 自动适配
  if (props.autoFit) {
    const { min = '250px', max = '1fr', columns = 1 } = props.autoFit
    classes.push(`grid-cols-[repeat(auto-fit,minmax(${min},${max}))]`)
  }

  // 网格流向
  if (props.autoFlow) {
    classes.push(`grid-flow-${props.autoFlow}`)
  }

  return classes
})

const gridStyle = computed(() => {
  const style: Record<string, string> = {}

  // 间距
  if (typeof props.gap === 'number') {
    style.gap = `${props.gap * 0.25}rem`
  } else if (typeof props.gap === 'string') {
    style.gap = props.gap
  }

  // 行数
  if (props.rows) {
    style.gridAutoRows = `minmax(0, 1fr)`
    style.gridTemplateRows = `repeat(${props.rows}, 1fr)`
  }

  return style
})
</script>
```

### 列组件
```vue
<!-- src/components/base/Col.vue -->
<template>
  <div :class="colClasses" :style="colStyle">
    <slot />
  </div>
</template>

<script setup lang="ts">
interface Props {
  span?: number | Record<string, number>
  offset?: number | Record<string, number>
  pull?: number | Record<string, number>
  push?: number | Record<string, number>
}

const props = defineProps<Props>()

// 计算属性
const colClasses = computed(() => {
  const classes = []

  // 跨度
  if (typeof props.span === 'number') {
    classes.push(`col-span-${props.span}`)
  } else if (typeof props.span === 'object') {
    Object.entries(props.span).forEach(([breakpoint, span]) => {
      if (breakpoint === 'xs') {
        classes.push(`col-span-${span}`)
      } else {
        classes.push(`${breakpoint}:col-span-${span}`)
      }
    })
  }

  // 偏移
  if (typeof props.offset === 'number') {
    classes.push(`col-start-${props.offset + 1}`)
  } else if (typeof props.offset === 'object') {
    Object.entries(props.offset).forEach(([breakpoint, offset]) => {
      if (breakpoint === 'xs') {
        classes.push(`col-start-${offset + 1}`)
      } else {
        classes.push(`${breakpoint}:col-start-${offset + 1}`)
      }
    })
  }

  return classes
})

const colStyle = computed(() => {
  const style: Record<string, string> = {}

  // 排序
  if (props.pull !== undefined || props.push !== undefined) {
    const pull = typeof props.pull === 'number' ? props.pull : 0
    const push = typeof props.push === 'number' ? props.push : 0
    style.gridColumn = `${pull + 1} / span ${push || 12}`
  }

  return style
})
</script>
```

## 4. 最佳实践

### 1. 组件命名
- 使用 PascalCase
- 名称要清晰表达组件用途
- 避免过于通用的名称

### 2. Props 设计
- 使用 TypeScript 接口定义
- 提供合理的默认值
- 明确标记必填属性

### 3. 事件设计
- 使用描述性的事件名
- 传递有意义的参数
- 遵循驼峰命名

### 4. 插槽设计
- 提供默认内容
- 使用作用域插槽传递数据
- 合理命名插槽

### 5. 样式管理
- 使用 UnoCSS 原子类
- 组件样式隔离
- 响应式设计

违反这些规则的代码将不会被接受！