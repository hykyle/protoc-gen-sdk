package generator

import (
	"google.golang.org/protobuf/compiler/protogen"
)

// GenFunc 是 protoc 插件的生成主逻辑：
// 遍历 proto 文件 RPC 方法，为每一个带 ginoptions.http 扩展的 RPC 单独生成一个 gin handler 文件
func GenFunc(gen *protogen.Plugin) error {
	// 遍历 protoc 当前批次要求生成代码的所有 proto 文件描述
	for _, f := range gen.Files {
		err := GenFuncAPI(gen, f)
		if err != nil {
			return err
		}

		err = GenFuncWS(gen, f)
		if err != nil {
			return err
		}
	}
	return nil
}
