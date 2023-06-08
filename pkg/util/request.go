package util

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
)

// 获取表单或json请求参数
func RequestParams(r *http.Request, res map[string]interface{}) {
	// 获取json数据
	requestJson(r, res)
	if len(res) > 0 {
		return
	}
	// 获取表单数据
	requestForm(r, res)
}

// 获取json数据
func requestJson(r *http.Request, res map[string]interface{}) {
	bodyRes, err := io.ReadAll(r.Body)
	if err != nil {
		return
	}
	// 不加该代码，后面接口获取不到参数，可重复读取r.body
	r.Body = io.NopCloser(bytes.NewReader(bodyRes))
	if err := json.Unmarshal(bodyRes, &res); err != nil {
		return
	}
}

// 获取form数据
func requestForm(r *http.Request, res map[string]interface{}) {
	_ = r.ParseMultipartForm(10 << 20)
	MapArrStringToInterface(r.Form, res)
}
