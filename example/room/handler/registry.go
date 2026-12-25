package handler

import (
	"protoc-gen-sdk/modules/pb"

	"github.com/hykyle/sdk/core"
)

// RegisterRoute 注册服务全部路由
func RegisterHandler(moduleMgr *core.ModuleManager, moduleHandler *ModuleHandler) {
	pb.RegHandlerC2CCustomData(moduleMgr, moduleHandler.C2CCustomData) // 透传数据 透传

	// 新增协议(不启用的协议要显式注释掉)
	pb.RegHandlerC2SCheckObject(moduleMgr, moduleHandler.C2SCheckObject) // 检测摄像头是否出现目标 请求
}
