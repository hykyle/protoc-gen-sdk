package handler

import (
	"github.com/hykyle/sdk/core"
	"github.com/hykyle/sdk/utils/ginlog"
)

// RegisterRoute 注册服务全部路由
func RegisterRoute(rg *core.RouterGroupWrap) {
	rg.GET("/user/:id", HandleUserPath, ginlog.DisableLog())       // 获取用户
	rg.GET("/user/", HandleUserGet, ginlog.DisableLog())           // 获取用户
	rg.GET("/user/list", HandleUserList, ginlog.DisableLog())      // 列取用户
	rg.POST("/user/create", HandleUserCreate, ginlog.DisableLog()) // 创建用户

	// 新增路由(不启用的路由要显式注释掉)
	rg.DELETE("/user/:id", HandleUserDelete, ginlog.DisableLog()) // 删除用户
}
