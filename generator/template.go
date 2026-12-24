package generator

// 单方法模板：只接收 MethodData
const apiHandlerTemplate = `
package handler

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
package handler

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

// 单方法模板：只接收 MethodData
const wsHandlerTemplate = `
package handler

import (
	"github.com/hykyle/sdk/core"
	"github.com/hykyle/zlog"
)

// Handle{{.C2SName}} {{.Comment}}
func (m *ModuleHandler) {{.C2SName}}(ctx *core.Context, req *pb.C2SCheckObject) error {
	rsp := &pb.{{.S2CName}}{Resp: OK()}
	defer ctx.Reply(rsp)

	// 获取所属的房间
	rm := m.GetRoom(ctx.RoomID())
	if rm == nil {
		zlog.Warn("room not found", zapUR(ctx)...)
		rsp.Resp = Code(CodeRoomNotFound)
		return nil
	}

	// TODO 实现房间内的业务逻辑

	return nil
}
`

// 服务注册模板，接收RegData
const wsRegistryTemplate = `
package handler

import (
	"github.com/hykyle/sdk/core"
)

// RegisterRoute 注册服务全部路由
func RegisterHandler(moduleMgr *core.ModuleManager, moduleHandler *ModuleHandler) {
{{- range .Handlers}}
	// 注册协议处理函数
	pb.RegHandler{{.C2SName}}(moduleMgr, moduleHandler.{{.C2SName}}) // {{.Comment}}
{{- end}}
}
`
