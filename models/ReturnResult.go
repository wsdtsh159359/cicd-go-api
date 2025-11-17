package models

import "github.com/gin-gonic/gin"

// JsonStruct API请求返回统一JSON数据格式
type JsonStruct struct {
	ErrorCode int    `json:"errorCode"` // 状态码
	Success   bool   `json:"success"`   // 返回信息
	Data      any    `json:"data"`      // 返回值
	Error     string `json:"error"`     // 错误信息
}

type JsonErrorStruct struct {
	ErrorCode int    `json:"errorCode"` // 状态码
	Success   bool   `json:"success"`   // 返回信息
	Error     string `json:"error"`     // 错误信息
}

func ReturnSuccess(c *gin.Context, errorCode int, success bool, data any, error string) {
	json := &JsonStruct{ErrorCode: errorCode, Success: success, Data: data, Error: error}
	c.JSON(200, json)
}

func ReturnError(c *gin.Context, errorCode int, success bool, error string) {
	json := &JsonErrorStruct{ErrorCode: errorCode, Success: success, Error: error}
	c.JSON(200, json)
}
