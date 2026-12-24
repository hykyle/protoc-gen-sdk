package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/hykyle/component/resp"
	"github.com/hykyle/component/param"
	"github.com/hykyle/zlog"
	"go.uber.org/zap"
)

// HandleUserCreate 创建用户
// @Summary 创建用户
// @Tags user
// @Accept json
// @Produce json
// @Param body body pb.CreateUserReq true "请求体"
// @Success 200 object pb.UserResp  "请求响应Result的data"
// @Failure 500 object resp.Result "接口响应的统一外壳Result"
// @Router /user/create [POST]
func HandleUserCreate(ctx *gin.Context) {
	var req pb.CreateUserReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		zlog.Warn(err.Error())
		resp.ResultError(ctx, err)
		return
	}

	zlog.Info("请求结构体", zap.Any("req", &req))

	// TODO 业务逻辑
	data := &pb.UserResp{}
	resp.ResultData(ctx, data)
}
