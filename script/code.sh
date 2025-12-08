#!/bin/bash
# 代码质量检查脚本
# 用于检查代码是否符合项目的编码规范

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 打印函数
print_header() {
    echo -e "${BLUE}🔍 $1${NC}"
    echo "=================================================="
}

print_success() {
    echo -e "${GREEN}✅ $1${NC}"
}

print_error() {
    echo -e "${RED}❌ $1${NC}"
}

print_warning() {
    echo -e "${YELLOW}⚠️  $1${NC}"
}

print_info() {
    echo "ℹ️  $1"
}

# 检查结果
FAILED_CHECKS=0
TOTAL_CHECKS=0

# 开始检查
print_header "GoFrame Template - 代码质量检查"
echo "检查时间: $(date)"
echo "检查目录: $(pwd)"
echo ""

# 检查1: TODO/FIXME注释
((TOTAL_CHECKS++))
print_header "检查1: TODO/FIXME注释"
TODO_COUNT=$(grep -r "TODO\|FIXME\|XXX\|HACK\|BUG" internal/ --include="*.go" 2>/dev/null | wc -l || echo 0)
if [ "$TODO_COUNT" -gt 0 ]; then
    print_error "发现 $TODO_COUNT 个TODO/FIXME注释"
    grep -r "TODO\|FIXME\|XXX\|HACK\|BUG" internal/ --include="*.go" 2>/dev/null | head -10
    ((FAILED_CHECKS++))
else
    print_success "未发现TODO/FIXME注释"
fi
echo ""

# 检查2: 模拟数据
((TOTAL_CHECKS++))
print_header "检查2: 模拟数据和占位符"
MOCK_COUNT=$(grep -r "模拟\|mock\|placeholder\|占位符\|假数据\|test.*data\|示例数据" internal/ --include="*.go" 2>/dev/null | wc -l || echo 0)
if [ "$MOCK_COUNT" -gt 0 ]; then
    print_error "发现 $MOCK_COUNT 个模拟数据或占位符"
    grep -r "模拟\|mock\|placeholder\|占位符\|假数据\|test.*data\|示例数据" internal/ --include="*.go" 2>/dev/null | head -10
    ((FAILED_CHECKS++))
else
    print_success "未发现模拟数据或占位符"
fi
echo ""

# 检查3: 空实现
((TOTAL_CHECKS++))
print_header "检查3: 空实现和占位符代码"
EMPTY_PATTERN="return.*{}, nil|return nil, nil|//.*实现|//.*implement|待实现|稍后完成"
EMPTY_COUNT=$(grep -r -E "$EMPTY_PATTERN" internal/ --include="*.go" 2>/dev/null | grep -v "_test.go" | wc -l || echo 0)
if [ "$EMPTY_COUNT" -gt 0 ]; then
    print_error "发现 $EMPTY_COUNT 个可能的空实现"
    grep -r -E "$EMPTY_PATTERN" internal/ --include="*.go" 2>/dev/null | grep -v "_test.go" | head -10
    ((FAILED_CHECKS++))
else
    print_success "未发现明显的空实现"
fi
echo ""

# 检查4: Go格式化
((TOTAL_CHECKS++))
print_header "检查4: Go代码格式化"
UNFORMATTED=$(gofmt -l internal/ 2>/dev/null || echo "")
if [ -n "$UNFORMATTED" ]; then
    print_error "发现未格式化的Go文件:"
    echo "$UNFORMATTED"
    print_info "运行 'gofmt -w internal/' 来格式化代码"
    ((FAILED_CHECKS++))
else
    print_success "所有Go文件已正确格式化"
fi
echo ""

# 检查5: go vet
((TOTAL_CHECKS++))
print_header "检查5: Go静态分析 (go vet)"
if go vet ./... > /dev/null 2>&1; then
    print_success "go vet 检查通过"
else
    print_error "go vet 发现问题:"
    go vet ./... 2>&1 | head -20
    ((FAILED_CHECKS++))
fi
echo ""

# 检查6: 编译检查
((TOTAL_CHECKS++))
print_header "检查6: 编译检查"
if go build ./... > /dev/null 2>&1; then
    print_success "项目编译成功"
else
    print_error "项目编译失败:"
    go build ./... 2>&1 | head -20
    ((FAILED_CHECKS++))
fi
echo ""

# 检查7: 硬编码值
((TOTAL_CHECKS++))
print_header "检查7: 硬编码测试值"
# 检查真正的硬编码测试值，排除boot_enums.go（这是GoFrame自动生成的）
HARDCODED_PATTERNS="test.*@example\.com|password.*test|admin.*admin|123.*456|mock.*user|localhost.*8080"
HARDCODED_COUNT=$(find internal/ -name "*.go" -not -path "*/boot/boot_enums.go" -exec grep -r -i -E "$HARDCODED_PATTERNS" {} + 2>/dev/null | wc -l || echo 0)
if [ "$HARDCODED_COUNT" -gt 0 ]; then
    print_warning "发现 $HARDCODED_COUNT 个可能的硬编码测试值:"
    find internal/ -name "*.go" -not -path "*/boot/boot_enums.go" -exec grep -H -i -E "$HARDCODED_PATTERNS" {} + 2>/dev/null | head -10
    print_info "请考虑使用配置文件替代硬编码值"
else
    print_success "未发现明显的硬编码测试值"
fi
echo ""

# 检查8: 错误处理
((TOTAL_CHECKS++))
print_header "检查8: 错误处理模式"
BAD_ERROR_PATTERNS="if err != nil\s*{\s*return\s*$|if err != nil\s*{\s*log\.|if err != nil\s*{\s*fmt\.Print"
BAD_ERROR_COUNT=$(grep -r -Z -E "$BAD_ERROR_PATTERNS" internal/ --include="*.go" 2>/dev/null | wc -l || echo 0)
if [ "$BAD_ERROR_COUNT" -gt 0 ]; then
    print_warning "发现 $BAD_ERROR_COUNT 个可能的不良错误处理模式:"
    grep -r -E "$BAD_ERROR_PATTERNS" internal/ --include="*.go" 2>/dev/null | head -10
    print_info "请确保所有错误都被正确处理并包含上下文信息"
else
    print_success "错误处理模式看起来良好"
fi
echo ""

# 检查9: 函数文档
((TOTAL_CHECKS++))
print_header "检查9: 公开函数文档"
# 排除GoFrame自动生成的文件：boot_enums.go、dao/internal、model/do、model/entity目录
FUNC_WITHOUT_DOC=$(find internal/ -name "*.go" -not -path "*/boot/boot_enums.go" -not -path "*/dao/internal/*" -not -path "*/model/do/*" -not -path "*/model/entity/*" -exec grep -H "^func [A-Z]" {} \; 2>/dev/null | grep -v "// " | wc -l || echo 0)
if [ "$FUNC_WITHOUT_DOC" -gt 0 ]; then
    print_warning "发现 $FUNC_WITHOUT_DOC 个公开函数缺少文档:"
    find internal/ -name "*.go" -not -path "*/boot/boot_enums.go" -not -path "*/dao/internal/*" -not -path "*/model/do/*" -not -path "*/model/entity/*" -exec grep -H "^func [A-Z]" {} \; 2>/dev/null | grep -v "// " | head -10
    print_info "建议为所有公开函数添加文档注释"
else
    print_success "公开函数文档良好"
fi
echo ""

# 检查10: 状态字段使用
((TOTAL_CHECKS++))
print_header "检查10: 状态字段使用规范"
INT_STATUS_USAGE=$(grep -r "status.*int8\|int8.*status" internal/ --include="*.go" 2>/dev/null | wc -l || echo 0)
if [ "$INT_STATUS_USAGE" -gt 0 ]; then
    print_warning "发现 $INT_STATUS_USAGE 处可能的int8状态字段使用:"
    grep -r "status.*int8\|int8.*status" internal/ --include="*.go" 2>/dev/null | head -10
    print_info "请使用具体的Status类型而不是通用的int8"
else
    print_success "状态字段使用规范良好"
fi
echo ""

# 检查11: 数据库操作模式
((TOTAL_CHECKS++))
print_header "检查11: 数据库操作模式"
BAD_DAO_PATTERNS="g\.DB\(\)|\.Model\(|map\[string\]|interface\{\}"
BAD_DAO_COUNT=$(grep -r -E "$BAD_DAO_PATTERNS" internal/logic/ --include="*.go" 2>/dev/null | wc -l || echo 0)
if [ "$BAD_DAO_COUNT" -gt 0 ]; then
    print_warning "发现 $BAD_DAO_COUNT 处可能的不良数据库操作模式:"
    grep -r -E "$BAD_DAO_PATTERNS" internal/logic/ --include="*.go" 2>/dev/null | head -10
    print_info "请使用dao.Table方法和具体的Entity/DO类型"
else
    print_success "数据库操作模式良好"
fi
echo ""

# 检查12: 配置服务使用
((TOTAL_CHECKS++))
print_header "检查12: 配置服务使用规范"
# 检查除了config.go之外的文件中是否有dao.Config的直接访问
DIRECT_CONFIG_ACCESS=$(find internal/logic/ -name "*.go" -type f ! -path "*/config/config.go" -exec grep -l "dao\.Config\." {} \; | wc -l || echo 0)
if [ "$DIRECT_CONFIG_ACCESS" -gt 0 ]; then
    print_warning "发现 $DIRECT_CONFIG_ACCESS 处直接访问dao.Config:"
    find internal/logic/ -name "*.go" -type f ! -path "*/config/config.go" -exec grep -H "dao\.Config\." {} \; 2>/dev/null | head -10
    print_info "请使用 service.Config().GetConfig() 方法"
else
    # 检查config.go文件中的访问数量（这些是合法的）
    CONFIG_GO_ACCESS=$(grep -c "dao\.Config\." internal/logic/config/config.go 2>/dev/null || echo 0)
    if [ "$CONFIG_GO_ACCESS" -gt 0 ]; then
        print_success "配置服务使用规范良好 (config.go中 $CONFIG_GO_ACCESS 处合法访问)"
    else
        print_success "配置服务使用规范良好"
    fi
fi
echo ""

# 统计信息
print_header "代码统计"
echo "Go文件数量: $(find internal/ -name "*.go" | wc -l)"
echo "代码行数: $(find internal/ -name "*.go" -exec wc -l {} + | tail -1 | awk '{print $1}')"
echo "测试文件数量: $(find internal/ -name "*_test.go" | wc -l)"
echo ""

# 结果总结
print_header "检查结果总结"
echo "总检查项目: $TOTAL_CHECKS"
echo "失败检查项目: $FAILED_CHECKS"
echo ""

if [ $FAILED_CHECKS -eq 0 ]; then
    print_success "🎉 所有代码质量检查都通过了！"
    print_info "代码质量优秀，符合项目编码规范"
    echo ""
    echo "✨ 项目亮点:"
    echo "  - 无TODO注释，所有功能已完整实现"
    echo "  - 无模拟数据，使用真实业务逻辑"
    echo "  - 无空实现，所有函数都有具体功能"
    echo "  - 代码格式规范，通过静态分析"
    echo "  - 编译成功，无语法错误"
    exit 0
else
    print_error "❌ 发现 $FAILED_CHECKS 个问题需要修复"
    print_warning "请修复上述问题后再提交代码"
    echo ""
    echo "🔧 修复建议:"
    echo "  1. 移除所有TODO注释，实现完整功能"
    echo "  2. 删除模拟数据，使用真实业务逻辑"
    echo "  3. 实现所有空函数，添加具体业务逻辑"
    echo "  4. 运行 'gofmt -w internal/' 格式化代码"
    echo "  5. 修复go vet和编译错误"
    exit 1
fi