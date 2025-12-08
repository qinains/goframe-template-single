package consts

// =====================================================
// 会员等级系统相关常量
// =====================================================

// 会员状态常量
type MemberStatus int8

const (
	MemberStatusAll      MemberStatus = 0  // 全部
	MemberStatusActive   MemberStatus = 10 // 正常
	MemberStatusFrozen   MemberStatus = 20 // 冻结
	MemberStatusDisabled MemberStatus = 99 // 禁用
)

// 会员标签常量
type MemberTag string

const (
	MemberTagNew        MemberTag = "new"        // 新用户
	MemberTagActive     MemberTag = "active"     // 活跃用户
	MemberTagVip        MemberTag = "vip"        // VIP用户
	MemberTagLoyal      MemberTag = "loyal"      // 忠诚用户
	MemberTagWhale      MemberTag = "whale"      // 高价值用户
	MemberTagDormant    MemberTag = "dormant"    // 休眠用户
	MemberTagRisk       MemberTag = "risk"       // 风险用户
	MemberTagInfluencer MemberTag = "influencer" // 意见领袖
)

// 签到状态常量
type SignStatus int8

const (
	SignStatusAll      SignStatus = 0  // 全部
	SignStatusMissed   SignStatus = 10 // 未签到
	SignStatusSigned   SignStatus = 20 // 已签到
	SignStatusRepaired SignStatus = 30 // 补签
)

// 任务状态常量
type TaskStatus int8

const (
	TaskStatusAll       TaskStatus = 0  // 全部
	TaskStatusPending   TaskStatus = 10 // 待完成
	TaskStatusCompleted TaskStatus = 20 // 已完成
	TaskStatusReward    TaskStatus = 30 // 已领取
	TaskStatusExpired   TaskStatus = 40 // 已过期
)

// 会员卡状态常量
type CardStatus int8

const (
	CardStatusAll      CardStatus = 0  // 全部
	CardStatusActive   CardStatus = 10 // 正常
	CardStatusExpired  CardStatus = 20 // 过期
	CardStatusLost     CardStatus = 30 // 挂失
	CardStatusDisabled CardStatus = 99 // 禁用
)
