package validate

import (
	"fmt"
	"gitee.com/starlink-world/astro-im/config"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/locales/en"
	"github.com/go-playground/locales/zh"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	en_translations "github.com/go-playground/validator/v10/translations/en"
	zh_translations "github.com/go-playground/validator/v10/translations/zh"
	"github.com/pkg/errors"
	"net/http"
	"reflect"
	"strings"
)

// locale参数表示翻译后的目标语言
func InitTrans(locale string) (err error) {
	// 修改gin框架中的validator引擎属性，实现定制
	v, _ := binding.Validator.Engine().(*validator.Validate)
	// 注册一个获取json的tag的自定义方法
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})
	zhT := zh.New() // 中文翻译器
	enT := en.New() // 英文翻译器
	// 第一个参数是备用的语言环境，后面的参数是应该支持的语言环境
	uni := ut.New(zhT, zhT, enT)
	// 获取通用的翻译器
	var ok bool
	config.GlobalConf.T, ok = uni.GetTranslator(locale)
	if !ok {
		return fmt.Errorf("validator %s not found", locale)
	}

	// 注册进通用翻译器
	switch locale {
	case "en":
		en_translations.RegisterDefaultTranslations(v, config.GlobalConf.T)
	case "zh":
		zh_translations.RegisterDefaultTranslations(v, config.GlobalConf.T)
	default:
		en_translations.RegisterDefaultTranslations(v, config.GlobalConf.T)
	}
	return
}

// 删除掉表单验证结果的翻译结果中的点以及点之前的内容
func RemoveTopStruct(fields map[string]string) map[string]string {
	rsp := map[string]string{}
	for field, val := range fields {
		key := field[strings.Index(field, ".")+1:]
		rsp[key] = val
	}
	return rsp
}

// 将表单验证的错误信息翻译为目标语言
func HandleValidatorError(ctx *gin.Context, err error) {
	var errDetail, dataInfo interface{}
	errValidation, ok := err.(validator.ValidationErrors)
	if !ok {
		errDetail = err
		dataInfo = "incorrect request parameter"
	} else {
		errDetail = RemoveTopStruct(errValidation.Translate(config.GlobalConf.T))
		dataInfo = errDetail
	}

	config.ApiErrBadRequest.Data = dataInfo
	errWithStack := errors.Wrapf(config.ApiErrBadRequest, "[提示]检查请求参数\n[详情]%v\n", errDetail)
	ctx.AbortWithError(http.StatusOK, errWithStack)
	return
}

// 初始化validator
func InitValidator() error {
	// 初始化通用翻译器
	return InitTrans("en")
}
