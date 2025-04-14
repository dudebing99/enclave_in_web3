package utils

import (
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func Marshal(m proto.Message) string {
	marshallOpts := protojson.MarshalOptions{
		Multiline:       false, // 多行输出（更漂亮）
		Indent:          "",    // 缩进格式
		EmitUnpopulated: true,  // 输出未赋值字段（默认值）
		UseProtoNames:   true,  // 使用 proto 原字段名（驼峰）
		UseEnumNumbers:  true,  // 是否将枚举显示为数字（false 显示名字）
	}

	jsonBytes, err := marshallOpts.Marshal(m)
	CheckError(err)

	return string(jsonBytes)
}

func Unmarshal(jsonBytes []byte, pb proto.Message) {
	unmarshalOpts := protojson.UnmarshalOptions{
		DiscardUnknown: true, // 忽略 JSON 中多余的字段
		AllowPartial:   true, // 允许部分字段缺失
	}

	err := unmarshalOpts.Unmarshal(jsonBytes, pb)
	CheckError(err)

	return
}
