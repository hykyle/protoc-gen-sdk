package user

import (
	"protoc-gen-sdk/pb"

	"github.com/gin-gonic/gin"
	"github.com/hykyle/component/param"
	"github.com/hykyle/component/resp"
	"github.com/hykyle/zlog"
	"go.uber.org/zap"
)

// HandleUserGet 获取用户
// @Summary 获取用户
// @Tags user
// @Produce json
// @Param id query []integer false "id" collectionFormat(multi)
// @Success 200 object pb.UserResp  "请求响应Result的data"
// @Failure 500 object resp.Result "接口响应的统一外壳Result"
// @Router /user/ [GET]
func HandleUserGet(ctx *gin.Context) {
	var req pb.GetUserReq
	req.Id = param.Int64Array(ctx, "id")

	zlog.Info("请求结构体", zap.Any("req", &req))

	// TODO 业务逻辑
	data := &pb.UserResp{}
	resp.ResultData(ctx, data)
}
