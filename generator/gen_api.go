package generator

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"protoc-gen-sdk/pb"
	"regexp"
	"strings"
	"text/template"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
)

var pathParamRe = regexp.MustCompile(`\{([^}]+)\}`)

// QueryField 描述一个展开后的 query 参数
type QueryField struct {
	QueryName string // query 里的参数名，如 "id"、"user_name"
	SwagType  string // swag 类型：integer/string/boolean/number
	Required  bool   // 是否必填
	Comment   string // 字段注释
}

// flattenQueryFields 递归展开 proto 消息的全部字段为 query 参数
// prefix 用于嵌套消息的字段名前缀（如 "filter."），顶层传 ""
func flattenQueryFields(msg *protogen.Message, prefix string) []QueryField {
	if msg == nil {
		return nil
	}
	var result []QueryField
	for _, field := range msg.Fields {
		info := toFieldInfo(field)
		queryName := prefix + info.ProtoName
		// 嵌套消息：继续递归展开（排除 map / repeated 消息字段的复杂情况）
		if field.Message != nil && !field.Desc.IsMap() && !field.Desc.IsList() {
			sub := flattenQueryFields(field.Message, queryName+".")
			result = append(result, sub...)
			continue
		}

		result = append(result, QueryField{
			QueryName: queryName,
			SwagType:  info.SwagType,
			Required:  false, // proto3 默认无 required 概念；如需必填可按业务规则调整
			Comment:   info.Comment,
		})
	}
	return result
}
func buildSwagComment(md *MethodData, inputMsg *protogen.Message) string {
	var sb strings.Builder

	// 基础行
	fmt.Fprintf(&sb, "// @Summary %s\n", md.MethodDoc)
	fmt.Fprintf(&sb, "// @Tags %s\n", md.ServiceSnake)

	// Accept：POST/PUT/PATCH 才加 json
	switch md.HTTPMethod {
	case "POST", "PUT", "PATCH":
		sb.WriteString("// @Accept json\n")
	}
	sb.WriteString("// @Produce json\n")

	if len(md.PathParams) > 0 { // 路径参数
		for _, p := range md.PathParams {
			fmt.Fprintf(&sb, "// @Param %s path %s true \"%s\"\n", p.ProtoName, p.SwagType, p.Comment)
		}
	} else {
		switch md.HTTPMethod {
		case "GET", "HEAD", "DELETE":
			// 把请求结构体打散为 query 参数
			fields := flattenQueryFields(inputMsg, "")
			for _, f := range fields {
				multi := ""
				if strings.Contains(f.SwagType, "[]") {
					multi = "collectionFormat(multi)"
				}
				fmt.Fprintf(&sb, "// @Param %s query %s %s \"%s\" %s\n",
					f.QueryName, f.SwagType, "false", f.Comment, multi)
			}
		case "POST", "PUT", "PATCH":
			fmt.Fprintf(&sb, "// @Param body body pb.%s true \"请求体\"\n", md.ReqType)
		}
	}

	fmt.Fprintf(&sb, "// @Success 200 object pb.%s  \"请求响应Result的data\"\n", md.RespType)
	sb.WriteString("// @Failure 500 object resp.Result \"接口响应的统一外壳Result\"\n")
	fmt.Fprintf(&sb, "// @Router %s [%s]", md.SwagPath, md.HTTPMethod)

	return sb.String()
}

func GenFuncAPI(gen *protogen.Plugin, f *protogen.File) error {
	if !f.Generate {
		// protoc指定是否需要为此文件生成代码；不需要生成则跳过
		return nil
	}

	// 获取当前proto文件对应的Go包名，所有本文件产出的handler共用这个package
	pkgName := string(f.GoPackageName)
	// 获取输出目录
	outRoot := getOutputRoot(gen)

	// 解析单handler模板
	tpl, err := template.New("gin-single").Parse(apiHandlerTemplate)
	if err != nil {
		return err
	}

	// 解析注册文件模板
	regTpl, err := template.New("gin-registry").Parse(apiRegistryTemplate)
	if err != nil {
		return err
	}

	// 解析注册文件模板
	regAppendTpl, err := template.New("gin-append-registry").Parse(apiAppendRegistryTemplate)
	if err != nil {
		return err
	}

	// 遍历proto中定义的所有service服务
	for _, svc := range f.Services {
		// protobuf-go 规范转换后的Go服务结构体名称（已经做驼峰转换）
		svcName := svc.GoName
		svcSnake := toSnakeCase(trimServiceSuffix(svcName))

		// 遍历服务下每一个 RPC 方法
		var routeList []RouteItem
		for _, m := range svc.Methods {
			// 读取方法 option 上自定义扩展,承载 http 路由配置（method、path）
			ext := proto.GetExtension(m.Desc.Options(), pb.E_Http)

			// 类型断言，扩展不存在/类型不对直接返回错误，中断 protoc 生成
			rule, ok := ext.(*pb.HttpRule)
			if !ok || rule == nil {
				return fmt.Errorf("method %s missing ginoptions.http option", m.Desc.FullName())
			}

			// proto扩展里定义的原始路径，一般形式如 /user/{id}
			var httpMethod, httpPath string
			switch {
			case rule.GetGet() != "":
				httpMethod, httpPath = "GET", rule.GetGet()
			case rule.GetPost() != "":
				httpMethod, httpPath = "POST", rule.GetPost()
			case rule.GetPut() != "":
				httpMethod, httpPath = "PUT", rule.GetPut()
			case rule.GetPatch() != "":
				httpMethod, httpPath = "PATCH", rule.GetPatch()
			case rule.GetDelete() != "":
				httpMethod, httpPath = "DELETE", rule.GetDelete()
			case rule.GetHead() != "":
				httpMethod, httpPath = "HEAD", rule.GetHead()
			case rule.GetOptions() != "":
				httpMethod, httpPath = "OPTIONS", rule.GetOptions()
			case rule.GetTrace() != "":
				httpMethod, httpPath = "TRACE", rule.GetTrace()
			case rule.GetConnect() != "":
				httpMethod, httpPath = "CONNECT", rule.GetConnect()
			default:
				return fmt.Errorf("rpc http rule: no pattern set")
			}

			// 使用正则匹配路径中所有 {param} 占位符，提取路径参数名称
			matches := pathParamRe.FindAllStringSubmatch(httpPath, -1)
			var pathParams []*FieldInfo
			for _, sub := range matches {
				// sub[1] 是花括号内部的参数名
				info, _ := getFieldInfo(m.Input, sub[1], true)
				pathParams = append(pathParams, info)
			}

			// 转换proto路径风格{id} → gin路径风格:id
			ginPath := pathParamRe.ReplaceAllString(httpPath, ":$1")

			// 组装单 RPC 渲染数据，传给模板 ginHandlerTemplate
			methodCmt := getMethodComment(m)
			md := MethodData{
				PkgName:      pkgName,                     // Go 包名
				ServiceName:  svcName,                     // 所属服务名称
				ServiceSnake: svcSnake,                    // 所属服务名称(下划线、去后缀)
				RpcName:      m.GoName,                    // RPC 方法的 Go 名称
				ReqType:      m.Input.GoIdent.GoName,      // 请求体 Go 类型名
				RespType:     m.Output.GoIdent.GoName,     // 响应体 Go 类型名
				HTTPMethod:   strings.ToUpper(httpMethod), // http 方法转大写 GET/POST/PUT 等
				HTTPPath:     ginPath,                     // 适配 gin 的路由路径
				SwagPath:     httpPath,                    // 适配 swag 的路由路径
				PathParams:   pathParams,                  // 提取出来的全部路径参数列表
				MethodDoc:    methodCmt,
				ReqFields:    allFieldInfo(m.Input),
			}

			// 预生成swag注释；解决模板渲染实现复杂逻辑可维护性差的问题
			md.SwagComment = buildSwagComment(&md, m.Input)

			// 收集路由
			routeList = append(routeList, RouteItem{
				HTTPMethod: md.HTTPMethod,
				HTTPPath:   md.HTTPPath,
				Handler:    "Handle" + md.RpcName,
				Comment:    methodCmt,
			})

			// 模板每次渲染单个MethodData
			var buf bytes.Buffer
			if err := tpl.Execute(&buf, md); err != nil {
				return err
			}

			// 判断文件是否存在
			relPath := fmt.Sprintf("%s/handler/handle_%s.go", svcSnake, toSnakeCase(m.GoName))
			absPath := filepath.Join(outRoot, relPath)
			_, errStat := os.Stat(absPath)
			if errStat == nil {
				continue // 文件已存在，跳过
			}
			fmt.Fprintln(os.Stderr, "INFO: gen api handler file", absPath)

			// 每个rpc单独生成handle文件
			gf := gen.NewGeneratedFile(relPath, f.GoImportPath)
			_, _ = gf.Write(buf.Bytes())
		}

		// ======== 生成注册文件 ========
		var existing string // 尝试读取注册器内容
		regRel := fmt.Sprintf("%s/handler/registry.go", svcSnake)
		absReg := filepath.Join(outRoot, regRel)
		if b, err := os.ReadFile(absReg); err == nil {
			existing = string(b)
		}

		// 内容为空，全量生成路由注册器
		var regBuf bytes.Buffer
		if existing == "" {
			regData := RegData{
				PkgName:      pkgName,
				Service:      svcName,
				ServiceSnake: svcSnake,
				Routes:       routeList,
			}
			if err := regTpl.Execute(&regBuf, regData); err != nil {
				return err
			}

			regRel := fmt.Sprintf("%s/handler/registry.go", svcSnake)
			absReg := filepath.Join(outRoot, regRel)
			_, errStat := os.Stat(absReg)
			if errStat == nil {
				// 文件已存在，生成副本文件
				regRel = strings.ReplaceAll(regRel, ".go", "_gen.go")
			}
			absReg = filepath.Join(outRoot, regRel)
			fmt.Fprintln(os.Stderr, "INFO: gen api registry file", absReg)
			regGf := gen.NewGeneratedFile(regRel, f.GoImportPath)
			_, _ = regGf.Write(regBuf.Bytes())
		} else {
			// 增量生成路由注册器，查找新增路由
			var newRouteList []RouteItem
			for _, r := range routeList {
				if strings.Contains(existing, r.Handler+",") || strings.Contains(existing, r.Handler+")") { // 用 handler 的唯一标识判断
					continue
				}
				newRouteList = append(newRouteList, r)
			}

			// 存在新增的协议
			if len(newRouteList) > 0 {
				regData := RegData{
					PkgName:      pkgName,
					Service:      svcName,
					ServiceSnake: svcSnake,
					Routes:       newRouteList,
				}
				if err := regAppendTpl.Execute(&regBuf, regData); err != nil {
					return err
				}

				// 插入到代码中对应的位置，其他不动
				var finalBuf bytes.Buffer
				insertPos := findFuncEnd(existing, "RegisterRoute")
				if insertPos > 0 {
					finalBuf.WriteString(existing[:insertPos])
					finalBuf.WriteString(regBuf.String())
					finalBuf.WriteString(existing[insertPos:])
					fmt.Fprintln(os.Stderr, "INFO: append api registry file", absReg)
					regGf := gen.NewGeneratedFile(regRel, f.GoImportPath)
					_, _ = regGf.Write(finalBuf.Bytes())
				}
			}
		}
	}

	return nil
}
