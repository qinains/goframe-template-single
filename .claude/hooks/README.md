# Universal Code Hooks

通用的代码质量检查系统，支持多种编程语言和项目类型。

## 快速开始

### 1. 编译

```bash
cd .claude/hooks
go build -o hooks hooks.go
```

### 2. 配置 Claude Code

在项目的 `.claude/settings.json` 中添加：

```json
{
  "hooks": {
    "UserPromptSubmit": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "$CLAUDE_PROJECT_DIR/.claude/hooks/hooks -type=UserPromptSubmit"
          }
        ]
      }
    ],
    "PostToolUse": [
      {
        "matcher": "Edit|MultiEdit|Write",
        "hooks": [
          {
            "type": "command",
            "command": "$CLAUDE_PROJECT_DIR/.claude/hooks/hooks -type=PostToolUse"
          }
        ]
      }
    ],
    "Stop": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "$CLAUDE_PROJECT_DIR/.claude/hooks/hooks -type=Stop"
          }
        ]
      }
    ]
  }
}
```

### 3. 功能说明

- **UserPromptSubmit**: 激活相关的开发技能
- **PostToolUse**: 文件修改后的代码检查
- **Stop**: 构建验证和错误提示

## 功能特性

### 核心功能
- ✅ **多项目类型支持**: 通过配置文件支持各种项目类型
- ✅ **配置驱动**: 所有检查规则和命令都可通过配置文件自定义
- ✅ **自动项目类型检测**: 基于文件和模式自动识别项目类型
- ✅ **智能代码检查**: 支持自定义规则和模式匹配
- ✅ **跨平台兼容**: 支持 Linux/macOS/Windows

### 高级功能（可通过配置开关）
- ✅ **会话级文件跟踪**: 记录整个会话中修改的文件
- ✅ **TypeScript 智能检查**: 自动检测 tsconfig 并执行类型检查
- ✅ **文件内容分析**: 检测代码模式（TODO/FIXME、硬编码密码等）
- ✅ **错误缓存和恢复**: 会话结束时汇总所有错误和建议
- ✅ **Git 集成**: 检测变更并按仓库独立检查
- ✅ **多仓库支持**: 支持 monorepo 结构
- ✅ **构建结果分析**: 智能分析构建错误
- ✅ **智能技能激活**: 根据用户输入自动推荐相关开发技能

## 配置文件说明

### config.json
主配置文件，包含：
- **features**: 功能开关配置
- **projectTypes**: 项目类型定义和检测规则
- **linters**: 代码检查器规则
- **commands**: 自定义命令配置
- **reminders**: 提醒信息配置
- **skillRules**: 技能激活规则配置

### skill-rules.json
技能规则配置文件（可选），定义了各种开发技能的触发规则：
- **backend-dev-guidelines**: 后端开发最佳实践
- **frontend-dev-guidelines**: 前端开发最佳实践
- **database-design**: 数据库设计和优化
- **security-best-practices**: 安全开发实践
- **api-design**: API设计指南
- **testing-strategy**: 测试策略
- **performance-optimization**: 性能优化
- **error-handling**: 错误处理
- **code-quality**: 代码质量规范

### 功能开关配置
```json
{
  "features": {
    "sessionTracking": true,    // 会话跟踪
    "typeScriptCheck": true,    // TypeScript检查
    "fileAnalysis": true,       // 文件内容分析
    "gitIntegration": false,    // Git集成
    "errorCaching": true,       // 错误缓存
    "multiRepo": false,         // 多仓库支持
    "contentAnalysis": true,    // 内容分析
    "buildAnalysis": true       // 构建分析
  }
}
```

## 支持的项目类型

- **Go/GoFrame**: Go项目，包含GoFrame框架特有检查
- **JavaScript/TypeScript**: React/Vue前端项目
- **Python**: Python项目
- **Node.js**: Node.js后端项目
- **Rust**: Rust项目
- **Java**: Java/Spring项目
- **C/C++**: C/C++项目

## 配置示例

系统提供了多种常见项目的配置示例：

### 使用方法
将对应的示例配置文件复制为 `config.json`：

```bash
# Go项目（标准Go）
cp config_example_go.json config.json

# GoFrame项目
cp config.json config.json

# Java项目
cp config_example_java.json config.json

# C/C++项目
cp config_example_cpp.json config.json

# Python项目
cp config_example_python.json config.json

# Vue3项目
cp config_example_vue3.json config.json

# React项目
cp config_example_react.json config.json

# Node.js项目
cp config_example_node.json config.json

# Rust项目
cp config_example_rust.json config.json
```

### 自定义配置
您可以根据项目需求修改配置文件：
- 启用/禁用特定功能
- 自定义检查规则
- 添加项目特定的命令
- 修改提醒信息

## 示例使用

```bash
# 测试文件检查
echo '{"tool_name":"Edit","tool_input":"{\"file_path\":\"app.go\"}"}' | ./hooks -type=PostToolUse

# 运行构建检查
echo '{}' | ./hooks -type=Stop

# 使用调试模式
echo '{"tool_name":"Edit","tool_input":"{\"file_path\":\"app.go\"}"}' | ./hooks -type=PostToolUse -debug

# 使用自定义配置
echo '{"tool_name":"Edit","tool_input":"{\"file_path\":\"app.py\"}"}' | ./hooks -config=config_example_python.json -type=PostToolUse
```