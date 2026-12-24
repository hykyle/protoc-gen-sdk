# go get github.com/gogo/protobuf/protoc-gen-gofast

protoc -I . --gme_out=../ --gofast_out=../ *.proto

# protoc 命令格式:--gin_out=A:B
#   A: 插件参数，进入 `plugin.Request.GetParameter()`
#   B: protoc 输出基础目录，插件原生拿不到
# --gin_out=../:../ 两次传../参数,分别是传给插件和protoc

# proto 目录下执行
protoc --go_out=../ ginoptions.proto


rm -rf ../output/*; protoc --go_out=:../ --sdk_out=../output:../output ./*.proto



# 生成代码后，再代码目录下执行以下命令生成swagger文档
swag init --parseDependencyLevel 1 

# 网页打开swag
http://127.0.0.1:8080/swagger/index.html