package generator

import (
	"strings"
	"unicode"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// 服务路由
type RouteItem struct {
	HTTPMethod string // 方法
	HTTPPath   string // 路径
	Handler    string // 处理函数名
	Comment    string // 处理函数注释
}

type RegData struct {
	PkgName      string
	Service      string
	ServiceSnake string // proto中servic的Go名称（做后缀裁剪）
	Routes       []RouteItem
}

// WsRegData 注册文件渲染数据
type WsRegData struct {
	PkgName  string // 当前proto对应的Go包名
	Handlers []MessageInfo
}

// ServiceData 保留，现在只用来传包名；渲染主体换成单个 MethodData
type ServiceData struct {
	PkgName     string
	ServiceName string
}

// FieldInfo 协议字段的相关信息
type FieldInfo struct {
	ProtoName string // proto 字段名，如 "id"
	ProtoType string // proto 字段类型，如 "int32"
	GoName    string // Go 字段名，如 "Id"
	GoType    string // Go 字段类型，如 "int32"
	SwagType  string // swag 类型：integer/string/boolean/number
	Comment   string // 字段注释
	ParamFunc string // 对应param库类型解析函数
}

// MessageInfo 协议的相关信息
type MessageInfo struct {
	C2SName string // proto 请求消息名，如 "C2SCheckObject"
	S2CName string // proto 响应消息名，如 "S2CCheckObject"
	Comment string // 消息注释
}

type MethodData struct {
	PkgName      string       // 当前proto对应的Go包名
	ServiceName  string       // proto中service的Go名称（未做后缀裁剪）
	ServiceSnake string       // proto中servic的Go名称（做后缀裁剪）
	RpcName      string       // RPC方法的 Go 名称
	ReqType      string       // RPC请求体类型名称
	RespType     string       // RPC响应体类型名称
	HTTPMethod   string       // HTTP请求方法，如 GET / POST
	SwagPath     string       // swag风格的路由路径（{id}）
	HTTPPath     string       // gin风格的路由路径（:id）
	MethodDoc    string       // RPC方法上的proto注释，转为Go的//注释
	ServiceDoc   string       // Service上的proto注释，转为Go的//注释
	SwagComment  string       // 预先拼好的整块 swag 注释
	PathParams   []*FieldInfo // 从路由路径提取出来的路径参数列表
	ReqFields    []*FieldInfo // 请求参数字段信息列表
}

// trimServiceSuffix 去除末尾的 Service 后缀（大小写不敏感）
func trimServiceSuffix(name string) string {
	const suffix = "Service"
	ln := len(name)
	sufLen := len(suffix)
	if ln < sufLen {
		return name
	}
	// 取末尾一段转小写对比
	end := strings.ToLower(name[ln-sufLen:])
	if end == "service" {
		return name[:ln-sufLen]
	}
	return name
}

// toSnakeCase 支持驼峰、下划线混合输入，统一输出 snake_case
func toSnakeCase(s string) string {
	var words []string
	var current strings.Builder

	for _, r := range s {
		switch {
		case r == '_':
			if current.Len() > 0 {
				words = append(words, current.String())
				current.Reset()
			}
		case unicode.IsUpper(r):
			// 遇到大写：
			// 前面有小写，说明新单词起点；前面也是大写，属于连续缩写
			if current.Len() > 0 {
				last := rune(current.String()[current.Len()-1])
				if unicode.IsLower(last) {
					words = append(words, current.String())
					current.Reset()
				}
			}
			current.WriteRune(unicode.ToLower(r))
		default:
			current.WriteRune(r)
		}
	}
	if current.Len() > 0 {
		words = append(words, current.String())
	}
	return strings.Join(words, "_")
}

func getOutputRoot(plugin *protogen.Plugin) string {
	raw := plugin.Request.GetParameter()
	if raw == "" {
		return "."
	}

	items := strings.SplitSeq(raw, ",")
	for item := range items {
		item = strings.TrimSpace(item)
		if after, ok := strings.CutPrefix(item, "out="); ok {
			return after
		}
	}

	// 没有 out=key，整体参数作为目录
	return raw
}

// getFieldComment 合并字段注释：Leading 优先，空则 Trailing，再空则首个非空 LeadingDetached
// 多行注释压成单行，避免破坏 swag 注释格式
func getFieldComment(field *protogen.Field) string {
	if field == nil {
		return ""
	}

	// 1. Leading（紧贴字段上方）
	if doc := strings.TrimSpace(field.Comments.Leading.String()); doc != "" {
		cmt := strings.ReplaceAll(doc, "\n", " ")
		return strings.ReplaceAll(cmt, "// ", "")
	}

	// 2. Trailing（字段行尾）
	if doc := strings.TrimSpace(field.Comments.Trailing.String()); doc != "" {
		cmt := strings.ReplaceAll(doc, "\n", " ")
		return strings.ReplaceAll(cmt, "// ", "")
	}

	// 3. LeadingDetached（上方隔空行的注释块，取首个非空块）
	for _, c := range field.Comments.LeadingDetached {
		if doc := strings.TrimSpace(c.String()); doc != "" {
			cmt := strings.ReplaceAll(doc, "\n", " ")
			return strings.ReplaceAll(cmt, "// ", "")
		}
	}

	return ""
}

func getMethodComment(m *protogen.Method) string {
	if m == nil {
		return ""
	}

	// 1. Leading（紧贴方法上方）
	if doc := strings.TrimSpace(m.Comments.Leading.String()); doc != "" {
		cmt := strings.ReplaceAll(doc, "\n", " ")
		return strings.ReplaceAll(cmt, "// ", "")
	}

	// 2. Trailing（方法行尾）
	if doc := strings.TrimSpace(m.Comments.Trailing.String()); doc != "" {
		cmt := strings.ReplaceAll(doc, "\n", " ")
		return strings.ReplaceAll(cmt, "// ", "")
	}

	// 3. LeadingDetached（上方隔空行的注释块，取首个非空块）
	for _, c := range m.Comments.LeadingDetached {
		if doc := strings.TrimSpace(c.String()); doc != "" {
			cmt := strings.ReplaceAll(doc, "\n", " ")
			return strings.ReplaceAll(cmt, "// ", "")
		}
	}

	return ""
}

func toFieldInfo(field *protogen.Field) *FieldInfo {
	info := &FieldInfo{
		GoName:    field.GoName,
		ProtoName: string(field.Desc.Name()),
		ProtoType: field.Desc.Kind().String(),
		GoType:    ToGoType(field.Desc),
		SwagType:  ToSwagType(field.Desc),
		Comment:   getFieldComment(field),
		ParamFunc: ToParamFunc(field.Desc),
	}

	if info.Comment == "" {
		info.Comment = info.ProtoName
	}
	return info

}

// allFieldInfo 返回结构图全部字段相关信息
func allFieldInfo(msg *protogen.Message) []*FieldInfo {
	if msg == nil {
		return nil
	}

	fields := make([]*FieldInfo, 0, len(msg.Fields))
	for _, field := range msg.Fields {
		fields = append(fields, toFieldInfo(field))
	}
	return fields
}

// getFieldInfo 在msg里按proto字段名查找，返回字段相关信息
func getFieldInfo(msg *protogen.Message, fieldName string, fallback bool) (*FieldInfo, bool) {
	for _, field := range msg.Fields {
		if string(field.Desc.Name()) == fieldName {
			return toFieldInfo(field), true
		}
	}
	// 支持嵌套：如果是嵌套消息，继续递归（简单版本，单层够用）
	for _, field := range msg.Fields {
		if field.Message == nil {
			continue
		}
		if info, ok := getFieldInfo(field.Message, fieldName, fallback); ok {
			return info, true
		}
	}
	// 兜底：msg 只有一个字段时，名字对不上也返回唯一字段
	if len(msg.Fields) == 1 && fallback {
		return toFieldInfo(msg.Fields[0]), true
	}
	return nil, false
}

// ToGoType 把 protobuf Kind 映射成 Go 类型
func ToGoType(field protoreflect.FieldDescriptor) string {
	k := field.Kind()
	prefix := ""
	if field.IsList() {
		prefix = "[]"
	}
	switch k {
	case protoreflect.BoolKind:
		return prefix + "bool"
	case protoreflect.EnumKind:
		return prefix + "int32" // proto 枚举在 Go 里是 int32 别名
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind:
		return prefix + "int32"
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind:
		return prefix + "uint32"
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		return prefix + "int64"
	case protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return prefix + "uint64"
	case protoreflect.FloatKind:
		return prefix + "float32"
	case protoreflect.DoubleKind:
		return prefix + "float64"
	case protoreflect.StringKind:
		return prefix + "string"
	case protoreflect.BytesKind:
		return prefix + "[]byte"
	case protoreflect.MessageKind, protoreflect.GroupKind:
		return prefix + "struct" // 消息/组的具体类型由调用方用 field.Message 补全
	default:
		return prefix + "string"
	}
}

// ToParamFunc 把 protobuf Kind 映射成Go类型解析函数
func ToParamFunc(field protoreflect.FieldDescriptor) string {
	k := field.Kind()
	suffix := ""
	if field.IsList() {
		suffix = "Array"
	}
	switch k {
	case protoreflect.BoolKind:
		return "Bool" + suffix
	case protoreflect.EnumKind:
		return "Int32" + suffix // proto 枚举在 Go 里是 int32 别名
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind:
		return "Int32" + suffix
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind:
		return "Uint32" + suffix
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		return "Int64" + suffix
	case protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return "Uint64" + suffix
	case protoreflect.FloatKind:
		return "Float32" + suffix
	case protoreflect.DoubleKind:
		return "Float64" + suffix
	case protoreflect.StringKind:
		return "String" + suffix
	case protoreflect.BytesKind:
		return "Bytes" + suffix
	case protoreflect.MessageKind, protoreflect.GroupKind:
		return "Struct" + suffix // 消息/组的具体类型由调用方用 field.Message 补全
	default:
		return "String" + suffix
	}
}

// ToSwagType 把 protobuf Kind 映射成 swag 文档类型
func ToSwagType(field protoreflect.FieldDescriptor) string {
	k := field.Kind()
	prefix := ""
	if field.IsList() {
		prefix = "[]"
	}
	switch k {
	case protoreflect.BoolKind:
		return prefix + "boolean"
	case protoreflect.EnumKind:
		return prefix + "integer" // 枚举按整数展示
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind:
		return prefix + "integer"
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind:
		return prefix + "integer"
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		return prefix + "integer"
	case protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return prefix + "integer"
	case protoreflect.FloatKind:
		return prefix + "number"
	case protoreflect.DoubleKind:
		return prefix + "number"
	case protoreflect.StringKind:
		return prefix + "string"
	case protoreflect.BytesKind:
		return prefix + "string"
	case protoreflect.MessageKind, protoreflect.GroupKind:
		return prefix + "object"
	default:
		return prefix + "string"
	}
}

// UpperFirst 首字母大写
func UpperFirst(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}
