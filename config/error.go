package config

import "net/http"

// 错误处理的结构体
type ApiError struct {
	Code int         `json:"code"` // 显示在response body
	Msg  string      `json:"msg"`  // 与error有关的上下文信息
	Data interface{} `json:"data"`
}

var (
	ApiErrBadRequest               = NewApiErrorWithData(400, http.StatusText(400), false)
	ApiErrServer                   = NewApiErrorWithData(500, http.StatusText(500), false)
	ApiErrAuthFailed               = NewApiError(100001, "login authentication failed")
	ApiErrUserNotFound             = NewApiError(100002, "user not found")
	ApiErrAlreadyIsFriend          = NewApiError(100003, "already is friend")
	ApiErrMembersNotEnough         = NewApiError(100004, "when creating a group, you must select at least two members")
	ApiErrGroupNotFound            = NewApiError(100005, "group not found")
	ApiErrUpdateGroupInfoEmpty     = NewApiError(100006, "group info can not be empty")
	ApiErrNotGroupUser             = NewApiError(100007, "not group user")
	ApiErrOnlyAdminOperate         = NewApiError(100008, "only admin is allowed to perform this operation")
	ApiErrAdminNotGroupUser        = NewApiError(100009, "admin not group user")
	ApiErrDeleteMemberNotGroupUser = NewApiError(100010, "delete member not group user")
	ApiErrAlreadyBlock             = NewApiError(100011, "you have blocked the friend")
	ApiErrAlreadyBlocked           = NewApiError(100012, "you have been blocked by the friend")
	ApiErrSenderFriendsNumLimited  = NewApiError(100013, "your friends num is limited")
	ApiErrTargetFriendsNumLimited  = NewApiError(100014, "target friends num is limited")
	ApiErrGroupMembersNumLimited   = NewApiError(100015, "group members num is limited")
	ApiErrGroupQrCodeHasExpired    = NewApiError(100016, "orcode has expired")
)

// 有了这个接口，则ApiError变为error类型
func (e *ApiError) Error() string {
	return e.Msg
}

func (e *ApiError) SetData(data interface{}) {
	e.Data = data
}

func NewApiError(Code int, msg string) *ApiError {
	return &ApiError{
		Code: Code,
		Msg:  msg,
	}
}

func NewApiErrorWithData(Code int, msg string, data interface{}) *ApiError {
	return &ApiError{
		Code: Code,
		Msg:  msg,
		Data: data,
	}
}
