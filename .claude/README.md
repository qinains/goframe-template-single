# GoFrame Claude Code 集成指南

本项目已集成 Claude Code 基础设施，提供了针对 GoFrame 框架的专属开发支持。

## 📋 目录结构

```
.claude/
├── agents/              # 智能代理配置
│   ├── goframe-developer.md    # GoFrame开发专家
│   └── goframe-generator.md    # 代码生成器
├── commands/            # 自定义命令
│   ├── gf-module.md           # 模块生成命令
│   ├── gf-api.md             # API生成命令
│   └── gf-dao.md             # DAO生成命令
├── hooks/               # 自动化钩子
│   ├── goframe-check.sh       # GoFrame代码检查
│   ├── generate-apidoc.sh    # API文档生成
│   └── ...
├── skills/              # 开发技能
│   ├── goframe-crud/          # CRUD快速生成
│   ├── goframe-database/      # 数据库操作
│   └── goframe-testing/       # 测试专家
├── settings.json       # Claude配置
└── skill-rules.json    # 技能激活规则
```

## 🚀 快速开始

### 1. 激活技能

编辑以下文件类型时，会自动激活相应的开发技能：

- **控制器文件** → `goframe-crud` 技能
- **DAO文件** → `goframe-database` 技能
- **测试文件** → `goframe-testing` 技能
- **API文件** → `goframe-crud` 技能

### 2. 使用命令

#### 生成完整模块
```bash
/gf-module user
```

#### 生成API接口
```bash
/gf-api /api/v1/auth/login POST --desc "用户登录"
```

#### 生成DAO层
```bash
/gf-dao users user features=soft-delete,timestamps,audit
```

### 3. 自动化功能

- **代码检查**：编辑Go文件后自动运行格式检查和规范验证
- **API文档**：编辑API或Controller文件后自动更新文档
- **构建验证**：停止时自动执行 `go build`

## 🎯 核心功能

### 1. 智能代码生成

快速生成标准的GoFrame代码结构：

```bash
# 创建商品管理模块
/gf-module product features=list,search,export,statistics
```

生成内容：
- API接口定义
- Controller实现
- Logic业务逻辑
- Service接口
- DAO数据访问
- Model模型

### 2. 数据库操作助手

```go
// 复杂查询示例
func (d *OrderDao) GetUserOrderStats(ctx context.Context, userId uint) (*OrderStats, error) {
    var stats *OrderStats
    err := g.DB().Model("orders o").
        LeftJoin("order_items oi", "o.id = oi.order_id").
        Fields("COUNT(DISTINCT o.id) as order_count, SUM(oi.total) as total_amount").
        Where("o.user_id", userId).
        Where("o.status", 3).
        Scan(&stats)
    return stats, err
}
```

### 3. 测试自动化

```go
// 自动生成测试用例
func TestUser_Register(t *testing.T) {
    gtest.C(t, func(t *gtest.T) {
        input := &service.UserRegisterInput{
            Username: "test_user_" + guid.S(),
            Email:    "test@example.com",
            Password: "Test123456!",
        }

        output, err := service.User().Register(context.Background(), input)

        t.AssertNil(err)
        t.AssertGT(output.UserId, uint(0))
    })
}
```

## 📚 技能说明

### goframe-crud
- **功能**：CRUD模块快速生成
- **触发词**："生成CRUD", "新建模块", "创建model", "实现增删改查"
- **文件模式**：`internal/controller/*`, `internal/logic/*`, `api/*/v1/*`

### goframe-database
- **功能**：数据库操作专家
- **触发词**："数据库", "DAO", "查询", "事务", "SQL"
- **文件模式**：`internal/dao/*`, `internal/model/*`

### goframe-testing
- **功能**：测试专家
- **触发词**："测试", "单元测试", "API测试", "性能测试"
- **文件模式**：`*_test.go`, `test/*`

## 🔧 配置说明

### settings.json
```json
{
  "enableAllProjectMcpServers": true,
  "permissions": {
    "allow": ["Edit:*", "Write:*", "Bash:*"],
    "defaultMode": "acceptEdits"
  },
  "hooks": {
    "PostToolUse": [
      {
        "matcher": "Edit|MultiEdit|Write",
        "condition": {
          "filePattern": "*.go"
        },
        "hooks": [
          {
            "type": "command",
            "command": "$CLAUDE_PROJECT_DIR/.claude/hooks/goframe-check.sh $FILE_PATH"
          }
        ]
      }
    ]
  }
}
```

### 环境变量
- `CLAUDE_PROJECT_DIR`：项目根目录路径
- `$FILE_PATH`：当前编辑文件的完整路径

## 💡 最佳实践

### 1. 模块开发流程

1. 使用 `/gf-module` 生成模块骨架
2. 根据需求调整API定义
3. 实现业务逻辑
4. 编写测试用例
5. 使用 `/gf-test` 生成测试报告

### 2. API开发流程

1. 定义API接口结构
2. 使用 `/gf-api` 生成接口代码
3. 实现Controller层
4. 实现Logic层
5. 自动生成API文档

### 3. 数据库操作流程

1. 设计数据库表结构
2. 使用 `/gf-dao` 生成DAO和Model
3. 编写复杂查询方法
4. 添加事务处理
5. 优化查询性能

## 🛠 故障排除

### 1. Hook脚本无执行权限
```bash
chmod +x .claude/hooks/*.sh
```

### 2. 技能未激活
检查 `.claude/skill-rules.json` 中的触发规则配置

### 3. 代码检查失败
确保Go环境正确安装，并配置了合适的GOPATH

## 📖 扩展开发

### 添加新技能
1. 在 `.claude/skills/` 创建新目录
2. 编写 `SKILL.md` 文件
3. 更新 `skill-rules.json` 激活规则
4. 测试技能功能

### 自定义Hook
1. 在 `.claude/hooks/` 创建脚本
2. 设置执行权限
3. 在 `settings.json` 中配置hook规则

## 🤝 贡献指南

欢迎提交改进建议和新的技能模板：

1. Fork 项目
2. 创建特性分支
3. 提交更改
4. 发起 Pull Request

## 📄 许可证

本项目遵循 MIT 许可证。

---

## 🎉 开始使用

现在您可以：

1. 尝试生成一个新模块：`/gf-module product`
2. 生成API接口：`/gf-api /api/v1/product/list GET`
3. 生成DAO层：`/gf-dao products product`

祝您开发愉快！🚀