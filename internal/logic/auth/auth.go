package auth

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/grand"
	"github.com/gogf/gf/v2/util/guid"
	"github.com/golang-jwt/jwt/v5"

	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/dao"
	"goframe-template-single/internal/logic/errcode"
	"goframe-template-single/internal/model"
	"goframe-template-single/internal/model/do"
	"goframe-template-single/internal/model/entity"
	"goframe-template-single/internal/service"
	"goframe-template-single/internal/utility/casbin"
)

type sAuth struct {
	casbinMgr *casbin.EnforcerManager
}

func New() service.IAuth {
	return &sAuth{}
}

func init() {
	service.RegisterAuth(New())
}

// encryptPassword 密码加密 - 使用 bcrypt
func (s *sAuth) encryptPassword(ctx context.Context, password string) (string, error) {
	// 使用 bcrypt 进行密码加密，cost 值为 12（推荐值 10-12）
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", errcode.New(ctx, errcode.CommonInternalServerError, err)
	}
	return string(hash), nil
}

// verifyPassword 验证密码 - 使用 bcrypt
func (s *sAuth) verifyPassword(ctx context.Context, hashedPassword, password string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	if err != nil {
		return errcode.New(ctx, errcode.UserInvalidCredentials)
	}
	return nil
}

// =================================================================
// OAuth2 相关方法
// =================================================================

// Token OAuth2 Client Credentials授权获取访问令牌
func (s *sAuth) Token(ctx context.Context, in *model.TokenInput) (out *model.TokenOutput, err error) {
	// 验证授权类型
	if in.GrantType != "clientCredentials" {
		return nil, errcode.New(ctx, errcode.Oauth2UnsupportedGrantType)
	}

	// 验证客户端凭据
	if in.ClientId == "" || in.ClientSecret == "" {
		return nil, errcode.New(ctx, errcode.Oauth2InvalidRequest)
	}

	// 从数据库验证客户端凭据并获取客户端信息（带缓存）
	var client *entity.Oauth2Client
	err = dao.Oauth2Client.Ctx(ctx).Cache(gdb.CacheOption{
		Duration: time.Hour,
		Name:     "oauth2_client:" + in.ClientId + "_" + in.ClientSecret,
		Force:    false,
	}).Where(dao.Oauth2Client.Columns().ClientId, in.ClientId).
		Where(dao.Oauth2Client.Columns().ClientSecret, in.ClientSecret).
		Scan(&client)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonDatabaseError)
	}

	if client == nil {
		return nil, errcode.New(ctx, errcode.Oauth2InvalidClient)
	}

	// 从数据库获取令牌过期时间
	expiresIn := int64(client.ExpiresIn)

	// 生成JWT Id (jti)
	jti := guid.S()

	// 令牌发行者 (iss)
	iss := "https://auth.goframe-template-single.com"

	// 令牌主题 (sub) - 这里使用客户端Id
	sub := in.ClientId

	// 令牌受众 (aud)
	aud := "https://api.goframe-template-single.com/v1"

	// 发行时间 (iat)
	iat := time.Now().Unix()

	// 过期时间 (exp) - 从数据库获取
	exp := iat + expiresIn

	// 初始化返回的userId
	var userId uint64

	// 如果req.User不为空，则保存用户信息到user表
	if in.User != "" {
		// 检查用户是否已存在
		var existingUser *entity.User
		err = dao.User.Ctx(ctx).Where(do.User{
			PartnerId:   client.PartnerId,
			PartnerUser: in.User,
		}).Scan(&existingUser)

		if err != nil {
			return nil, errcode.New(ctx, errcode.CommonDatabaseError)
		}

		// 如果用户不存在，则创建新用户
		if existingUser == nil {
			lastInsertId, err := dao.User.Ctx(ctx).Data(do.User{
				Username:    grand.S(16),
				PartnerId:   client.PartnerId,
				PartnerUser: in.User,
				Status:      consts.UserStatusEnabled, // 默认启用状态
				Profile:     "{}",
			}).InsertAndGetId()

			if err != nil {
				return nil, errcode.New(ctx, errcode.CommonDatabaseError)
			}
			userId = uint64(lastInsertId)
		} else {
			// 用户已存在，使用现有用户ID
			userId = uint64(existingUser.Id)
		}
	}

	// 创建JWT声明
	claims := jwt.MapClaims{
		"jti": jti,
		"iss": iss,
		"sub": sub,
		"aud": aud,
		"iat": iat,
		"exp": exp,
	}

	// 添加可选字段
	if in.Scope != "" {
		claims["scope"] = in.Scope
	}

	// 添加用户ID到claims中（使用我们系统中的用户ID）
	if in.User != "" {
		claims["user"] = userId
	}

	// 创建token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 生成访问令牌字符串
	accessToken, err := token.SignedString([]byte(in.ClientSecret))
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonDatabaseError)
	}

	// 记录日志
	g.Log().Debugf(ctx, "token 生成成功 %s, third user %s", in.ClientId, in.User)

	// 构造响应
	out = &model.TokenOutput{
		AccessToken: accessToken,
		TokenType:   "bearer",
		ExpiresIn:   expiresIn,
		Scope:       in.Scope,
		User:        in.User,
	}

	return out, nil
}

// =================================================================
// 用户注册登录方法
// =================================================================

// Register 用户注册
func (s *sAuth) Register(ctx context.Context, in *model.RegisterInput) (out *model.RegisterOutput, err error) {
	// 检查用户名是否已存在
	var existingUser *entity.User
	err = dao.User.Ctx(ctx).
		Where(dao.User.Columns().Username, in.Username).
		Scan(&existingUser)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonDatabaseError)
	}
	if existingUser != nil {
		return nil, errcode.New(ctx, errcode.UserUsernameExists)
	}

	// 检查邮箱是否已存在
	err = dao.User.Ctx(ctx).
		Where(dao.User.Columns().Email, in.Email).
		Scan(&existingUser)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonDatabaseError)
	}
	if existingUser != nil {
		return nil, errcode.New(ctx, errcode.UserEmailExists)
	}

	// 验证邮箱验证码（如果需要）
	if in.EmailCode != "" {
		// 这里需要调用邮箱服务验证验证码
		// 由于可能有循环导入问题，我们直接调用邮箱验证逻辑
		err = s.verifyEmailCode(ctx, in.Email, in.EmailCode, "register")
		if err != nil {
			return nil, errcode.New(ctx, errcode.AuthVerificationCodeInvalid, err)
		}
	}

	// 验证短信验证码（如果需要）
	if in.SmsCode != "" {
		err = s.verifySmsCode(ctx, in.Phone, in.SmsCode, "register")
		if err != nil {
			return nil, errcode.New(ctx, errcode.AuthVerificationCodeInvalid, err)
		}
	}

	// 检查手机号是否已存在
	err = dao.User.Ctx(ctx).
		Where(dao.User.Columns().Phone, in.Phone).
		Scan(&existingUser)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonDatabaseError)
	}
	if existingUser != nil {
		return nil, errcode.New(ctx, errcode.UserPhoneExists)
	}

	// 加密密码
	hashedPassword, err := s.encryptPassword(ctx, in.Password)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 获取客户端信息
	r := g.RequestFromCtx(ctx)
	clientIP := r.GetClientIp()
	clientTime := time.Now()

	// 创建用户
	lastInsertId, err := dao.User.Ctx(ctx).Data(do.User{
		Username:                in.Username,
		Email:                   in.Email,
		Phone:                   in.Phone,
		Password:                hashedPassword,
		PartnerId:               consts.DefaultPartnerId,
		Status:                  consts.UserStatusEnabled,
		RegisterIp:              clientIP,
		RegisterClientTimestamp: clientTime,
		Language:                service.I18N().GetLanguage(ctx),
	}).InsertAndGetId()
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonDatabaseError)
	}

	// 记录日志
	g.Log().Infof(ctx, "user registered successfully: username=%s, email=%s, userId=%d",
		in.Username, in.Email, lastInsertId)

	// 构造响应
	out = &model.RegisterOutput{
		UserId:    uint64(lastInsertId),
		Username:  in.Username,
		Email:     in.Email,
		CreatedAt: clientTime,
	}

	return out, nil
}

// Login 用户登录
func (s *sAuth) Login(ctx context.Context, in *model.LoginInput) (out *model.LoginOutput, err error) {
	var user *entity.User

	// 根据登录类型查询用户
	switch in.LoginType {
	case "username":
		err = dao.User.Ctx(ctx).
			Where(do.User{
				Username: in.Username,
				Status:   consts.UserStatusEnabled,
			}).
			Scan(&user)
	case "email":
		err = dao.User.Ctx(ctx).
			Where(do.User{
				Email:  in.Email,
				Status: consts.UserStatusEnabled,
			}).
			Scan(&user)
	case "phone":
		err = dao.User.Ctx(ctx).
			Where(do.User{
				Phone:  in.Phone,
				Status: consts.UserStatusEnabled,
			}).
			Scan(&user)
	default:
		return nil, errcode.New(ctx, errcode.CommonRequestParamFailed)
	}

	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonDatabaseError)
	}

	if user == nil {
		return nil, errcode.New(ctx, errcode.UserInvalidCredentials)
	}

	// 验证邮箱验证码（如果需要且是邮箱登录）
	if in.LoginType == "email" && in.EmailCode != "" {
		err = s.verifyEmailCode(ctx, in.Email, in.EmailCode, "login")
		if err != nil {
			return nil, errcode.New(ctx, errcode.AuthVerificationCodeInvalid, err)
		}
	}

	// 验证短信验证码（如果需要且是手机登录）
	if in.LoginType == "phone" && in.SmsCode != "" {
		err = s.verifySmsCode(ctx, in.Phone, in.SmsCode, "login")
		if err != nil {
			return nil, errcode.New(ctx, errcode.AuthVerificationCodeInvalid, err)
		}
	}

	// 验证密码
	err = s.verifyPassword(ctx, user.Password, in.Password)
	if err != nil {
		return nil, errcode.New(ctx, errcode.UserInvalidCredentials)
	}

	// 生成JWT令牌
	expiresIn := int64(24 * 60 * 60) // 24小时
	jti := fmt.Sprintf("%d_%d", user.Id, time.Now().Unix())

	claims := jwt.MapClaims{
		"jti":      jti,
		"iss":      "https://auth.goframe-template-single.com",
		"sub":      fmt.Sprintf("%d", user.Id),
		"aud":      "https://api.goframe-template-single.com/v1",
		"iat":      time.Now().Unix(),
		"exp":      time.Now().Add(time.Duration(expiresIn) * time.Second).Unix(),
		"userId":   user.Id,
		"username": user.Name,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	accessToken, err := token.SignedString([]byte("your-secret-key")) // 实际应用中应使用配置的密钥
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonDatabaseError)
	}

	// 更新最后登录信息
	r := g.RequestFromCtx(ctx)
	clientIP := r.GetClientIp()
	clientTime := time.Now()

	_, err = dao.User.Ctx(ctx).
		Where(dao.User.Columns().Id, user.Id).
		Data(do.User{
			LastLoginIp:                   clientIP,
			LastLoginClientTimestamp:      clientTime,
			LastLoginClientTimezoneOffset: 480, // UTC+8
		}).
		Update()
	if err != nil {
		g.Log().Warningf(ctx, "failed to update last login info for user %d: %v", user.Id, err)
	}

	// 记录登录日志
	g.Log().Infof(ctx, "user login successfully: userId=%d, username=%s, ip=%s",
		user.Id, user.Name, clientIP)

	// 构造响应
	out = &model.LoginOutput{
		AccessToken: accessToken,
		TokenType:   "bearer",
		ExpiresIn:   expiresIn,
		User: &model.UserInfo{
			UserId:   user.Id,
			Username: user.Name,
			Email:    user.Email,
			Phone:    user.Phone,
			Status:   consts.UserStatus(user.Status),
		},
	}

	return out, nil
}

// GetProfile 获取用户资料
func (s *sAuth) GetProfile(ctx context.Context, in *model.GetProfileInput) (out *model.GetProfileOutput, err error) {
	var user *entity.User
	err = dao.User.Ctx(ctx).
		Where(do.User{Id: in.UserId}).
		Scan(&user)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonDatabaseError)
	}

	if user == nil {
		return nil, errcode.New(ctx, errcode.UserNotFound)
	}

	// 构造响应
	out = &model.GetProfileOutput{
		UserId:   user.Id,
		Username: user.Name,
		Email:    user.Email,
		Phone:    user.Phone,
		Status:   consts.UserStatus(user.Status),
	}

	return out, nil
}

// GetUserSubject 获取用户主体标识
func (s *sAuth) GetUserSubject(ctx context.Context, userId uint64) string {
	// 从数据库获取用户信息
	var user *entity.User
	err := dao.User.Ctx(ctx).Where(dao.User.Columns().Id, userId).Scan(&user)
	if err != nil || user == nil {
		// 如果用户不存在，返回用户ID作为主体
		return fmt.Sprintf("user_%d", userId)
	}

	// 优先使用用户名作为主体，如果用户名为空则使用邮箱
	if user.Username != "" {
		return user.Username
	}
	if user.Email != "" {
		return user.Email
	}

	// 最后使用用户ID
	return fmt.Sprintf("user_%d", userId)
}

// Init 初始化Casbin管理器
func (s *sAuth) Init(ctx context.Context, db gdb.DB) error {
	// 初始化Casbin
	if err := casbin.InitDefaultEnforcer(db); err != nil {
		return errcode.New(ctx, errcode.CasbinInitFailed)
	}

	// 创建Casbin管理器
	mgr, err := casbin.NewEnforcerManager(db)
	if err != nil {
		return errcode.New(ctx, errcode.CasbinInitFailed)
	}
	s.casbinMgr = mgr

	g.Log().Infof(ctx, "Casbin权限管理器初始化成功")
	return nil
}

// GetUserRoles 获取用户角色列表
func (s *sAuth) GetUserRoles(ctx context.Context, userId uint64) []string {
	// 如果Casbin管理器未初始化，返回默认角色
	if s.casbinMgr == nil {
		return []string{consts.RoleCodeUser}
	}

	// 从数据库查询用户角色
	var roles []*entity.Role
	err := dao.Role.Ctx(ctx).
		As("r").
		InnerJoin(dao.UserRole.Table()+" ur", "ur."+dao.UserRole.Columns().RoleId+" = r."+dao.Role.Columns().Id).
		Where(do.UserRole{
			UserId: userId,
		}).
		Where("r."+dao.Role.Columns().Status, consts.RoleStatusEnabled).
		Scan(&roles)
	if err != nil || len(roles) == 0 {
		return []string{consts.RoleCodeUser}
	}

	// 提取角色编码
	roleCodes := make([]string, 0, len(roles))
	for _, role := range roles {
		roleCodes = append(roleCodes, role.Code)
	}

	return roleCodes
}

// CheckPermission 检查用户权限
func (s *sAuth) CheckPermission(ctx context.Context, userId uint64, resource, action string) (bool, error) {
	if s.casbinMgr == nil {
		return true, nil // 如果未初始化，默认允许
	}

	// 获取用户角色
	roles := s.GetUserRoles(ctx, userId)

	// 检查每个角色的权限
	for _, role := range roles {
		allowed, err := s.casbinMgr.Enforce(role, resource, action)
		if err != nil {
			return false, err
		}
		if allowed {
			return true, nil
		}
	}

	return false, nil
}

// HasRole 检查用户是否有指定角色
func (s *sAuth) HasRole(ctx context.Context, userId uint64, roleCode string) (bool, error) {
	if s.casbinMgr == nil {
		return roleCode == consts.RoleCodeUser, nil
	}

	// 从数据库查询
	count, err := dao.Role.Ctx(ctx).
		As("r").
		InnerJoin(dao.UserRole.Table()+" ur", "ur."+dao.UserRole.Columns().RoleId+" = r."+dao.Role.Columns().Id).
		Where(do.UserRole{
			UserId: userId,
		}).
		Where("r."+dao.Role.Columns().Code, roleCode).
		Where("r."+dao.Role.Columns().Status, consts.RoleStatusEnabled).
		Count()

	return count > 0, err
}

// AddPolicy 添加权限策略
func (s *sAuth) AddPolicy(ctx context.Context, roleCode, resource, action string) error {
	if s.casbinMgr == nil {
		return errcode.New(ctx, errcode.CasbinInitFailed)
	}

	_, err := s.casbinMgr.AddPolicy(roleCode, resource, action)
	if err != nil {
		return errcode.New(ctx, errcode.CommonDatabaseError, err)
	}

	g.Log().Infof(ctx, "添加权限策略成功: role=%s, resource=%s, action=%s", roleCode, resource, action)
	return nil
}

// RemovePolicy 删除权限策略
func (s *sAuth) RemovePolicy(ctx context.Context, roleCode, resource, action string) error {
	if s.casbinMgr == nil {
		return errcode.New(ctx, errcode.CasbinInitFailed)
	}

	_, err := s.casbinMgr.RemovePolicy(roleCode, resource, action)
	if err != nil {
		return errcode.New(ctx, errcode.CommonDatabaseError)
	}

	g.Log().Infof(ctx, "删除权限策略成功: role=%s, resource=%s, action=%s", roleCode, resource, action)
	return nil
}

// GetPolicies 获取所有权限策略
func (s *sAuth) GetPolicies(ctx context.Context) [][]string {
	if s.casbinMgr == nil {
		return [][]string{}
	}
	return s.casbinMgr.GetPolicy()
}

// AddRoleForUser 为用户添加角色
func (s *sAuth) AddRoleForUser(ctx context.Context, userId uint64, roleCode string) error {
	// 检查角色是否存在
	var role *entity.Role
	err := dao.Role.Ctx(ctx).
		Where(do.Role{
			Code:   roleCode,
			Status: consts.RoleStatusEnabled,
		}).
		Scan(&role)
	if err != nil {
		return err
	}
	if role == nil {
		return errcode.New(ctx, errcode.RoleNotFound)
	}

	// 添加用户角色关系
	_, err = dao.UserRole.Ctx(ctx).
		Data(do.UserRole{
			UserId: userId,
			RoleId: role.Id,
		}).
		Insert()
	if err != nil {
		return errcode.New(ctx, errcode.CommonDatabaseError)
	}

	// 添加Casbin角色关系
	if s.casbinMgr != nil {
		_, err = s.casbinMgr.AddRoleForUser(fmt.Sprintf("%d", userId), roleCode)
		if err != nil {
			return errcode.New(ctx, errcode.CommonDatabaseError)
		}
	}

	g.Log().Infof(ctx, "为用户添加角色成功: userId=%d, roleCode=%s", userId, roleCode)
	return nil
}

// RemoveRoleForUser 移除用户的角色
func (s *sAuth) RemoveRoleForUser(ctx context.Context, userId uint64, roleCode string) error {
	// 获取角色ID
	var role *entity.Role
	err := dao.Role.Ctx(ctx).
		Where(do.Role{
			Code: roleCode,
		}).
		Scan(&role)
	if err != nil {
		return err
	}
	if role == nil {
		return errcode.New(ctx, errcode.RoleNotFound)
	}

	// 删除用户角色关系
	_, err = dao.UserRole.Ctx(ctx).
		Where(do.UserRole{
			UserId: userId,
			RoleId: role.Id,
		}).
		Delete()
	if err != nil {
		return errcode.New(ctx, errcode.CommonDatabaseError)
	}

	// 删除Casbin角色关系
	if s.casbinMgr != nil {
		_, err = s.casbinMgr.RemoveRoleForUser(fmt.Sprintf("%d", userId), roleCode)
		if err != nil {
			return errcode.New(ctx, errcode.CommonDatabaseError)
		}
	}

	g.Log().Infof(ctx, "移除用户角色成功: userId=%d, roleCode=%s", userId, roleCode)
	return nil
}

// GetUserList 获取用户列表
func (s *sAuth) GetUserList(ctx context.Context, page, size int) ([]*entity.User, int, error) {
	var users []*entity.User
	var total int

	// 查询总数
	count, err := dao.User.Ctx(ctx).
		Where(do.User{
			Status: consts.RoleStatusEnabled,
		}).
		Count()
	if err != nil {
		return nil, 0, err
	}
	total = count

	// 分页查询
	err = dao.User.Ctx(ctx).
		Where(do.User{
			Status: consts.RoleStatusEnabled,
		}).
		Page(page, size).
		OrderDesc(dao.User.Columns().CreatedAt).
		Scan(&users)
	if err != nil {
		return nil, 0, err
	}

	// 清空密码
	for _, user := range users {
		user.Password = ""
	}

	return users, total, nil
}

// GetRoleList 获取角色列表
func (s *sAuth) GetRoleList(ctx context.Context) ([]*entity.Role, error) {
	var roles []*entity.Role
	err := dao.Role.Ctx(ctx).
		Where(do.Role{
			Status: consts.RoleStatusEnabled,
		}).
		OrderAsc(dao.Role.Columns().Id).
		Scan(&roles)
	return roles, err
}

// GetPermissionList 获取权限列表
func (s *sAuth) GetPermissionList(ctx context.Context) ([]*entity.Permission, error) {
	var permissions []*entity.Permission
	err := dao.Permission.Ctx(ctx).
		Where(do.Permission{
			Status: consts.RoleStatusEnabled,
		}).
		OrderAsc(dao.Permission.Columns().SortOrder).
		Scan(&permissions)
	return permissions, err
}

// CreateUser 创建用户
func (s *sAuth) CreateUser(ctx context.Context, username, password, email, phone string, roleIds []uint64) (*entity.User, error) {
	// 检查用户名是否已存在
	var existUser *entity.User
	err := dao.User.Ctx(ctx).
		Where(do.User{Username: username}).
		Scan(&existUser)
	if err != nil {
		return nil, err
	}
	if existUser != nil {
		return nil, errcode.New(ctx, errcode.UserAlreadyExists)
	}

	// 加密密码
	hashedPassword, err := s.encryptPassword(ctx, password)
	if err != nil {
		return nil, errcode.New(ctx, errcode.CommonInternalServerError, err)
	}

	// 在事务中创建用户和角色关联
	var user *entity.User
	err = dao.User.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 创建用户
		result, err := dao.User.Ctx(ctx).
			Data(do.User{
				Username: username,
				Password: hashedPassword,
				Email:    email,
				Phone:    phone,
				Status:   consts.UserStatusEnabled,
			}).
			Insert()
		if err != nil {
			return err
		}

		userId, err := result.LastInsertId()
		if err != nil {
			return err
		}

		// 查询创建的用户信息
		err = dao.User.Ctx(ctx).
			Where(do.User{Id: uint64(userId)}).
			Scan(&user)
		if err != nil {
			return err
		}

		// 添加用户角色关联
		for _, roleId := range roleIds {
			// 查询角色信息
			var role *entity.Role
			err = dao.Role.Ctx(ctx).
				Where(do.Role{Id: roleId}).
				Scan(&role)
			if err != nil {
				return err
			}
			if role != nil {
				err = s.AddRoleForUser(ctx, user.Id, role.Code)
				if err != nil {
					return err
				}
			}
		}

		return nil
	})

	return user, err
}

// UpdateUser 更新用户
func (s *sAuth) UpdateUser(ctx context.Context, userId uint64, username, email, phone string, roleIds []uint64) error {
	// 检查用户是否存在
	var existUser *entity.User
	err := dao.User.Ctx(ctx).
		Where(do.User{Id: userId}).
		Scan(&existUser)
	if err != nil {
		return err
	}
	if existUser == nil {
		return errcode.New(ctx, errcode.UserNotFound)
	}

	// 如果用户名变更，检查新用户名是否已存在
	if username != "" && username != existUser.Username {
		var otherUser *entity.User
		err := dao.User.Ctx(ctx).
			Where(do.User{Username: username}).
			WhereNot(dao.User.Columns().Id, userId).
			Scan(&otherUser)
		if err != nil {
			return err
		}
		if otherUser != nil {
			return errcode.New(ctx, errcode.UserAlreadyExists)
		}
	}

	// 在事务中更新用户信息和角色关联
	return dao.User.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 更新用户基本信息
		updateData := map[string]any{}
		if username != "" {
			updateData[dao.User.Columns().Username] = username
		}
		if email != "" {
			updateData[dao.User.Columns().Email] = email
		}
		if phone != "" {
			updateData[dao.User.Columns().Phone] = phone
		}

		if len(updateData) > 0 {
			_, err := dao.User.Ctx(ctx).
				Where(do.User{Id: userId}).
				Data(updateData).
				Update()
			if err != nil {
				return err
			}
		}

		// 更新角色关联：先移除所有角色，再添加新角色
		if roleIds != nil {
			// 获取用户当前所有角色
			currentRoles := s.GetUserRoles(ctx, userId)
			// 移除所有当前角色
			for _, roleCode := range currentRoles {
				err := s.RemoveRoleForUser(ctx, userId, roleCode)
				if err != nil {
					return err
				}
			}
			// 添加新角色
			for _, roleId := range roleIds {
				var role *entity.Role
				err := dao.Role.Ctx(ctx).
					Where(do.Role{Id: roleId}).
					Scan(&role)
				if err != nil {
					return err
				}
				if role != nil {
					err := s.AddRoleForUser(ctx, userId, role.Code)
					if err != nil {
						return err
					}
				}
			}
		}

		return nil
	})
}

// DeleteUser 删除用户
func (s *sAuth) DeleteUser(ctx context.Context, userId uint64) error {
	// 检查用户是否存在
	var existUser *entity.User
	err := dao.User.Ctx(ctx).
		Where(do.User{Id: userId}).
		Scan(&existUser)
	if err != nil {
		return err
	}
	if existUser == nil {
		return errcode.New(ctx, errcode.UserNotFound)
	}

	// 在事务中删除用户和所有相关数据
	return dao.User.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 移除用户所有角色
		currentRoles := s.GetUserRoles(ctx, userId)
		for _, roleCode := range currentRoles {
			err := s.RemoveRoleForUser(ctx, userId, roleCode)
			if err != nil {
				return err
			}
		}

		// 删除用户
		_, err := dao.User.Ctx(ctx).
			Where(do.User{Id: userId}).
			Delete()
		return err
	})
}

// CreateRole 创建角色
func (s *sAuth) CreateRole(ctx context.Context, name, code, description string) (*entity.Role, error) {
	// 检查角色编码是否已存在
	var existRole *entity.Role
	err := dao.Role.Ctx(ctx).
		Where(do.Role{Code: code}).
		Scan(&existRole)
	if err != nil {
		return nil, err
	}
	if existRole != nil {
		return nil, errcode.New(ctx, errcode.RoleAlreadyExists)
	}

	// 创建角色
	result, err := dao.Role.Ctx(ctx).
		Data(do.Role{
			Name:        name,
			Code:        code,
			Description: description,
			Status:      consts.RoleStatusEnabled,
		}).
		Insert()
	if err != nil {
		return nil, err
	}

	roleId, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	// 查询创建的角色信息
	var role *entity.Role
	err = dao.Role.Ctx(ctx).
		Where(do.Role{Id: uint64(roleId)}).
		Scan(&role)
	return role, err
}

// UpdateRole 更新角色
func (s *sAuth) UpdateRole(ctx context.Context, roleId uint64, name, code, description string) error {
	// 检查角色是否存在
	var existRole *entity.Role
	err := dao.Role.Ctx(ctx).
		Where(do.Role{Id: roleId}).
		Scan(&existRole)
	if err != nil {
		return err
	}
	if existRole == nil {
		return errcode.New(ctx, errcode.RoleNotFound)
	}

	// 如果角色编码变更，检查新编码是否已存在
	if code != "" && code != existRole.Code {
		var otherRole *entity.Role
		err := dao.Role.Ctx(ctx).
			Where(do.Role{Code: code}).
			WhereNot(dao.Role.Columns().Id, roleId).
			Scan(&otherRole)
		if err != nil {
			return err
		}
		if otherRole != nil {
			return errcode.New(ctx, errcode.RoleAlreadyExists)
		}
	}

	// 更新角色信息
	updateData := map[string]any{}
	if name != "" {
		updateData[dao.Role.Columns().Name] = name
	}
	if code != "" {
		updateData[dao.Role.Columns().Code] = code
	}
	if description != "" {
		updateData[dao.Role.Columns().Description] = description
	}

	if len(updateData) > 0 {
		_, err := dao.Role.Ctx(ctx).
			Where(do.Role{Id: roleId}).
			Data(updateData).
			Update()
		return err
	}

	return nil
}

// DeleteRole 删除角色
func (s *sAuth) DeleteRole(ctx context.Context, roleId uint64) error {
	// 检查角色是否存在
	var existRole *entity.Role
	err := dao.Role.Ctx(ctx).
		Where(do.Role{Id: roleId}).
		Scan(&existRole)
	if err != nil {
		return err
	}
	if existRole == nil {
		return errcode.New(ctx, errcode.RoleNotFound)
	}

	// 在事务中删除角色和相关策略
	return dao.Role.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 删除角色相关的所有策略
		_, err := s.casbinMgr.RemoveNamedPolicy("p", existRole.Code, "", "")
		if err != nil {
			g.Log().Warningf(ctx, "删除角色策略失败: %v", err)
		}

		// 删除角色相关的所有用户角色关联
		_, err = s.casbinMgr.RemoveNamedGroupingPolicy("g", "", existRole.Code)
		if err != nil {
			g.Log().Warningf(ctx, "删除用户角色关联失败: %v", err)
		}

		// 删除角色
		_, err = dao.Role.Ctx(ctx).
			Where(do.Role{Id: roleId}).
			Delete()
		return err
	})
}

// verifyEmailCode 验证邮箱验证码
func (s *sAuth) verifyEmailCode(ctx context.Context, email, code, purpose string) error {
	// 检查是否需要验证码
	config, err := service.Config().GetConfig(ctx, &model.GetConfigInput{
		Key:     consts.ConfigKeyNeedSendEmailCode,
		Default: "false", // 默认不需要验证码
	})
	if err != nil {
		return err
	}

	if !gconv.Bool(config.Value) {
		// 验证码功能已禁用
		return nil
	}

	// 验证码功能已启用，检查验证码
	cacheKey := fmt.Sprintf("email_verification_code:%s_%s", email, purpose)
	cachedCode, err := gcache.Get(ctx, cacheKey)
	if err != nil {
		return errcode.New(ctx, errcode.EmailVerificationCodeInvalid, err)
	}

	if cachedCode == nil {
		return errcode.New(ctx, errcode.EmailVerificationCodeExpired)
	}

	if cachedCode.String() != code {
		return errcode.New(ctx, errcode.EmailVerificationCodeInvalid)
	}

	// 验证成功，删除缓存
	_, _ = gcache.Remove(ctx, cacheKey)
	return nil
}

// verifySmsCode 验证短信验证码
func (s *sAuth) verifySmsCode(ctx context.Context, phone, code, purpose string) error {
	// 检查是否需要验证码
	config, err := service.Config().GetConfig(ctx, &model.GetConfigInput{
		Key:     consts.ConfigKeyNeedSendSmsCode,
		Default: "false", // 默认不需要验证码
	})
	if err != nil {
		return err
	}

	if !gconv.Bool(config.Value) {
		// 验证码功能已禁用
		return nil
	}

	// 验证码功能已启用，检查验证码
	cacheKey := fmt.Sprintf("sms_verification_code:%s_%s", phone, purpose)
	cachedCode, err := gcache.Get(ctx, cacheKey)
	if err != nil {
		return errcode.New(ctx, errcode.EmailVerificationCodeInvalid, err)
	}

	if cachedCode == nil {
		return errcode.New(ctx, errcode.EmailVerificationCodeExpired)
	}

	if cachedCode.String() != code {
		return errcode.New(ctx, errcode.EmailVerificationCodeInvalid)
	}

	// 验证成功，删除缓存
	_, _ = gcache.Remove(ctx, cacheKey)
	return nil
}
