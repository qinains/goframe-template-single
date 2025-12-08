package model

import (
	"goframe-template-single/internal/consts"
	"time"
)

// CreateReviewInput 创建评论输入
type CreateReviewInput struct {
	ProductId   uint64   `json:"productId" dc:"商品ID" v:"required|gt:0#商品ID不能为空|商品ID必须大于0"`
	UserId      uint64   `json:"userId" dc:"用户ID" v:"required|gt:0#用户ID不能为空|用户ID必须大于0"`
	OrderId     uint64   `json:"orderId" dc:"订单ID" v:"required|gt:0#订单ID不能为空|订单ID必须大于0"`
	OrderItemId uint64   `json:"orderItemId" dc:"订单项ID" v:"required|gt:0#订单项ID不能为空|订单项ID必须大于0"`
	Rating      int      `json:"rating" dc:"评分1-5星" v:"required|min:1|max:5#评分不能为空|评分必须在1-5之间"`
	Title       string   `json:"title" dc:"评论标题" v:"required#评论标题不能为空"`
	Content     string   `json:"content" dc:"评论内容" v:"required#评论内容不能为空"`
	Images      []string `json:"images" dc:"评论图片列表"`
	Tags        []string `json:"tags" dc:"评论标签"`
	IsAnonymous bool     `json:"isAnonymous" dc:"是否匿名评价"`
}

// CreateReviewOutput 创建评论输出
type CreateReviewOutput struct {
	Id      uint64 `json:"id" dc:"评论ID"`
	Message string `json:"message" dc:"响应消息"`
}

// GetReviewListInput 获取评论列表输入
type GetReviewListInput struct {
	ProductId  uint64 `json:"productId" dc:"商品ID" v:"required|gt:0#商品ID不能为空|商品ID必须大于0"`
	Page       int    `json:"page" dc:"页码" v:"min:1#页码必须大于0"`
	Size       int    `json:"size" dc:"每页数量" v:"min:1|max:100#每页数量必须在1-100之间"`
	Rating     int    `json:"rating" dc:"评分过滤" v:"in:1,2,3,4,5#评分必须在1-5之间"`
	HasImages  bool   `json:"hasImages" dc:"是否有图片"`
	HasContent bool   `json:"hasContent" dc:"是否有内容"`
	SortBy     string `json:"sortBy" dc:"排序方式" v:"in:newest,oldest,most_helpful,highest_rating,lowest_rating#排序方式不正确"`
}

// GetReviewListOutput 获取评论列表输出
type GetReviewListOutput struct {
	Items []*ReviewItem `json:"items" dc:"评论列表"`
	Total int           `json:"total" dc:"总数量"`
	Page  int           `json:"page" dc:"当前页码"`
	Size  int           `json:"size" dc:"每页数量"`
}

// ReviewItem 评论项
type ReviewItem struct {
	Id                 uint64              `json:"id" dc:"评论ID"`
	ProductId          uint64              `json:"productId" dc:"商品ID"`
	OrderId            uint64              `json:"orderId" dc:"订单ID"`
	UserId             uint64              `json:"userId" dc:"用户ID"`
	UserName           string              `json:"userName" dc:"用户名"`
	UserAvatar         string              `json:"userAvatar" dc:"用户头像"`
	Rating             int                 `json:"rating" dc:"评分"`
	Title              string              `json:"title" dc:"评论标题"`
	Content            string              `json:"content" dc:"评论内容"`
	Images             []string            `json:"images" dc:"评论图片"`
	Tags               []string            `json:"tags" dc:"评论标签"`
	IsAnonymous        bool                `json:"isAnonymous" dc:"是否匿名评价"`
	IsVerifiedPurchase bool                `json:"isVerifiedPurchase" dc:"是否已验证购买"`
	HelpfulCount       int                 `json:"helpfulCount" dc:"有用数"`
	NotHelpfulCount    int                 `json:"notHelpfulCount" dc:"无用数"`
	Status             consts.ReviewStatus `json:"status" dc:"状态:10=待审核,20=已发布,30=已拒绝,99=已隐藏"`
	AdminReply         string              `json:"adminReply" dc:"管理员回复"`
	AdminReplyAt       *time.Time          `json:"adminReplyAt" dc:"管理员回复时间"`
	CreatedAt          time.Time           `json:"createdAt" dc:"创建时间"`
	UpdatedAt          time.Time           `json:"updatedAt" dc:"更新时间"`
}

// GetReviewStatsInput 获取评论统计输入
type GetReviewStatsInput struct {
	ProductId uint64 `json:"productId" dc:"商品ID" v:"required|gt:0#商品ID不能为空|商品ID必须大于0"`
}

// GetReviewStatsOutput 获取评论统计输出
type GetReviewStatsOutput struct {
	ProductId             uint64     `json:"productId" dc:"商品ID"`
	TotalCount            int        `json:"totalCount" dc:"总评价数"`
	AverageRating         float64    `json:"averageRating" dc:"平均评分"`
	GoodRatingRate        float64    `json:"goodRatingRate" dc:"好评率(4-5星占比)"`
	RatingCounts          []int      `json:"ratingCounts" dc:"各星评价数量(1-5星)"`
	VerifiedPurchaseCount int        `json:"verifiedPurchaseCount" dc:"已验证购买评价数"`
	ImageReviewCount      int        `json:"imageReviewCount" dc:"有图评价数"`
	LastReviewId          uint64     `json:"lastReviewId" dc:"最后一条评价ID"`
	LastReviewAt          *time.Time `json:"lastReviewAt" dc:"最后评价时间"`
}

// GetProductReviewCountInput 获取商品评论数输入
type GetProductReviewCountInput struct {
	ProductId uint64 `json:"productId" dc:"商品ID" v:"required|gt:0#商品ID不能为空|商品ID必须大于0"`
}

// GetProductReviewCountOutput 获取商品评论数输出
type GetProductReviewCountOutput struct {
	Count int `json:"count" dc:"评论数"`
}

// MarkReviewHelpfulInput 标记评价有用输入
type MarkReviewHelpfulInput struct {
	ReviewId  uint64 `json:"reviewId" dc:"评价ID" v:"required|gt:0#评价ID不能为空|评价ID必须大于0"`
	UserId    uint64 `json:"userId" dc:"用户ID" v:"required|gt:0#用户ID不能为空|用户ID必须大于0"`
	IsHelpful bool   `json:"isHelpful" dc:"是否有用" v:"required#是否有用不能为空"`
	IpAddress string `json:"ipAddress" dc:"IP地址"`
	UserAgent string `json:"userAgent" dc:"用户代理"`
}

// MarkReviewHelpfulOutput 标记评价有用输出
type MarkReviewHelpfulOutput struct {
	Success      bool `json:"success" dc:"是否成功"`
	HelpfulCount int  `json:"helpfulCount" dc:"有用数量"`
}

// ReportReviewInput 举报评价输入
type ReportReviewInput struct {
	ReviewId    uint64 `json:"reviewId" dc:"评价ID" v:"required|gt:0#评价ID不能为空|评价ID必须大于0"`
	UserId      uint64 `json:"userId" dc:"举报用户ID" v:"required|gt:0#用户ID不能为空|用户ID必须大于0"`
	Reason      string `json:"reason" dc:"举报原因" v:"required#举报原因不能为空"`
	Description string `json:"description" dc:"举报描述"`
}

// ReportReviewOutput 举报评价输出
type ReportReviewOutput struct {
	ReportId uint64 `json:"reportId" dc:"举报ID"`
	Message  string `json:"message" dc:"响应消息"`
}

// GetMyReviewsInput 获取我的评价输入
type GetMyReviewsInput struct {
	UserId    uint64              `json:"userId" dc:"用户ID" v:"required|gt:0#用户ID不能为空|用户ID必须大于0"`
	Page      int                 `json:"page" dc:"页码" v:"min:1#页码必须大于0"`
	Size      int                 `json:"size" dc:"每页数量" v:"min:1|max:50#每页数量必须在1-50之间"`
	Status    consts.ReviewStatus `json:"status" dc:"状态过滤" v:"in:10,20,30,99#状态不正确"`
	ProductId uint64              `json:"productId" dc:"商品ID过滤"`
}

// GetMyReviewsOutput 获取我的评价输出
type GetMyReviewsOutput struct {
	List  []*MyReviewItem `json:"list" dc:"评价列表"`
	Total int             `json:"total" dc:"总数量"`
	Page  int             `json:"page" dc:"当前页码"`
	Size  int             `json:"size" dc:"每页数量"`
}

// MyReviewItem 我的评价项
type MyReviewItem struct {
	Id              uint64              `json:"id" dc:"评价ID"`
	ProductId       uint64              `json:"productId" dc:"商品ID"`
	ProductName     string              `json:"productName" dc:"商品名称"`
	ProductImage    string              `json:"productImage" dc:"商品图片"`
	OrderId         uint64              `json:"orderId" dc:"订单ID"`
	Rating          int                 `json:"rating" dc:"评分"`
	Title           string              `json:"title" dc:"评价标题"`
	Content         string              `json:"content" dc:"评价内容"`
	Images          []string            `json:"images" dc:"评价图片"`
	Status          consts.ReviewStatus `json:"status" dc:"状态:10=待审核,20=已发布,30=已拒绝,99=已隐藏"`
	AdminReply      string              `json:"adminReply" dc:"管理员回复"`
	AdminReplyAt    *time.Time          `json:"adminReplyAt" dc:"管理员回复时间"`
	HelpfulCount    int                 `json:"helpfulCount" dc:"有用数"`
	NotHelpfulCount int                 `json:"notHelpfulCount" dc:"无用数"`
	CreatedAt       time.Time           `json:"createdAt" dc:"创建时间"`
	UpdatedAt       time.Time           `json:"updatedAt" dc:"更新时间"`
}

// UpdateReviewInput 更新评价输入
type UpdateReviewInput struct {
	Id      uint64   `json:"id" dc:"评价ID" v:"required|gt:0#评价ID不能为空|评价ID必须大于0"`
	UserId  uint64   `json:"userId" dc:"用户ID" v:"required|gt:0#用户ID不能为空|用户ID必须大于0"`
	Rating  int      `json:"rating" dc:"评分" v:"required|min:1|max:5#评分不能为空|评分必须在1-5之间"`
	Title   string   `json:"title" dc:"评价标题" v:"required#评价标题不能为空"`
	Content string   `json:"content" dc:"评价内容" v:"required#评价内容不能为空"`
	Images  []string `json:"images" dc:"评价图片"`
	Tags    []string `json:"tags" dc:"评价标签"`
}

// UpdateReviewOutput 更新评价输出
type UpdateReviewOutput struct {
	Success bool `json:"success" dc:"是否成功"`
}

// DeleteReviewInput 删除评价输入
type DeleteReviewInput struct {
	Id     uint64 `json:"id" dc:"评价ID" v:"required|gt:0#评价ID不能为空|评价ID必须大于0"`
	UserId uint64 `json:"userId" dc:"用户ID" v:"required|gt:0#用户ID不能为空|用户ID必须大于0"`
}

// DeleteReviewOutput 删除评价输出
type DeleteReviewOutput struct {
	Success bool `json:"success" dc:"是否成功"`
}

// AdminReviewListInput 管理员获取评价列表输入
type AdminReviewListInput struct {
	Page       int                 `json:"page" dc:"页码" v:"min:1#页码必须大于0"`
	Size       int                 `json:"size" dc:"每页数量" v:"min:1|max:100#每页数量必须在1-100之间"`
	ProductId  uint64              `json:"productId" dc:"商品ID过滤"`
	UserId     uint64              `json:"userId" dc:"用户ID过滤"`
	Status     consts.ReviewStatus `json:"status" dc:"状态过滤" v:"in:10,20,30,99#状态不正确"`
	Rating     int                 `json:"rating" dc:"评分过滤" v:"in:1,2,3,4,5#评分必须在1-5之间"`
	HasImages  bool                `json:"hasImages" dc:"是否有图片"`
	IsReported bool                `json:"isReported" dc:"是否被举报"`
	Keyword    string              `json:"keyword" dc:"关键词搜索"`
	StartDate  string              `json:"startDate" dc:"开始日期"`
	EndDate    string              `json:"endDate" dc:"结束日期"`
	SortBy     string              `json:"sortBy" dc:"排序方式" v:"in:newest,oldest,most_helpful,highest_rating,lowest_rating,most_reported#排序方式不正确"`
}

// AdminReviewListOutput 管理员获取评价列表输出
type AdminReviewListOutput struct {
	List  []*AdminReviewItem `json:"list" dc:"评价列表"`
	Total int                `json:"total" dc:"总数量"`
	Page  int                `json:"page" dc:"当前页码"`
	Size  int                `json:"size" dc:"每页数量"`
}

// AdminReviewItem 管理员评价项
type AdminReviewItem struct {
	Id                 uint64              `json:"id" dc:"评价ID"`
	ProductId          uint64              `json:"productId" dc:"商品ID"`
	ProductName        string              `json:"productName" dc:"商品名称"`
	ProductImage       string              `json:"productImage" dc:"商品图片"`
	OrderId            uint64              `json:"orderId" dc:"订单ID"`
	UserId             uint64              `json:"userId" dc:"用户ID"`
	UserName           string              `json:"userName" dc:"用户名"`
	UserAvatar         string              `json:"userAvatar" dc:"用户头像"`
	Rating             int                 `json:"rating" dc:"评分"`
	Title              string              `json:"title" dc:"评价标题"`
	Content            string              `json:"content" dc:"评价内容"`
	Images             []string            `json:"images" dc:"评价图片"`
	Tags               []string            `json:"tags" dc:"评价标签"`
	IsAnonymous        bool                `json:"isAnonymous" dc:"是否匿名评价"`
	IsVerifiedPurchase bool                `json:"isVerifiedPurchase" dc:"是否已验证购买"`
	HelpfulCount       int                 `json:"helpfulCount" dc:"有用数"`
	NotHelpfulCount    int                 `json:"notHelpfulCount" dc:"无用数"`
	Status             consts.ReviewStatus `json:"status" dc:"状态:10=待审核,20=已发布,30=已拒绝,99=已隐藏"`
	AdminReply         string              `json:"adminReply" dc:"管理员回复"`
	AdminReplyAt       *time.Time          `json:"adminReplyAt" dc:"管理员回复时间"`
	ReportCount        int                 `json:"reportCount" dc:"举报数量"`
	CreatedAt          time.Time           `json:"createdAt" dc:"创建时间"`
	UpdatedAt          time.Time           `json:"updatedAt" dc:"更新时间"`
}

// AdminReviewApprovalInput 管理员审核评价输入
type AdminReviewApprovalInput struct {
	Id           uint64              `json:"id" dc:"评价ID" v:"required|gt:0#评价ID不能为空|评价ID必须大于0"`
	Status       consts.ReviewStatus `json:"status" dc:"审核状态" v:"required|in:20,30,99#审核状态不正确"`
	AdminReply   string              `json:"adminReply" dc:"管理员回复"`
	RejectReason string              `json:"rejectReason" dc:"拒绝原因"`
	ProcessedBy  uint64              `json:"processedBy" dc:"处理人ID" v:"required|gt:0#处理人ID不能为空|处理人ID必须大于0"`
}

// AdminReviewApprovalOutput 管理员审核评价输出
type AdminReviewApprovalOutput struct {
	Success bool `json:"success" dc:"是否成功"`
}

// AdminReviewReplyInput 管理员回复评价输入
type AdminReviewReplyInput struct {
	Id          uint64 `json:"id" dc:"评价ID" v:"required|gt:0#评价ID不能为空|评价ID必须大于0"`
	AdminReply  string `json:"adminReply" dc:"管理员回复" v:"required#管理员回复不能为空"`
	ProcessedBy uint64 `json:"processedBy" dc:"处理人ID" v:"required|gt:0#处理人ID不能为空|处理人ID必须大于0"`
}

// AdminReviewReplyOutput 管理员回复评价输出
type AdminReviewReplyOutput struct {
	Success bool `json:"success" dc:"是否成功"`
}

// AdminReviewReportListInput 管理员获取举报列表输入
type AdminReviewReportListInput struct {
	Page      int                       `json:"page" dc:"页码" v:"min:1#页码必须大于0"`
	Size      int                       `json:"size" dc:"每页数量" v:"min:1|max:100#每页数量必须在1-100之间"`
	Status    consts.ReviewReportStatus `json:"status" dc:"处理状态过滤" v:"in:10,20,30#处理状态不正确"`
	Reason    string                    `json:"reason" dc:"举报原因过滤"`
	StartDate string                    `json:"startDate" dc:"开始日期"`
	EndDate   string                    `json:"endDate" dc:"结束日期"`
	SortBy    string                    `json:"sortBy" dc:"排序方式" v:"in:newest,oldest,most_reported#排序方式不正确"`
}

// AdminReviewReportListOutput 管理员获取举报列表输出
type AdminReviewReportListOutput struct {
	List  []*AdminReviewReportItem `json:"list" dc:"举报列表"`
	Total int                      `json:"total" dc:"总数量"`
	Page  int                      `json:"page" dc:"当前页码"`
	Size  int                      `json:"size" dc:"每页数量"`
}

// AdminReviewReportItem 管理员举报项
type AdminReviewReportItem struct {
	Id            uint64                    `json:"id" dc:"举报ID"`
	ReviewId      uint64                    `json:"reviewId" dc:"评价ID"`
	ReviewTitle   string                    `json:"reviewTitle" dc:"评价标题"`
	ReviewContent string                    `json:"reviewContent" dc:"评价内容"`
	UserId        uint64                    `json:"userId" dc:"举报用户ID"`
	UserName      string                    `json:"userName" dc:"举报用户名"`
	Reason        string                    `json:"reason" dc:"举报原因"`
	Description   string                    `json:"description" dc:"举报描述"`
	Status        consts.ReviewReportStatus `json:"status" dc:"处理状态:10=待处理,20=已处理,30=已忽略"`
	AdminNote     string                    `json:"adminNote" dc:"管理员备注"`
	ProcessedBy   uint64                    `json:"processedBy" dc:"处理人ID"`
	ProcessedAt   *time.Time                `json:"processedAt" dc:"处理时间"`
	CreatedAt     time.Time                 `json:"createdAt" dc:"创建时间"`
	UpdatedAt     time.Time                 `json:"updatedAt" dc:"更新时间"`
}

// AdminProcessReportInput 管理员处理举报输入
type AdminProcessReportInput struct {
	Id          uint64              `json:"id" dc:"举报ID" v:"required|gt:0#举报ID不能为空|举报ID必须大于0"`
	Status      consts.ReviewStatus `json:"status" dc:"处理状态:10=待审核,20=已发布,30=已拒绝,99=已隐藏" v:"required|in:10,20,30,99#处理状态不正确"`
	AdminNote   string              `json:"adminNote" dc:"管理员备注"`
	Action      string              `json:"action" dc:"处理动作" v:"in:hide_review,delete_review,warning_user#处理动作不正确"`
	ProcessedBy uint64              `json:"processedBy" dc:"处理人ID" v:"required|gt:0#处理人ID不能为空|处理人ID必须大于0"`
}

// AdminProcessReportOutput 管理员处理举报输出
type AdminProcessReportOutput struct {
	Success bool `json:"success" dc:"是否成功"`
}
