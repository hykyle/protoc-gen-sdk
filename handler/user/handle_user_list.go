package user

import (
	"protoc-gen-sdk/pb"

	"github.com/gin-gonic/gin"
	"github.com/hykyle/component/param"
	"github.com/hykyle/component/resp"
	"github.com/hykyle/zlog"
	"go.uber.org/zap"
)

// HandleUserList 列取用户
// @Summary 列取用户
// @Tags user
// @Produce json
// @Param age query []integer false "年龄,必填" collectionFormat(multi)
// @Param sex query string false "性别"
// @Success 200 object pb.ListUserResp  "请求响应Result的data"
// @Failure 500 object resp.Result "接口响应的统一外壳Result"
// @Router /user/list [GET]
func HandleUserList(ctx *gin.Context) {
	var req pb.ListUserReq
	req.Age = param.Int64Array(ctx, "age")
	req.Sex = param.String(ctx, "sex")

	zlog.Info("请求结构体", zap.Any("req", &req))

	// TODO 业务逻辑
	data := &pb.ListUserResp{}
	resp.ResultData(ctx, data)
}
