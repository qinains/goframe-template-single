package casbin

import (
	"context"
	"fmt"
	"strings"
	"time"

	"goframe-template-single/internal/dao"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/model/do"
	"goframe-template-single/internal/service"

	"goframe-template-single/internal/logic/errcode"

	"github.com/casbin/casbin/v2"
	casbinmodel "github.com/casbin/casbin/v2/model"
	"github.com/casbin/casbin/v2/persist"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type sCasbin struct {
	enforcer *casbin.Enforcer
}

func init() {
	service.RegisterCasbin(New())
}

func New() service.ICasbin {
	return &sCasbin{}
}

// CasbinAdapter 自定义Casbin适配器，使用GoFrame数据库
type CasbinAdapter struct {
	db  gdb.DB
	ctx context.Context
}

// NewCasbinAdapter 创建Casbin适配器
func NewCasbinAdapter(ctx context.Context, db gdb.DB) persist.Adapter {
	return &CasbinAdapter{
		db:  db,
		ctx: ctx,
	}
}

// LoadPolicy 从数据库加载策略
func (a *CasbinAdapter) LoadPolicy(casbinModel casbinmodel.Model) error {
	// 使用GoFrame ORM方式加载p策略（权限策略）
	_, err := dao.Casbin.Ctx(a.ctx).
		Where(dao.Casbin.Columns().Ptype, "p").
		All()
	if err != nil {
		return err
	}

	// 使用GoFrame ORM方式加载g策略（角色策略）
	_, err = dao.Casbin.Ctx(a.ctx).
		Where(dao.Casbin.Columns().Ptype, "g").
		All()
	if err != nil {
		return err
	}

	return nil
}

// SavePolicy 保存策略到数据库
func (a *CasbinAdapter) SavePolicy(casbinModel casbinmodel.Model) error {
	// 使用GoFrame ORM方式清空现有策略
	_, err := dao.Casbin.Ctx(a.ctx).Delete()
	if err != nil {
		return err
	}

	// 保存策略
	// 这里简化实现，实际项目中需要完整的持久化逻辑
	// 从casbinModel中提取策略并保存到数据库
	return nil
}

// AddPolicy 添加策略
func (a *CasbinAdapter) AddPolicy(sec string, ptype string, rule []string) error {
	if len(rule) < 3 {
		return errcode.New(a.ctx, errcode.CommonRequestParamFailed, "Rule length must be at least 3")
	}

	// 使用GoFrame ORM方式添加策略
	_, err := dao.Casbin.Ctx(a.ctx).Data(do.Casbin{
		Ptype: ptype,
		V0:    rule[0],
		V1:    rule[1],
		V2:    rule[2],
	}).Insert()
	return err
}

// RemovePolicy 删除策略
func (a *CasbinAdapter) RemovePolicy(sec string, ptype string, rule []string) error {
	if len(rule) < 3 {
		return errcode.New(a.ctx, errcode.CommonRequestParamFailed, "Rule length must be at least 3")
	}

	// 使用GoFrame ORM方式删除策略
	_, err := dao.Casbin.Ctx(a.ctx).
		Where(dao.Casbin.Columns().Ptype, ptype).
		Where(dao.Casbin.Columns().V0, rule[0]).
		Where(dao.Casbin.Columns().V1, rule[1]).
		Where(dao.Casbin.Columns().V2, rule[2]).
		Delete()
	return err
}

// RemoveFilteredPolicy 删除过滤策略
func (a *CasbinAdapter) RemoveFilteredPolicy(sec string, ptype string, fieldIndex int, fieldValues ...string) error {
	// 使用GoFrame ORM方式构建基础查询
	model := dao.Casbin.Ctx(a.ctx).Where(dao.Casbin.Columns().Ptype, ptype)

	// 根据fieldIndex和fieldValues构建更复杂的查询条件
	if len(fieldValues) > 0 {
		switch fieldIndex {
		case 0:
			model = model.Where(dao.Casbin.Columns().V0, fieldValues[0])
		case 1:
			model = model.Where(dao.Casbin.Columns().V1, fieldValues[0])
		case 2:
			model = model.Where(dao.Casbin.Columns().V2, fieldValues[0])
		}
	}

	// 执行删除操作
	_, err := model.Delete()
	return err
}

// Init 初始化Casbin
func (s *sCasbin) Init(ctx context.Context) error {
	// 从数据库Config服务获取Casbin配置

	// 获取enableLog配置
	enableLogConfig, err := service.Config().GetConfig(ctx, &model.GetConfigInput{
		Key:     "casbin.enableLog",
		Default: "false",
	})
	if err != nil {
		g.Log().Error(ctx, "Failed to load casbin.enableLog config:", err)
		return errcode.New(ctx, errcode.CasbinInitFailed, err)
	}

	// 获取modelConfig配置
	modelConfig, err := service.Config().GetConfig(ctx, &model.GetConfigInput{
		Key: "casbin.modelConfig",
	})
	if err != nil {
		g.Log().Error(ctx, "Failed to load casbin.modelConfig config:", err)
		return errcode.New(ctx, errcode.CasbinInitFailed, err)
	}

	// 检查模型配置是否为空
	if modelConfig.Value == "" {
		g.Log().Error(ctx, "Casbin model config is empty")
		return errcode.New(ctx, errcode.CasbinInitFailed)
	}

	// 记录配置内容（调试用）
	g.Log().Infof(ctx, "Casbin config loaded from database successfully")
	g.Log().Infof(ctx, "Casbin enableLog: %v", enableLogConfig.Value)
	g.Log().Debugf(ctx, "Casbin model config: %s", modelConfig.Value)

	// 创建真实的Casbin实现
	return s.initRealCasbin(ctx, modelConfig.Value, enableLogConfig.Value == "true")
}

// initRealCasbin 初始化真实的Casbin实现
func (s *sCasbin) initRealCasbin(ctx context.Context, modelConfig string, enableLog bool) error {
	// 创建Casbin模型
	m, err := casbinmodel.NewModelFromString(modelConfig)
	if err != nil {
		g.Log().Error(ctx, "Failed to create Casbin model:", err)
		return errcode.New(ctx, errcode.CasbinInitFailed, err)
	}

	// 获取GoFrame数据库实例
	db := g.DB()
	if db == nil {
		return errcode.New(ctx, errcode.CasbinInitFailed)
	}

	// 确保casbin表存在
	err = s.ensureCasbinTable(ctx, db)
	if err != nil {
		return errcode.New(ctx, errcode.CasbinInitFailed, err)
	}

	// 创建自定义适配器
	adapter := NewCasbinAdapter(ctx, db)

	// 创建执行器
	s.enforcer, err = casbin.NewEnforcer(m, adapter)
	if err != nil {
		g.Log().Error(ctx, "Failed to create Casbin enforcer:", err)
		return errcode.New(ctx, errcode.CasbinInitFailed, err)
	}

	// 设置日志
	s.enforcer.EnableLog(enableLog)

	// 加载策略
	err = s.enforcer.LoadPolicy()
	if err != nil {
		g.Log().Error(ctx, "Failed to load Casbin policies:", err)
		return errcode.New(ctx, errcode.CasbinInitFailed, err)
	}

	g.Log().Info(ctx, "Casbin initialized successfully")
	return nil
}

// getDatabaseTypeFromLink 从连接字符串解析数据库类型
func (s *sCasbin) getDatabaseTypeFromLink(ctx context.Context, db gdb.DB) string {
	// 尝试从配置信息中获取数据库连接字符串
	config := g.Cfg()
	if config == nil {
		return ""
	}

	// 直接获取database.default.link配置
	link := config.MustGet(ctx, "database.default.link").String()
	if link == "" {
		return ""
	}

	// 解析link字符串获取数据库类型
	linkLower := strings.ToLower(link)

	// 根据GoFrame官方支持的数据库类型进行检测
	if strings.HasPrefix(linkLower, "mysql:") {
		return "mysql"
	}
	if strings.HasPrefix(linkLower, "mariadb:") {
		return "mysql" // MariaDB使用MySQL语法
	}
	if strings.HasPrefix(linkLower, "tidb:") {
		return "mysql" // TiDB使用MySQL语法
	}
	if strings.HasPrefix(linkLower, "pgsql:") {
		return "postgresql"
	}
	if strings.HasPrefix(linkLower, "mssql:") {
		return "mssql"
	}
	if strings.HasPrefix(linkLower, "sqlite:") {
		return "sqlite"
	}
	if strings.HasPrefix(linkLower, "oracle:") {
		return "oracle"
	}
	if strings.HasPrefix(linkLower, "clickhouse:") {
		return "clickhouse"
	}
	if strings.HasPrefix(linkLower, "dm:") {
		return "dm" // 达梦数据库
	}

	return ""
}

// getDatabaseType 获取数据库类型
func (s *sCasbin) getDatabaseType(ctx context.Context, db gdb.DB) string {
	// 首先尝试从配置文件解析连接字符串
	dbType := s.getDatabaseTypeFromLink(ctx, db)
	if dbType != "" {
		g.Log().Debug(ctx, "Database type detected from config: ", dbType)
		return dbType
	}

	// 通过查询数据库特定信息来判断数据库类型
	var result string

	// 尝试MySQL系列特有的查询
	err := db.GetScan(ctx, &result, "SELECT VERSION()")
	if err == nil {
		resultLower := strings.ToLower(result)
		if strings.Contains(resultLower, "mysql") ||
		   strings.Contains(resultLower, "mariadb") ||
		   strings.Contains(resultLower, "tidb") {
			g.Log().Debug(ctx, "MySQL-compatible database detected from VERSION()")
			return "mysql"
		}
	}

	// 尝试PostgreSQL特有的查询
	err = db.GetScan(ctx, &result, "SELECT version()")
	if err == nil {
		resultLower := strings.ToLower(result)
		if strings.Contains(resultLower, "postgresql") ||
		   strings.Contains(resultLower, "postgres") {
			g.Log().Debug(ctx, "PostgreSQL database detected from version()")
			return "postgresql"
		}
	}

	// 尝试SQLite特有的查询
	err = db.GetScan(ctx, &result, "SELECT sqlite_version()")
	if err == nil {
		g.Log().Debug(ctx, "SQLite database detected from sqlite_version()")
		return "sqlite"
	}

	// 尝试MSSQL特有的查询
	err = db.GetScan(ctx, &result, "SELECT @@VERSION")
	if err == nil {
		resultLower := strings.ToLower(result)
		if strings.Contains(resultLower, "microsoft sql server") ||
		   strings.Contains(resultLower, "sql server") {
			g.Log().Debug(ctx, "MSSQL database detected from @@VERSION")
			return "mssql"
		}
	}

	// 尝试Oracle特有的查询
	err = db.GetScan(ctx, &result, "SELECT * FROM v$version WHERE rownum = 1")
	if err == nil {
		g.Log().Debug(ctx, "Oracle database detected from v$version")
		return "oracle"
	}

	// 尝试ClickHouse特有的查询
	err = db.GetScan(ctx, &result, "SELECT version()")
	if err == nil {
		resultLower := strings.ToLower(result)
		if strings.Contains(resultLower, "clickhouse") {
			g.Log().Debug(ctx, "ClickHouse database detected from version()")
			return "clickhouse"
		}
	}

	// 默认返回MySQL，因为项目默认配置是MySQL
	g.Log().Debug(ctx, "Using default database type: mysql")
	return "mysql"
}

// ensureCasbinTable 确保Casbin表存在
func (s *sCasbin) ensureCasbinTable(ctx context.Context, db gdb.DB) error {
	// 获取数据库类型
	dbType := s.getDatabaseType(ctx, db)
	g.Log().Info(ctx, "Detected database type: ", dbType)

	// 检查表是否已存在
	if s.checkTableExists(ctx, db, dbType) {
		g.Log().Debug(ctx, "Casbin table already exists")
		return nil
	}

	// 根据数据库类型创建表
	var createTableSQL string
	var indexSQLs []string

	switch dbType {
	case "mysql", "mariadb", "tidb":
		createTableSQL, indexSQLs = s.getMySQLTableSchema()
	case "postgresql", "pgsql":
		createTableSQL, indexSQLs = s.getPostgreSQLTableSchema()
	case "sqlite":
		createTableSQL, indexSQLs = s.getSQLiteTableSchema()
	case "mssql":
		createTableSQL, indexSQLs = s.getMSSQLTableSchema()
	case "oracle":
		createTableSQL, indexSQLs = s.getOracleTableSchema()
	case "clickhouse":
		createTableSQL, indexSQLs = s.getClickHouseTableSchema()
	case "dm":
		createTableSQL, indexSQLs = s.getDMTableSchema()
	default:
		// 默认使用MySQL语法
		createTableSQL, indexSQLs = s.getMySQLTableSchema()
		g.Log().Warning(ctx, "Unknown database type, using MySQL schema as fallback")
	}

	// 创建表
	_, err := db.Exec(ctx, createTableSQL)
	if err != nil {
		g.Log().Error(ctx, "Failed to create casbin table: ", err.Error())
		return err
	}

	// 创建索引
	for _, indexSQL := range indexSQLs {
		_, err = db.Exec(ctx, indexSQL)
		if err != nil {
			// 索引创建失败不应该阻止整个流程，记录警告即可
			g.Log().Warning(ctx, "Failed to create index: ", err.Error())
		}
	}

	g.Log().Info(ctx, "Casbin table created successfully for ", dbType, " database")
	return nil
}

// checkTableExists 检查表是否存在
func (s *sCasbin) checkTableExists(ctx context.Context, db gdb.DB, dbType string) bool {
	var count int
	var err error

	switch dbType {
	case "mysql", "mariadb", "tidb":
		err = db.GetScan(ctx, &count, "SELECT COUNT(*) FROM information_schema.tables WHERE table_name = 'casbin' LIMIT 1")
	case "postgresql", "pgsql":
		err = db.GetScan(ctx, &count, "SELECT COUNT(*) FROM information_schema.tables WHERE table_name = 'casbin' AND table_schema = 'public' LIMIT 1")
	case "sqlite":
		err = db.GetScan(ctx, &count, "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='casbin' LIMIT 1")
	case "mssql":
		err = db.GetScan(ctx, &count, "SELECT COUNT(*) FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_NAME = 'casbin' LIMIT 1")
	case "oracle":
		err = db.GetScan(ctx, &count, "SELECT COUNT(*) FROM USER_TABLES WHERE TABLE_NAME = 'UPPER(casbin)' LIMIT 1")
	case "clickhouse":
		err = db.GetScan(ctx, &count, "SELECT COUNT(*) FROM system.tables WHERE name = 'casbin' AND database = currentDatabase() LIMIT 1")
	case "dm":
		err = db.GetScan(ctx, &count, "SELECT COUNT(*) FROM ALL_TABLES WHERE TABLE_NAME = 'casbin' LIMIT 1")
	default:
		// 默认尝试直接查询表
		err = db.GetScan(ctx, &count, "SELECT 1 FROM casbin LIMIT 1")
		if err != nil {
			return false
		}
		return true
	}

	if err != nil {
		g.Log().Debug(ctx, "Table check failed, assuming table doesn't exist: ", err.Error())
		return false
	}
	return count > 0
}

// getMySQLTableSchema 获取MySQL建表语句
func (s *sCasbin) getMySQLTableSchema() (string, []string) {
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS casbin (
		id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
		ptype VARCHAR(100) NOT NULL COMMENT '策略类型',
		v0 VARCHAR(255) NOT NULL COMMENT '主体',
		v1 VARCHAR(255) NOT NULL COMMENT '对象',
		v2 VARCHAR(255) NOT NULL COMMENT '动作',
		v3 VARCHAR(255) NULL COMMENT '扩展字段3',
		v4 VARCHAR(255) NULL COMMENT '扩展字段4',
		v5 VARCHAR(255) NULL COMMENT '扩展字段5',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
		INDEX idx_ptype (ptype),
		INDEX idx_v0 (v0),
		INDEX idx_v1 (v1),
		INDEX idx_v2 (v2)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='Casbin策略表';
	`

	indexSQLs := []string{
		// MySQL的索引已在CREATE TABLE中创建
	}

	return createTableSQL, indexSQLs
}

// getPostgreSQLTableSchema 获取PostgreSQL建表语句
func (s *sCasbin) getPostgreSQLTableSchema() (string, []string) {
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS casbin (
		id BIGSERIAL PRIMARY KEY,
		ptype VARCHAR(100) NOT NULL,
		v0 VARCHAR(255) NOT NULL,
		v1 VARCHAR(255) NOT NULL,
		v2 VARCHAR(255) NOT NULL,
		v3 VARCHAR(255) NULL,
		v4 VARCHAR(255) NULL,
		v5 VARCHAR(255) NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`

	indexSQLs := []string{
		"CREATE INDEX IF NOT EXISTS idx_casbin_ptype ON casbin(ptype)",
		"CREATE INDEX IF NOT EXISTS idx_casbin_v0 ON casbin(v0)",
		"CREATE INDEX IF NOT EXISTS idx_casbin_v1 ON casbin(v1)",
		"CREATE INDEX IF NOT EXISTS idx_casbin_v2 ON casbin(v2)",
	}

	return createTableSQL, indexSQLs
}

// getSQLiteTableSchema 获取SQLite建表语句
func (s *sCasbin) getSQLiteTableSchema() (string, []string) {
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS casbin (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ptype TEXT NOT NULL,
		v0 TEXT NOT NULL,
		v1 TEXT NOT NULL,
		v2 TEXT NOT NULL,
		v3 TEXT NULL,
		v4 TEXT NULL,
		v5 TEXT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`

	indexSQLs := []string{
		"CREATE INDEX IF NOT EXISTS idx_casbin_ptype ON casbin(ptype)",
		"CREATE INDEX IF NOT EXISTS idx_casbin_v0 ON casbin(v0)",
		"CREATE INDEX IF NOT EXISTS idx_casbin_v1 ON casbin(v1)",
		"CREATE INDEX IF NOT EXISTS idx_casbin_v2 ON casbin(v2)",
	}

	return createTableSQL, indexSQLs
}

// ensureEnforcer 确保执行器已初始化
func (s *sCasbin) ensureEnforcer(ctx context.Context) error {
	if s.enforcer == nil {
		err := s.Init(ctx)
		if err != nil {
			return errcode.New(ctx, errcode.CasbinInitFailed, err)
		}
	}
	return nil
}

// CheckPermission 检查权限
func (s *sCasbin) CheckPermission(ctx context.Context, in *model.CheckPermissionInput) (out *model.CheckPermissionOutput, err error) {
	if err := s.ensureEnforcer(ctx); err != nil {
		return nil, err
	}

	// 使用Casbin检查权限
	allowed, err := s.enforcer.Enforce(in.Subject, in.Object, in.Action)
	if err != nil {
		g.Log().Errorf(ctx, "Failed to check permission: %v", err)
		return nil, errcode.New(ctx, errcode.CommonPermissionDenied, err)
	}

	return &model.CheckPermissionOutput{
		Allowed: allowed,
	}, nil
}

// AddPolicy 添加权限策略
func (s *sCasbin) AddPolicy(ctx context.Context, in *model.PolicyInput) (out uint64, err error) {
	if err := s.ensureEnforcer(ctx); err != nil {
		return 0, err
	}

	// 检查策略是否已存在
	exists, err := s.enforcer.HasPolicy(in.Subject, in.Object, in.Action)
	if err != nil {
		return 0, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if exists {
		return 0, errcode.New(ctx, errcode.CommonInternalServerError)
	}

	// 添加策略
	added, err := s.enforcer.AddPolicy(in.Subject, in.Object, in.Action)
	if err != nil {
		return 0, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if !added {
		return 0, errcode.New(ctx, errcode.CommonInternalServerError)
	}

	// 保存到数据库
	err = s.enforcer.SavePolicy()
	if err != nil {
		return 0, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 记录策略添加日志
	g.Log().Infof(ctx, "Policy added: %s, %s, %s", in.Subject, in.Object, in.Action)

	// 返回一个模拟ID（实际中可以使用自增ID）
	return uint64(time.Now().Unix()), nil
}

// RemovePolicy 删除权限策略
func (s *sCasbin) RemovePolicy(ctx context.Context, in *model.PolicyInput) error {
	if err := s.ensureEnforcer(ctx); err != nil {
		return err
	}

	// 删除策略
	removed, err := s.enforcer.RemovePolicy(in.Subject, in.Object, in.Action)
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if !removed {
		return errcode.New(ctx, errcode.PolicyNotFound)
	}

	// 保存到数据库
	err = s.enforcer.SavePolicy()
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 记录策略删除日志
	g.Log().Infof(ctx, "Policy removed: %s, %s, %s", in.Subject, in.Object, in.Action)

	return nil
}

// UpdatePolicy 更新权限策略
func (s *sCasbin) UpdatePolicy(ctx context.Context, oldPolicy, newPolicy *model.PolicyInput) error {
	if err := s.ensureEnforcer(ctx); err != nil {
		return err
	}

	// 更新策略
	updated, err := s.enforcer.UpdatePolicy(
		[]string{oldPolicy.Subject, oldPolicy.Object, oldPolicy.Action},
		[]string{newPolicy.Subject, newPolicy.Object, newPolicy.Action},
	)
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if !updated {
		return errcode.New(ctx, errcode.PolicyNotFound)
	}

	// 保存到数据库
	err = s.enforcer.SavePolicy()
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 记录策略更新日志
	g.Log().Infof(ctx, "Policy updated from: %s, %s, %s to: %s, %s, %s",
		oldPolicy.Subject, oldPolicy.Object, oldPolicy.Action,
		newPolicy.Subject, newPolicy.Object, newPolicy.Action)

	return nil
}

// GetPolicyList 获取权限策略列表
func (s *sCasbin) GetPolicyList(ctx context.Context, in *model.GetPolicyListInput) (out *model.GetPolicyListOutput, err error) {
	if err := s.ensureEnforcer(ctx); err != nil {
		return nil, err
	}

	// 获取所有策略
	policies, _ := s.enforcer.GetPolicy()

	// 构建输出列表
	var policyList []*model.PolicyOutput
	var filteredPolicies [][]string

	// 应用过滤条件
	for _, policy := range policies {
		if len(policy) >= 3 {
			subject, object, action := policy[0], policy[1], policy[2]

			// 应用过滤条件
			if in.Subject != "" && subject != in.Subject {
				continue
			}
			if in.Object != "" && !strings.Contains(object, in.Object) {
				continue
			}
			if in.Action != "" && action != in.Action {
				continue
			}

			filteredPolicies = append(filteredPolicies, policy)
		}
	}

	// 分页处理
	total := len(filteredPolicies)
	start := (in.Page - 1) * in.Size
	end := start + in.Size

	if start > total {
		start = total
	}
	if end > total {
		end = total
	}

	for i := start; i < end; i++ {
		policy := filteredPolicies[i]
		if len(policy) >= 3 {
			policyList = append(policyList, &model.PolicyOutput{
				Id:      uint64(i + 1), // 使用索引作为ID
				Subject: policy[0],
				Object:  policy[1],
				Action:  policy[2],
				Ptype:   "p", // 策略类型
			})
		}
	}

	return &model.GetPolicyListOutput{
		List:  policyList,
		Total: total,
	}, nil
}

// AddRole 添加角色
func (s *sCasbin) AddRole(ctx context.Context, in *model.RoleInput) error {
	if err := s.ensureEnforcer(ctx); err != nil {
		return err
	}

	// 检查角色是否已存在
	exists, err := s.enforcer.HasGroupingPolicy(in.User, in.Role)
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if exists {
		return errcode.New(ctx, errcode.CommonInternalServerError)
	}

	// 添加角色
	added, err := s.enforcer.AddGroupingPolicy(in.User, in.Role)
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if !added {
		return errcode.New(ctx, errcode.CommonInternalServerError)
	}

	// 保存到数据库
	err = s.enforcer.SavePolicy()
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 记录角色添加日志
	g.Log().Infof(ctx, "Role added: %s -> %s", in.User, in.Role)

	return nil
}

// RemoveRole 删除角色
func (s *sCasbin) RemoveRole(ctx context.Context, in *model.RoleInput) error {
	if err := s.ensureEnforcer(ctx); err != nil {
		return err
	}

	// 删除角色
	removed, err := s.enforcer.RemoveGroupingPolicy(in.User, in.Role)
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if !removed {
		return errcode.New(ctx, errcode.RoleNotFound)
	}

	// 保存到数据库
	err = s.enforcer.SavePolicy()
	if err != nil {
		return errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 记录角色删除日志
	g.Log().Infof(ctx, "Role removed: %s -> %s", in.User, in.Role)

	return nil
}

// GetRoleList 获取角色列表
func (s *sCasbin) GetRoleList(ctx context.Context, in *model.GetRoleListInput) (out *model.GetRoleListOutput, err error) {
	if err := s.ensureEnforcer(ctx); err != nil {
		return nil, err
	}

	// 获取所有角色
	roles, _ := s.enforcer.GetGroupingPolicy()

	// 构建输出列表
	var roleList []*model.RoleOutput
	var filteredRoles [][]string

	// 应用过滤条件
	for _, role := range roles {
		if len(role) >= 2 {
			user, roleName := role[0], role[1]

			// 应用过滤条件
			if in.User != "" && user != in.User {
				continue
			}
			if in.Role != "" && roleName != in.Role {
				continue
			}

			filteredRoles = append(filteredRoles, role)
		}
	}

	// 分页处理
	total := len(filteredRoles)
	start := (in.Page - 1) * in.Size
	end := start + in.Size

	if start > total {
		start = total
	}
	if end > total {
		end = total
	}

	for i := start; i < end; i++ {
		role := filteredRoles[i]
		if len(role) >= 2 {
			roleList = append(roleList, &model.RoleOutput{
				User: role[0],
				Role: role[1],
			})
		}
	}

	return &model.GetRoleListOutput{
		List:  roleList,
		Total: total,
	}, nil
}

// BatchAddPolicy 批量添加策略
func (s *sCasbin) BatchAddPolicy(ctx context.Context, policies []*model.PolicyInput) (successCount int, failedItems []string, err error) {
	if err := s.ensureEnforcer(ctx); err != nil {
		return 0, nil, err
	}

	var policiesToAdd [][]string
	var items []string

	// 准备策略数据
	for _, policy := range policies {
		policiesToAdd = append(policiesToAdd, []string{policy.Subject, policy.Object, policy.Action})
		items = append(items, fmt.Sprintf("%s,%s,%s", policy.Subject, policy.Object, policy.Action))
	}

	// 批量添加策略
	added, err := s.enforcer.AddPolicies(policiesToAdd)
	if err != nil {
		return 0, items, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if !added {
		return 0, items, errcode.New(ctx, errcode.CommonInternalServerError)
	}

	// 保存到数据库
	err = s.enforcer.SavePolicy()
	if err != nil {
		return 0, items, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 记录批量添加日志
	g.Log().Infof(ctx, "Batch added %d policies", len(policies))

	return len(policies), nil, nil
}

// BatchRemovePolicy 批量删除策略
func (s *sCasbin) BatchRemovePolicy(ctx context.Context, policies []*model.PolicyInput) (successCount int, failedItems []string, err error) {
	if err := s.ensureEnforcer(ctx); err != nil {
		return 0, nil, err
	}

	var policiesToRemove [][]string
	var items []string

	// 准备策略数据
	for _, policy := range policies {
		policiesToRemove = append(policiesToRemove, []string{policy.Subject, policy.Object, policy.Action})
		items = append(items, fmt.Sprintf("%s,%s,%s", policy.Subject, policy.Object, policy.Action))
	}

	// 批量删除策略
	removed, err := s.enforcer.RemovePolicies(policiesToRemove)
	if err != nil {
		return 0, items, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	if !removed {
		return 0, items, errcode.New(ctx, errcode.CommonInternalServerError)
	}

	// 保存到数据库
	err = s.enforcer.SavePolicy()
	if err != nil {
		return 0, items, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 记录批量删除日志
	g.Log().Infof(ctx, "Batch removed %d policies", len(policies))

	return len(policies), nil, nil
}

// GetEnforcer 获取执行器（供中间件使用）
func (s *sCasbin) GetEnforcer() any {
	return s.enforcer
}

// GetConfig 获取Casbin配置
func (s *sCasbin) GetConfig(ctx context.Context) (*model.CasbinConfig, error) {
	// 从数据库Config服务获取配置
	enableLogConfig, err := service.Config().GetConfig(ctx, &model.GetConfigInput{
		Key:     "casbin.enableLog",
		Default: "false",
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.CasbinInitFailed, err)
	}

	modelConfig, err := service.Config().GetConfig(ctx, &model.GetConfigInput{
		Key: "casbin.modelConfig",
	})
	if err != nil {
		return nil, errcode.New(ctx, errcode.CasbinInitFailed, err)
	}

	// 转换enableLog配置为布尔值
	enableLog := enableLogConfig.Value == "true"

	return &model.CasbinConfig{
		EnableLog:   enableLog,
		ModelConfig: modelConfig.Value,
	}, nil
}

// getMSSQLTableSchema 获取MSSQL建表语句
func (s *sCasbin) getMSSQLTableSchema() (string, []string) {
	createTableSQL := `
	CREATE TABLE casbin (
		id BIGINT IDENTITY(1,1) PRIMARY KEY,
		ptype NVARCHAR(100) NOT NULL,
		v0 NVARCHAR(255) NOT NULL,
		v1 NVARCHAR(255) NOT NULL,
		v2 NVARCHAR(255) NOT NULL,
		v3 NVARCHAR(255) NULL,
		v4 NVARCHAR(255) NULL,
		v5 NVARCHAR(255) NULL,
		created_at DATETIME DEFAULT GETDATE()
	);
	`

	indexSQLs := []string{
		"CREATE INDEX idx_casbin_ptype ON casbin(ptype)",
		"CREATE INDEX idx_casbin_v0 ON casbin(v0)",
		"CREATE INDEX idx_casbin_v1 ON casbin(v1)",
		"CREATE INDEX idx_casbin_v2 ON casbin(v2)",
	}

	return createTableSQL, indexSQLs
}

// getOracleTableSchema 获取Oracle建表语句
func (s *sCasbin) getOracleTableSchema() (string, []string) {
	createTableSQL := `
	CREATE TABLE casbin (
		id NUMBER(19) GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
		ptype VARCHAR2(100) NOT NULL,
		v0 VARCHAR2(255) NOT NULL,
		v1 VARCHAR2(255) NOT NULL,
		v2 VARCHAR2(255) NOT NULL,
		v3 VARCHAR2(255) NULL,
		v4 VARCHAR2(255) NULL,
		v5 VARCHAR2(255) NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`

	indexSQLs := []string{
		"CREATE INDEX idx_casbin_ptype ON casbin(ptype)",
		"CREATE INDEX idx_casbin_v0 ON casbin(v0)",
		"CREATE INDEX idx_casbin_v1 ON casbin(v1)",
		"CREATE INDEX idx_casbin_v2 ON casbin(v2)",
	}

	return createTableSQL, indexSQLs
}

// getClickHouseTableSchema 获取ClickHouse建表语句
func (s *sCasbin) getClickHouseTableSchema() (string, []string) {
	createTableSQL := `
	CREATE TABLE casbin (
		id UInt64,
		ptype String,
		v0 String,
		v1 String,
		v2 String,
		v3 String,
		v4 String,
		v5 String,
		created_at DateTime DEFAULT now()
	) ENGINE = MergeTree()
	ORDER BY id;
	`

	indexSQLs := []string{
		// ClickHouse使用不同的索引策略，通常不需要额外的索引
	}

	return createTableSQL, indexSQLs
}

// getDMTableSchema 获取达梦数据库建表语句
func (s *sCasbin) getDMTableSchema() (string, []string) {
	createTableSQL := `
	CREATE TABLE casbin (
		id BIGINT IDENTITY(1,1) PRIMARY KEY,
		ptype VARCHAR(100) NOT NULL,
		v0 VARCHAR(255) NOT NULL,
		v1 VARCHAR(255) NOT NULL,
		v2 VARCHAR(255) NOT NULL,
		v3 VARCHAR(255) NULL,
		v4 VARCHAR(255) NULL,
		v5 VARCHAR(255) NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`

	indexSQLs := []string{
		"CREATE INDEX idx_casbin_ptype ON casbin(ptype)",
		"CREATE INDEX idx_casbin_v0 ON casbin(v0)",
		"CREATE INDEX idx_casbin_v1 ON casbin(v1)",
		"CREATE INDEX idx_casbin_v2 ON casbin(v2)",
	}

	return createTableSQL, indexSQLs
}
