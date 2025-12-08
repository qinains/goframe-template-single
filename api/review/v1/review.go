package v1

import (
	"goframe-template-single/internal/consts"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type (
	// CreateReviewReq 创建评价请求
	CreateReviewReq struct {
		g.Meta `method:"post" path:"/review" summary:"创建评价" tags:"评价系统"`

		ProductId   uint64   `json:"productId" dc:"商品ID" v:"required"`
		OrderId     uint64   `json:"orderId" dc:"订单ID" v:"required"`
		OrderItemId uint64   `json:"orderItemId" dc:"订单项ID" v:"required"`
		Rating      int      `json:"rating" dc:"评分:1=很差,2=较差,3=一般,4=很好,5=非常好" v:"required|in:1,2,3,4,5"`
		Title       string   `json:"title" dc:"评价标题" v:"required|length:1,255"`
		Content     string   `json:"content" dc:"评价内容" v:"required|min:1|max:2000"`
		Images      []string `json:"images" dc:"评价图片列表"`
		Tags        []string `json:"tags" dc:"评价标签"`
		IsAnonymous bool     `json:"isAnonymous" dc:"是否匿名评价"`
	}

	// CreateReviewRes 创建评价响应
	CreateReviewRes struct {
		ReviewId uint64 `json:"reviewId" dc:"评价ID"`
		Message  string `json:"message" dc:"响应消息"`
	}

	// GetReviewListReq 获取评价列表请求
	GetReviewListReq struct {
		g.Meta `method:"get" path:"/reviews" summary:"获取评价列表" tags:"评价系统"`

		ProductId  uint64 `json:"productId" dc:"商品ID" v:"required"`
		Page       int    `json:"page" dc:"页码" v:"min:1"`
		Size       int    `json:"size" dc:"每页数量" v:"min:1|max:100"`
		Rating     int    `json:"rating" dc:"评分过滤" v:"in:1,2,3,4,5"`
		HasImages  bool   `json:"hasImages" dc:"是否有图片"`
		HasContent bool   `json:"hasContent" dc:"是否有内容"`
		SortBy     string `json:"sortBy" dc:"排序方式" v:"in:newest,oldest,most_helpful,highest_rating,lowest_rating"`
	}

	// GetReviewListRes 获取评价列表响应
	GetReviewListRes struct {
		List  []ReviewItemRes `json:"list" dc:"评价列表"`
		Total int             `json:"total" dc:"总数量"`
		Page  int             `json:"page" dc:"当前页码"`
		Size  int             `json:"size" dc:"每页数量"`
	}

	// ReviewItemRes 评价项响应
	ReviewItemRes struct {
		Id                 uint64              `json:"id" dc:"评价ID"`
		ProductId          uint64              `json:"productId" dc:"商品ID"`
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
		CreatedAt          time.Time           `json:"createdAt" dc:"创建时间"`
		UpdatedAt          time.Time           `json:"updatedAt" dc:"更新时间"`
	}

	// GetReviewStatsReq 获取评价统计请求
	GetReviewStatsReq struct {
		g.Meta `method:"get" path:"/review/stats" summary:"获取评价统计" tags:"评价系统"`

		ProductId uint64 `json:"productId" dc:"商品ID" v:"required"`
	}

	// GetReviewStatsRes 获取评价统计响应
	GetReviewStatsRes struct {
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

	// MarkReviewHelpfulReq 标记评价有用请求
	MarkReviewHelpfulReq struct {
		g.Meta `method:"post" path:"/review/{id}/helpful" summary:"标记评价有用" tags:"评价系统"`

		Id        uint64 `path:"id" json:"id" dc:"评价ID" v:"required"`
		IsHelpful bool   `json:"isHelpful" dc:"是否有用" v:"required"`
	}

	// MarkReviewHelpfulRes 标记评价有用响应
	MarkReviewHelpfulRes struct {
		Success      bool `json:"success" dc:"是否成功"`
		HelpfulCount int  `json:"helpfulCount" dc:"有用数量"`
	}

	// ReportReviewReq 举报评价请求
	ReportReviewReq struct {
		g.Meta `method:"post" path:"/review/{id}/report" summary:"举报评价" tags:"评价系统"`

		Id          uint64 `path:"id" json:"id" dc:"评价ID" v:"required"`
		Reason      string `json:"reason" dc:"举报原因" v:"required|length:1,100"`
		Description string `json:"description" dc:"举报描述" v:"max:500"`
	}

	// ReportReviewRes 举报评价响应
	ReportReviewRes struct {
		ReportId uint64 `json:"reportId" dc:"举报ID"`
		Message  string `json:"message" dc:"响应消息"`
	}

	// GetMyReviewsReq 获取我的评价请求
	GetMyReviewsReq struct {
		g.Meta `method:"get" path:"/my/reviews" summary:"获取我的评价" tags:"评价系统"`

		Page      int                 `json:"page" dc:"页码" v:"min:1"`
		Size      int                 `json:"size" dc:"每页数量" v:"min:1|max:50"`
		Status    consts.ReviewStatus `json:"status" dc:"状态过滤" v:"in:10,20,30,99"`
		ProductId uint64              `json:"productId" dc:"商品ID过滤"`
	}

	// GetMyReviewsRes 获取我的评价响应
	GetMyReviewsRes struct {
		List  []MyReviewItemRes `json:"list" dc:"评价列表"`
		Total int               `json:"total" dc:"总数量"`
		Page  int               `json:"page" dc:"当前页码"`
		Size  int               `json:"size" dc:"每页数量"`
	}

	// MyReviewItemRes 我的评价项响应
	MyReviewItemRes struct {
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

	// UpdateReviewReq 更新评价请求
	UpdateReviewReq struct {
		g.Meta `method:"put" path:"/review/{id}" summary:"更新评价" tags:"评价系统"`

		Id      uint64   `path:"id" json:"id" dc:"评价ID" v:"required"`
		Rating  int      `json:"rating" dc:"评分:1=很差,2=较差,3=一般,4=很好,5=非常好" v:"required|in:1,2,3,4,5"`
		Title   string   `json:"title" dc:"评价标题" v:"required|length:1,255"`
		Content string   `json:"content" dc:"评价内容" v:"required|min:1|max:2000"`
		Images  []string `json:"images" dc:"评价图片列表"`
		Tags    []string `json:"tags" dc:"评价标签"`
	}

	// UpdateReviewRes 更新评价响应
	UpdateReviewRes struct {
		Success bool `json:"success" dc:"是否成功"`
	}

	// DeleteReviewReq 删除评价请求
	DeleteReviewReq struct {
		g.Meta `method:"delete" path:"/review/{id}" summary:"删除评价" tags:"评价系统"`

		Id uint64 `path:"id" json:"id" dc:"评价ID" v:"required"`
	}

	// DeleteReviewRes 删除评价响应
	DeleteReviewRes struct {
		Success bool `json:"success" dc:"是否成功"`
	}

	// AdminReviewListReq 管理员获取评价列表请求
	AdminReviewListReq struct {
		g.Meta `method:"get" path:"/admin/reviews" summary:"管理员获取评价列表" tags:"评价系统"`

		Page       int                 `json:"page" dc:"页码" v:"min:1"`
		Size       int                 `json:"size" dc:"每页数量" v:"min:1|max:100"`
		ProductId  uint64              `json:"productId" dc:"商品ID过滤"`
		UserId     uint64              `json:"userId" dc:"用户ID过滤"`
		Status     consts.ReviewStatus `json:"status" dc:"状态过滤" v:"in:10,20,30,99"`
		Rating     int                 `json:"rating" dc:"评分过滤" v:"in:1,2,3,4,5"`
		HasImages  bool                `json:"hasImages" dc:"是否有图片"`
		IsReported bool                `json:"isReported" dc:"是否被举报"`
		Keyword    string              `json:"keyword" dc:"关键词搜索"`
		StartDate  string              `json:"startDate" dc:"开始日期"`
		EndDate    string              `json:"endDate" dc:"结束日期"`
		SortBy     string              `json:"sortBy" dc:"排序方式" v:"in:newest,oldest,most_helpful,highest_rating,lowest_rating,most_reported"`
	}

	// AdminReviewListRes 管理员获取评价列表响应
	AdminReviewListRes struct {
		List  []AdminReviewItemRes `json:"list" dc:"评价列表"`
		Total int                  `json:"total" dc:"总数量"`
		Page  int                  `json:"page" dc:"当前页码"`
		Size  int                  `json:"size" dc:"每页数量"`
	}

	// AdminReviewItemRes 管理员评价项响应
	AdminReviewItemRes struct {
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

	// AdminReviewApprovalReq 管理员审核评价请求
	AdminReviewApprovalReq struct {
		g.Meta `method:"put" path:"/admin/review/{id}/approval" summary:"管理员审核评价" tags:"评价系统"`

		Id           uint64              `path:"id" json:"id" dc:"评价ID" v:"required"`
		Status       consts.ReviewStatus `json:"status" dc:"审核状态:20=发布,30=拒绝,99=隐藏" v:"required|in:20,30,99"`
		AdminReply   string              `json:"adminReply" dc:"管理员回复" v:"max:1000"`
		RejectReason string              `json:"rejectReason" dc:"拒绝原因" v:"max:500"`
	}

	// AdminReviewApprovalRes 管理员审核评价响应
	AdminReviewApprovalRes struct {
		Success bool `json:"success" dc:"是否成功"`
	}

	// AdminReviewReplyReq 管理员回复评价请求
	AdminReviewReplyReq struct {
		g.Meta `method:"post" path:"/admin/review/{id}/reply" summary:"管理员回复评价" tags:"评价系统"`

		Id         uint64 `path:"id" json:"id" dc:"评价ID" v:"required"`
		AdminReply string `json:"adminReply" dc:"管理员回复" v:"required|min:1|max:1000"`
	}

	// AdminReviewReplyRes 管理员回复评价响应
	AdminReviewReplyRes struct {
		Success bool `json:"success" dc:"是否成功"`
	}

	// AdminReviewReportListReq 管理员获取举报列表请求
	AdminReviewReportListReq struct {
		g.Meta `method:"get" path:"/admin/review/reports" summary:"管理员获取举报列表" tags:"评价系统"`

		Page      int                       `json:"page" dc:"页码" v:"min:1"`
		Size      int                       `json:"size" dc:"每页数量" v:"min:1|max:100"`
		Status    consts.ReviewReportStatus `json:"status" dc:"处理状态过滤" v:"in:10,20,30"`
		Reason    string                    `json:"reason" dc:"举报原因过滤"`
		StartDate string                    `json:"startDate" dc:"开始日期"`
		EndDate   string                    `json:"endDate" dc:"结束日期"`
		SortBy    string                    `json:"sortBy" dc:"排序方式" v:"in:newest,oldest,most_reported"`
	}

	// AdminReviewReportListRes 管理员获取举报列表响应
	AdminReviewReportListRes struct {
		List  []*AdminReviewReportItemRes `json:"list" dc:"举报列表"`
		Total int                         `json:"total" dc:"总数量"`
		Page  int                         `json:"page" dc:"当前页码"`
		Size  int                         `json:"size" dc:"每页数量"`
	}

	// AdminReviewReportItemRes 管理员举报项响应
	AdminReviewReportItemRes struct {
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

	// AdminProcessReportReq 管理员处理举报请求
	AdminProcessReportReq struct {
		g.Meta `method:"put" path:"/admin/review/report/{id}/process" summary:"管理员处理举报" tags:"评价系统"`

		Id        uint64              `path:"id" json:"id" dc:"举报ID" v:"required"`
		Status    consts.ReviewStatus `json:"status" dc:"处理状态:20=已发布,99=已忽略" v:"required|in:20,99"`
		AdminNote string              `json:"adminNote" dc:"管理员备注" v:"max:500"`
		Action    string              `json:"action" dc:"处理动作:hide_review=隐藏评价,delete_review=删除评价,warning_user=警告用户" v:"in:hide_review,delete_review,warning_user"`
	}

	// AdminProcessReportRes 管理员处理举报响应
	AdminProcessReportRes struct {
		Success bool `json:"success" dc:"是否成功"`
	}
)
