package handler

import (
	"github.com/hykyle/sdk/core"
)

// RegisterRoute 注册服务全部路由
func RegisterHandler(moduleMgr *core.ModuleManager, moduleHandler *ModuleHandler) {
	// 注册协议处理函数
	pb.RegHandlerC2SCheckObject(moduleMgr, moduleHandler.C2SCheckObject) // 检测摄像头是否出现目标 请求
	// 注册协议处理函数
	pb.RegHandlerC2CCustomData(moduleMgr, moduleHandler.C2CCustomData) // 透传数据 透传
}
