package handler

import (
	"github.com/hykyle/sdk/core"
	"github.com/hykyle/zlog"
)

// HandleC2SCheckObject 检测摄像头是否出现目标 请求
func (m *ModuleHandler) C2SCheckObject(ctx *core.Context, req *pb.C2SCheckObject) error {
	rsp := &pb.S2CCheckObject{Resp: OK()}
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
