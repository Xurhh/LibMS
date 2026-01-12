package model

import (
	"encoding/json"
)

type Result struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func (res Result) ToJson() string {
	// 使用 json.Marshal 将结构体转换为 []byte
	jsonBytes, err := json.Marshal(res)
	if err != nil {
		// 如果序列化失败，返回一个空的 JSON 对象字符串
		return "{}"
	}
	// 将 []byte 转换为字符串并返回
	return string(jsonBytes)
}

func Success(data interface{}) Result {
	return Result{
		Code:    200,
		Message: "success",
		Data:    data,
	}
}

func SuccessNodata() Result {
	return Result{
		Code:    200,
		Message: "success",
		Data:    nil,
	}
}

func Error(msg string) Result {
	return Result{
		Code:    400,
		Message: msg,
		Data:    nil,
	}
}
