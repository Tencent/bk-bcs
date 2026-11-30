// 本目录为上游 grpc-gateway protoc-gen-swagger 的源码拷贝，引用了上游 internal 包，无法在本模块内编译。
// 单独声明为嵌套 module，使其不被父模块的 ./... （go build / golangci-lint）包含。
module github.com/Tencent/bk-bcs/bcs-services/bcs-project-manager/third_party/protoc-gen-swagger

go 1.25.0
