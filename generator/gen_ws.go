package generator

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"google.golang.org/protobuf/compiler/protogen"
)

func GenFuncWS(gen *protogen.Plugin, f *protogen.File) error {
	if !f.Generate {
		// protoc指定是否需要为此文件生成代码；不需要生成则跳过
		return nil
	}

	// 获取当前proto文件对应的Go包名，所有本文件产出的handler共用这个package
	pkgName := string(f.GoPackageName)                      // go 的包名
	pkgProto := string(f.Desc.Package().Name())             // proto 命名空间 package
	baseName := strings.TrimSuffix(f.Desc.Path(), ".proto") // 协议文件名
	outRoot := getOutputRoot(gen)                           // 获取输出目录

	// 解析单handler模板
	tpl, err := template.New("ws-single").Parse(wsHandlerTemplate)
	if err != nil {
		return err
	}

	// 解析注册文件模板
	regTpl, err := template.New("ws-registry").Parse(wsRegistryTemplate)
	if err != nil {
		return err
	}
	// 解析注册文件模板
	regAppendTpl, err := template.New("ws-append-registry").Parse(wsAppendRegistryTemplate)
	if err != nil {
		return err
	}

	// 解析注册文件模板
	sdkRegTpl, err := template.New("ws-sdk-registry").Parse(wsSDKRegistryTemplate)
	if err != nil {
		return err
	}

	// 收集本文件所有 C2S 消息，供注册文件使用
	var handlers []MessageInfo

	// 遍历proto中定义的所有消息结构体
	for _, msg := range f.Messages {
		c2sName := msg.GoIdent.GoName

		// 只处理 C2S 前缀的请求消息
		if !strings.HasPrefix(c2sName, "C2S") && !strings.HasPrefix(c2sName, "C2C") {
			continue
		}

		// 推导对应的S2C响应消息名：C2SXxx → S2CXxx; C2CXxx请求响应都一致
		s2cName := strings.ReplaceAll(c2sName, "C2S", "S2C")

		// 校验同文件内是否存在对应 S2C 消息
		if !hasMessage(f, s2cName) {
			return fmt.Errorf("message %s missing paired response message %s", c2sName, s2cName)
		}

		// 取消息注释（复用已有注释提取逻辑，字段级函数对 Message 不适用，单独取）
		comment := getMessageComment(msg)

		info := MessageInfo{
			C2SName: c2sName,
			S2CName: s2cName,
			Comment: comment,
		}
		handlers = append(handlers, info)

		// ======== 生成业务侧Handler处理逻辑 ========
		var buf bytes.Buffer
		if err := tpl.Execute(&buf, info); err != nil {
			return err
		}
		handlerName := strings.ReplaceAll(c2sName, "C2S", "")
		handlerName = strings.ReplaceAll(handlerName, "C2C", "")
		relPath := fmt.Sprintf("%s/handler/handle_%s.go", pkgProto, toSnakeCase(handlerName))
		absPath := filepath.Join(outRoot, relPath)
		if _, errStat := os.Stat(absPath); errStat == nil {
			continue // 跳过已存在的文件
		}
		fmt.Fprintln(os.Stderr, "INFO: gen ws handler file", absPath)
		gf := gen.NewGeneratedFile(relPath, f.GoImportPath)
		_, _ = gf.Write(buf.Bytes())
	}

	// 没有可注册的 handler，跳过注册文件
	if len(handlers) == 0 {
		return nil
	}

	// ======== 生成业务侧注册器文件 ========
	var existing string // 尝试读取注册器内容
	regRel := fmt.Sprintf("%s/handler/registry.go", pkgProto)
	absReg := filepath.Join(outRoot, regRel)
	if b, err := os.ReadFile(absReg); err == nil {
		existing = string(b)
	}

	// 内容为空，全量生成协议注册器
	var regBuf bytes.Buffer
	if existing == "" {
		regData := WsRegData{PkgName: pkgName, Handlers: handlers}
		if err := regTpl.Execute(&regBuf, regData); err != nil {
			return err
		}
		absReg = filepath.Join(outRoot, regRel)
		fmt.Fprintln(os.Stderr, "INFO: gen ws registry file", absReg)
		regGf := gen.NewGeneratedFile(regRel, f.GoImportPath)
		_, _ = regGf.Write(regBuf.Bytes())
	} else {
		// 增量生成协议注册器，查找新增协议
		var newHandlers []MessageInfo
		for _, h := range handlers {
			handlerName := fmt.Sprintf("pb.RegHandler%s(", h.C2SName)
			if strings.Contains(existing, handlerName) { // 用 handler 的唯一标识判断
				continue
			}
			newHandlers = append(newHandlers, h)
		}

		// 存在新增的协议
		if len(newHandlers) > 0 {
			regData := WsRegData{PkgName: pkgName, Handlers: newHandlers}
			if err := regAppendTpl.Execute(&regBuf, regData); err != nil {
				return err
			}

			// 插入到代码中对应的位置，其他不动
			var finalBuf bytes.Buffer
			insertPos := findFuncEnd(existing, "RegisterHandler")
			if insertPos > 0 {
				finalBuf.WriteString(existing[:insertPos])
				finalBuf.WriteString(regBuf.String())
				finalBuf.WriteString(existing[insertPos:])
				fmt.Fprintln(os.Stderr, "INFO: append ws registry file", absReg)
				regGf := gen.NewGeneratedFile(regRel, f.GoImportPath)
				_, _ = regGf.Write(finalBuf.Bytes())
			}
		}
	}

	// ======== 生成SDK侧注册器文件 ========
	var sdkRegBuf bytes.Buffer
	regData := WsRegData{PkgName: pkgName, Handlers: handlers}
	if err := sdkRegTpl.Execute(&sdkRegBuf, regData); err != nil {
		return err
	}
	sdkRegRel := fmt.Sprintf("%s/%s.sdk.go", pkgName, baseName)
	sdkRegGf := gen.NewGeneratedFile(sdkRegRel, f.GoImportPath)
	_, _ = sdkRegGf.Write(sdkRegBuf.Bytes())

	return nil
}

// hasMessage 判断文件中是否存在指定 Go 名称的消息
func hasMessage(f *protogen.File, goName string) bool {
	for _, msg := range f.Messages {
		if msg.GoIdent.GoName == goName {
			return true
		}
	}
	return false
}

// getMessageComment 获取消息注释，优先级与 getFieldComment 一致
func getMessageComment(msg *protogen.Message) string {
	if msg == nil {
		return ""
	}

	// 1. Leading（紧贴消息上方）
	if doc := strings.TrimSpace(msg.Comments.Leading.String()); doc != "" {
		cmt := strings.ReplaceAll(doc, "\n", " ")
		return strings.ReplaceAll(cmt, "// ", "")
	}

	// 2. Trailing（消息行尾）
	if doc := strings.TrimSpace(msg.Comments.Trailing.String()); doc != "" {
		cmt := strings.ReplaceAll(doc, "\n", " ")
		return strings.ReplaceAll(cmt, "// ", "")
	}

	// 3. LeadingDetached（上方隔空行的注释块，取首个非空块）
	for _, c := range msg.Comments.LeadingDetached {
		if doc := strings.TrimSpace(c.String()); doc != "" {
			cmt := strings.ReplaceAll(doc, "\n", " ")
			return strings.ReplaceAll(cmt, "// ", "")
		}
	}

	return ""
}

// findFuncEnd 返回指定函数体右花括号 '}' 的字节偏移
// funcName 例如 "RegisterHandler"
func findFuncEnd(src, funcName string) int {
	// 匹配 "func RegisterHandler("
	sig := "func " + funcName + "("
	idx := strings.Index(src, sig)
	if idx < 0 {
		return -1
	}
	// 从函数签名开始找第一个 '{'（函数体起始）
	open := strings.Index(src[idx:], "{")
	if open < 0 {
		return -1
	}
	open += idx
	// 从 '{' 开始计数，找到匹配的 '}'
	depth := 0
	for i := open; i < len(src); i++ {
		switch src[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i // 右花括号位置，插入点
			}
		}
	}
	return -1
}
