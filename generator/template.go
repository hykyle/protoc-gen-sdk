package generator

// 单方法模板：只接收 MethodData
// 单方法模板：只接收 MethodData
const apiHandlerTemplate = `
package {{.ServiceSnake}}

import (
	"github.com/gin-gonic/gin"
	"github.com/hykyle/component/resp"
	"github.com/hykyle/component/param"
	"github.com/hykyle/zlog"
	"go.uber.org/zap"
)

// Handle{{.RpcName}} {{.MethodDoc}}
{{.SwagComment}}
func Handle{{.RpcName}}(ctx *gin.Context) {
	var req pb.{{.ReqType}}
	{{- if .PathParams}}
	{{- range .PathParams}}
	req.{{.GoName}} = param.Path{{.ParamFunc}}(ctx, "{{.ProtoName}}")
	{{- end}}

	{{- else if eq .HTTPMethod "GET" "HEAD" "DELETE"}}
	{{- range .ReqFields}}
	req.{{.GoName}} = param.{{.ParamFunc}}(ctx, "{{.ProtoName}}")
	{{- end}}

	{{- else if eq .HTTPMethod "POST" "PUT" "PATCH"}}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		zlog.Warn(err.Error())
		resp.ResultError(ctx, err)
		return
	}
	{{- end}}

	zlog.Info("请求结构体", zap.Any("req", &req))

	// TODO 业务逻辑
	data := &pb.{{.RespType}}{}
	resp.ResultData(ctx, data)
}
`

// 服务注册模板，接收RegData
const apiRegistryTemplate = `
package {{.ServiceSnake}}

import (
	"github.com/hykyle/sdk/core"
	"github.com/hykyle/sdk/utils/ginlog"
)

// RegisterRoute 注册服务全部路由
func RegisterRoute(rg *core.RouterGroupWrap) {
{{- range .Routes}}
	rg.{{.HTTPMethod}}("{{.HTTPPath}}", {{.Handler}}, ginlog.DisableLog()) // {{.Comment}}
{{- end}}
}
`
