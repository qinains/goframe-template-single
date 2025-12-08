# Agents - GoFrame 专用代理

专门用于 GoFrame + Vue3 项目复杂任务的自主代理集合。

---

## 什么是代理？

代理是处理特定复杂任务的自主 Claude 实例。与技能（提供内联指导）不同，代理：
- 作为独立的子任务运行
- 自主工作，需要最少的监督
- 拥有专门的工具访问权限
- 完成时返回全面的报告

**主要优势：** 代理是**独立的** - 只需复制 `.md` 文件即可立即使用！

---

## 可用代理 (13)

### GoFrame 专用代理

#### auth-route-debugger
**用途：** 调试 GoFrame 认证路由问题（401/403 错误、JWT token 问题、路由注册）

**何时使用：**
- API 路由出现认证错误
- 路由已定义但返回 404
- JWT 认证问题
- 中间件配置问题

**集成：** ✅ 完全适配 GoFrame + JWT Bearer Token

---

#### auth-route-tester
**用途：** 测试认证路由的完整功能（数据创建、数据库记录、响应验证）

**何时使用：**
- 实现新 API 端点后
- 修改现有路由后
- 需要验证 CRUD 操作
- 测试数据库变更

**集成：** ✅ 支持 GoFrame 架构模式测试

---

#### goframe-developer
**用途：** GoFrame 框架专家，专注于架构设计和最佳实践

**何时使用：**
- 设计新模块架构
- 制定开发规范
- 解决 GoFrame 特定问题
- 电商业务逻辑设计

**集成：** ✅ 深度理解 GoFrame 和电商业务

---

#### goframe-generator
**用途：** 自动生成标准的 GoFrame 代码结构

**何时使用：**
- 快速生成 CRUD 模块
- 创建 API 接口
- 生成数据库模型
- 代码脚手架搭建

**集成：** ✅ 符合 GoFrame 规范的代码生成

---

### 通用代理（已适配）

#### frontend-error-fixer
**用途：** 诊断和修复 Vue3 + UnoCSS 前端错误

**何时使用：**
- Vue 组件运行时错误
- TypeScript 构建错误
- API 调用问题
- 样式渲染问题

**集成：** ✅ 适配 Vue3 + UnoCSS + GoFrame 后端

---

#### auto-error-resolver
**用途：** 自动修复编译错误（TypeScript、Go 等）

**何时使用：**
- 代码编译失败
- 类型错误
- 导入路径问题
- 语法错误

**集成：** ✅ 支持 Go + TypeScript 混合项目

---

#### code-architecture-reviewer
**用途：** 审查代码架构一致性和最佳实践

**何时使用：**
- 实现新功能后
- 合并重大更改前
- 代码重构时
- 验证架构决策

**集成：** ✅ 理解 GoFrame + Vue3 架构

---

#### code-refactor-master
**用途：** 规划和执行全面重构

**何时使用：**
- 重组文件结构
- 分解大型组件
- 更新导入路径
- 提高代码可维护性

**集成：** ✅ 支持 GoFrame 项目重构

---

#### documentation-architect
**用途：** 创建全面的项目文档

**何时使用：**
- API 文档生成
- 架构文档编写
- 开发指南创建
- 项目文档整理

**集成：** ✅ 理解 GoFrame 项目结构

---

#### plan-reviewer
**用途：** 审查开发计划和实施策略

**何时使用：**
- 实施复杂功能前
- 评估技术方案
- 识别潜在风险
- 优化实施计划

**集成：** ✅ 支持 GoFrame 开发流程

---

#### refactor-planner
**用途：** 分析代码结构并创建重构计划

**何时使用：**
- 代码组织优化
- 模块化改进
- 性能优化规划
- 技术债务清理

**集成：** ✅ 理解 GoFrame 最佳实践

---

#### web-research-specialist
**用途：** 研究技术解决方案和最佳实践

**何时使用：**
- 调研新技术
- 寻找解决方案
- 比较技术方案
- 学习最佳实践

**集成：** ✅ 支持全栈技术研究

---

## 使用方法

### 1. 直接使用代理
```bash
# 复制代理文件到您的项目
cp .claude/agents/auth-route-tester.md /your-project/.claude/agents/

# 在 Claude 中引用
请使用 auth-route-tester 代理测试我刚刚创建的 API
```

### 2. 通过 Task 工具调用
```bash
# Claude 会自动加载并运行代理
Task: auth-route-tester
```

### 3. 技能自动激活
代理也可以通过技能系统自动激活：
- 编辑 GoFrame 文件时触发 `goframe-dev-guidelines`
- 遇到错误时触发 `error-tracking`
- 需要测试时触发 `route-tester`

---

## 配置和定制

### 环境变量
```bash
# 跳过错误提醒
export SKIP_ERROR_REMINDER=1

# 跳过前端验证
export SKIP_FRONTEND_GUIDELINES=1

# 跳过错误检查
export SKIP_ERROR_TRACKING=1
```

### 项目适配
每个代理都可以通过修改顶部的 YAML 配置来适配：
- `name`: 代理名称
- `description`: 功能描述
- `color`: UI 显示颜色
- `model`: 使用的模型（可选）

---

## Hooks 系统

项目还包含自动化 Hooks：

### error-handling-reminder.ts
- 自动检测代码编辑
- 提醒错误处理最佳实践
- 支持 GoFrame 和 Vue3 模式识别

### skill-activation-prompt.ts
- 智能技能激活
- 基于文件类型和内容触发
- 上下文相关的技能建议

### stop-build-check-enhanced.sh
- 构建前检查
- 防止常见错误
- 确保代码质量

---

## 最佳实践

### 1. 选择合适的代理
- **认证问题** → auth-route-debugger
- **功能测试** → auth-route-tester
- **代码生成** → goframe-generator
- **架构设计** → goframe-developer
- **错误修复** → frontend-error-fixer / auto-error-resolver

### 2. 结合使用
```bash
# 开发流程示例
1. goframe-generator 生成代码框架
2. goframe-developer 设计架构
3. code-architecture-reviewer 审查代码
4. auth-route-tester 测试功能
5. documentation-architect 编写文档
```

### 3. 自定义代理
创建项目特定代理：
1. 复制现有代理作为模板
2. 修改 YAML 配置
3. 更新专业知识和工作流
4. 添加项目特定的检查点

---

## 故障排除

### 代理未激活
- 检查文件路径是否正确
- 确认 YAML 格式有效
- 验证技能规则配置

### Hook 不工作
- 检查执行权限：`chmod +x .claude/hooks/*.sh`
- 验证 Node.js 版本：需要支持 TypeScript
- 查看日志输出

### 性能优化
- 使用 `model: haiku` 加快简单任务
- 并行运行多个代理
- 缓存代理结果

---

## 贡献指南

欢迎贡献新的代理或改进现有代理：

1. **Fork 项目**
2. **创建代理**：基于现有模板
3. **测试 thoroughly**：确保功能正常
4. **文档更新**：说明用途和集成方式
5. **提交 PR**：附带测试和文档

---

这些代理专门为 GoFrame + Vue3 项目优化，可以显著提高开发效率和代码质量。