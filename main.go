package main

import (
	gen "protoc-gen-sdk/generator"

	"google.golang.org/protobuf/compiler/protogen"
)

func main() {
	protogen.Options{}.Run(gen.GenFunc)
}
