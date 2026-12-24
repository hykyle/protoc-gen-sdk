package user

import (
	"protoc-gen-sdk/pb"

	"github.com/gin-gonic/gin"
	"github.com/hykyle/component/param"
	"github.com/hykyle/component/resp"
	"github.com/hykyle/zlog"
	"go.uber.org/zap"
)

// HandleUserPath 获取用户
// @Summary 获取用户
// @Tags user
// @Produce json
// @Param id path integer true "id"
// @Success 200 object pb.UserResp  "请求响应Result的data"
// @Failure 500 object resp.Result "接口响应的统一外壳Result"
// @Router /user/{id} [GET]
func HandleUserPath(ctx *gin.Context) {
	var req pb.PathUserReq
	req.Id = param.PathInt64(ctx, "id")

	zlog.Info("请求结构体", zap.Any("req", &req))

	// TODO 业务逻辑
	data := &pb.UserResp{}
	resp.ResultData(ctx, data)
}
