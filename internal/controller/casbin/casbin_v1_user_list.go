package casbin

import (
	"context"

	v1 "goframe-template-single/api/casbin/v1"
	"goframe-template-single/internal/consts"
	"goframe-template-single/internal/service"
)

// UserList 获取用户列表请求
func (c *ControllerV1) UserList(ctx context.Context, req *v1.UserListReq) (res *v1.UserListRes, err error) {
	// 获取用户列表
	users, total, err := service.Auth().GetUserList(ctx, req.Page, req.Size)
	if err != nil {
		return nil, err
	}

	// 转换用户信息
	userInfos := make([]*v1.UserInfo, 0, len(users))
	for _, user := range users {
		userInfos = append(userInfos, &v1.UserInfo{
			UserId:   uint64(user.Id),
			Username: user.Username,
			Email:    user.Email,
			Phone:    user.Phone,
			Status:   consts.UserStatus(user.Status),
		})
	}

	// 构造响应
	res = &v1.UserListRes{
		List:  userInfos,
		Total: total,
		Page:  req.Page,
	}

	return res, nil
}
