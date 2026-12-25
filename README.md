# SDK框架的Handler脚手架生成工具

## 作用

此工具适用于前后端面向proto协议开发的场景，先设计好接口协议proto文件，在进行代码开发。

proto协议文件经过审核之后，用此工具快速生成SDK框架的Handler，支持API和WebSocket接口Handler。

其中API接口会自动生成swag的注释，使用swag init --parseDependencyLevel 1命令即可生成swagger文档。

结合另一个基于库表模型生成所有索引各查询范式的基础函数生成工具，可以极大地提高代码的稳定性、可靠性和开发效率，进行大范围的技术兜底。

go的swag页面地址通常为：[127.0.0.1:8080/swagger/index.html](http://127.0.0.1:8080/swagger/index.html)

**大模型达不到100%的稳定性**

## Proto协议

## 协议约定

为了能够在同一个工具同时支持WebSocket和HTTP接口，需要明确区分二者的协议。因此明确限定协议前后缀格式。

同时可以通过文件名区分二者的协议。如http的协议文件名加_api后缀。

### WebSocket接口

协议前缀统一要求：

* 客户端请求前缀为：C2S (Client  -> Server)
* 服务端响应前缀为：S2C (Server -> Client)
* 服务端透传前缀为：C2C (Client -> Server ->Client)
* 数据对象无前缀。
* C1请求服务的协议流程：
* ```
  C1       S
  C2S ---> |
  S2C <--- |
  ```
* C1请求服务端并通知C2的协议流程：
* ```
  C1       S       C2
  C2S ---> | ----> S2CNotice
  S2C <--- |
  ```
* C1给C2透传的协议流程：
* ```
  C1       S       C2
  C2C ---> | ----> C2C
  S2C <--- |
  ```

### HTTP接口

API解析消息协议后缀统一要求：

* 客户端请求后缀为：XXXReq
* 服务端响应后缀为：XXXResp
* 用service的RPC接口定义API接口

### 协议解析和代码生成

命令：

```Shell
protoc --go_out=:../ --sdk_out=../:../ ./*.proto
```

生成工具会跳过已存在的handler文件，不会对已存在的代码产生影响。registry.go文件若已存在，则会生成一个副本registry_gen.go文件，可从中调出要启用的路由后删除文件。

> protoc 命令格式:--gin_out=A:B

> A: 插件参数，进入 `plugin.Request.GetParameter()`

> B: protoc 输出基础目录，插件原生拿不到

> --gin_out=../:../ 插件和protoc输出的根目录要一样

### 协议定义

### HTTP接口协议定义

利用protobuf的service语法，来定义web服务的API接口。生成工具利用protoc解析协议后，使用模板渲染出golang代码。

```ProtoBuf
syntax = "proto3";

package api;
option go_package = "./pb;pb";

import "ginoptions.proto";

// 获取用户信息请求
message PathUserReq {
  int64 id = 1;
}

// 获取用户信息请求
message GetUserReq {
  repeated int64 id = 1;
}

message ListUserReq {
  // 年龄,必填
  repeated int64 age = 1; 
  string sex = 2; // 性别
}

message ListUserResp {
  repeated UserResp users = 1;
}
// 创建用户请求
message CreateUserReq {
  string name = 1;
  int32 age = 2;
}

message DeleteUserReq {
  string id = 1;
}
message UserResp {
  int32 id = 1;
  string name = 2;
  int32 age = 3;
}

service UserService {
  // 获取用户
  rpc UserPath(PathUserReq) returns (UserResp) {
    option (ginoptions.http) = { // 自定义选项
      get: "/user/{id}"
    };
  }

  // 获取用户
  rpc UserGet(GetUserReq) returns (UserResp) {
    option (ginoptions.http) = { // 自定义选项
      get: "/user/"
    };
  }

  // 列取用户
  rpc UserList(ListUserReq) returns (ListUserResp) {
    option (ginoptions.http) = { // 自定义选项
      get: "/user/list"
    };
  }

  // 删除用户
  rpc UserDelete(DeleteUserReq) returns (UserResp) {
    option (ginoptions.http) = {
      delete: "/user/{id}"
    };
  }

  // 创建用户
  rpc UserCreate(CreateUserReq) returns (UserResp) { 
    option (ginoptions.http) = {
      post: "/user/create"
    };
  }
}
```
