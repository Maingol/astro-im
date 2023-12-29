package api

import (
	"gitee.com/starlink-world/astro-im/internal/logic/domain/friend"
	gu_repo "gitee.com/starlink-world/astro-im/internal/logic/domain/group/repo"
	group_service "gitee.com/starlink-world/astro-im/internal/logic/domain/group/service"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/message/model"
	message_service "gitee.com/starlink-world/astro-im/internal/logic/domain/message/service"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/message_report/service"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/user"
	"gitee.com/starlink-world/astro-im/internal/logic/reqs"
	"gitee.com/starlink-world/astro-im/pkg/proto/pb"
	"gitee.com/starlink-world/astro-im/pkg/validate"
	"github.com/gin-gonic/gin"
	"net/http"
)

// @Summary 发送消息
// @Description
// @Tags    消息
// todo 鉴权字段
// @Param   json body reqs.SendMessageReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/chat/send/one [POST]
func SendMessageToFriend(ctx *gin.Context) {
	var req reqs.SendMessageReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	msgType, err := message_service.GetMsgType(req.Content)
	if err != nil {
		ctx.Error(err)
		return
	}

	if msgType == int32(pb.PushCode_PC_GROUP_MESSAGE) {
		isGroupVisible, err := gu_repo.GroupRepo.IsGroupVisible(req.ReceiverUuid)
		if err != nil {
			ctx.Error(err)
			return
		}

		if !isGroupVisible {
			if err = gu_repo.GroupRepo.SetGroupAvisible(req.ReceiverUuid); err != nil {
				ctx.Error(err)
				return
			}

			if err = gu_repo.GroupRepo.SetLastSeqBeforeVisible(req.ReceiverUuid); err != nil {
				ctx.Error(err)
				return
			}

			msgRule := model.GroupNoticeMsgRule{
				Text:      "{1} invited you to join the group chat",
				Rule:      map[string][]string{"{1}": {req.FromUuid}},
				BlackUuid: req.FromUuid,
			}

			if err = message_service.SendGroupNoticeMsg(req.ReceiverUuid, &msgRule); err != nil {
				ctx.Error(err)
				return
			}
		}

		if err = message_service.SendMessageToGroup(req, nil); err != nil {
			ctx.Error(err)
			return
		}

		ctx.JSON(http.StatusOK, reqs.GeneralRes{
			Code: http.StatusOK,
			Msg:  http.StatusText(http.StatusOK),
			Data: true,
		})

		return
	}

	if err := message_service.SendMessageToSingleFriend(req); err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: true,
	})
}

// @Summary 获取消息列表
// @Description
// @Tags    消息
// @Param   json body reqs.GetMsgListReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/chat/msg/list [POST]
func GetMsgList(ctx *gin.Context) {
	var req reqs.GetMsgListReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	data, err := message_service.GetMessageList(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.Data(http.StatusOK, "application/x-protobuf", data)
}

// @Summary 获取离线消息（不支持漫游）
// @Description
// @Tags    消息
// @Param   json body reqs.GetOfflineMsgListReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/chat/msg/offline [POST]
func GetOfflineMsgList(ctx *gin.Context) {
	var req reqs.GetOfflineMsgListReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	data, err := message_service.GetOfflineMsg(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: data,
	})
}

// @Summary 搜索好友
// @Description
// @Tags    好友
// @Param   json body reqs.SearchFriendReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/friend/search [POST]
func SearchFriend(ctx *gin.Context) {
	var req reqs.SearchFriendReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	data, err := user.SearchFriendByEmail(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: data,
	})
}

// @Summary 添加好友
// @Description
// @Tags    好友
// @Param   json body reqs.AddFriendReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/friend/add [POST]
func AddFriend(ctx *gin.Context) {
	var req reqs.AddFriendReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	err := friend.AddFriend(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: true,
	})
}

// @Summary 删除好友
// @Description
// @Tags    好友
// @Param   json body reqs.DeleteFriendReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/friend/delete [POST]
func DeleteFriend(ctx *gin.Context) {
	var req reqs.DeleteFriendReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	err := friend.DeleteFriend(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: true,
	})
}

// @Summary 拉黑好友
// @Description
// @Tags    好友
// @Param   json body reqs.BlockFriendReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/friend/block [POST]
func BlockFriend(ctx *gin.Context) {
	var req reqs.BlockFriendReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	err := friend.BlockFriend(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: true,
	})
}

// @Summary 用户查询黑名单列表
// @Description
// @Tags    好友
// @Param   json body reqs.GetBlackListReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/friend/blacklist [POST]
func GetBlackList(ctx *gin.Context) {
	var req reqs.GetBlackListReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	data, err := friend.GetBlackList(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: data,
	})
}

// @Summary 移出黑名单
// @Description
// @Tags    好友
// @Param   json body reqs.BlackListRemoveReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/friend/blacklist/remove [POST]
func BlackListRemove(ctx *gin.Context) {
	var req reqs.BlackListRemoveReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	err := friend.BlackListRemove(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: true,
	})
}

// @Summary 同意好友申请
// @Description
// @Tags    好友
// @Param   json body reqs.AcceptFriendApplyReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/friend/accept [POST]
func AcceptFriendApply(ctx *gin.Context) {
	var req reqs.AcceptFriendApplyReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	err := friend.AgreeAddFriend(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: true,
	})
}

// @Summary 获取好友列表
// @Description
// @Tags    好友
// @Param   json body reqs.GetFriendListReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/friend/list [POST]
func GetFriendList(ctx *gin.Context) {
	var req reqs.GetFriendListReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	friends, err := friend.GetFriendsInfo(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: friends,
	})
}

// @Summary 获取好友申请列表
// @Description
// @Tags    好友
// @Param   json body reqs.GetFriendApplyListReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/friend/apply/list [POST]
func GetFriendApplyList(ctx *gin.Context) {
	var req reqs.GetFriendApplyListReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	friends, err := friend.GetFriendsApplyInfo(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: friends,
	})
}

// @Summary 创建群组
// @Description
// @Tags    群组
// @Param   json body reqs.CreateGroupReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/group/create [POST]
func CreateGroup(ctx *gin.Context) {
	var req reqs.CreateGroupReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	gUuid, err := group_service.CreateOneGroup(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: gUuid,
	})
}

// @Summary 解散群组
// @Description
// @Tags    群组
// @Param   json body reqs.DisbandGroupReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/group/disband [POST]
func DisbandGroup(ctx *gin.Context) {
	var req reqs.DisbandGroupReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	err := group_service.DisbandGroup(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: true,
	})
}

// @Summary 退出群组
// @Description
// @Tags    群组
// @Param   json body reqs.LeaveGroupReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/group/user/leave [POST]
func LeaveGroup(ctx *gin.Context) {
	var req reqs.LeaveGroupReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	err := group_service.LeaveGroup(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: true,
	})
}

// @Summary 上传群成员密文
// @Description
// @Tags    群组
// @Param   json body reqs.UploadSSReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/group/upload/ss [POST]
func UploadSS(ctx *gin.Context) {
	var req reqs.UploadSSReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	err := group_service.UploadSS(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: true,
	})
}

// @Summary 查询群成员密文
// @Description
// @Tags    群组
// @Param   json body reqs.QuerySSReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/group/query/ss [POST]
func QuerySS(ctx *gin.Context) {
	var req reqs.QuerySSReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	ss, err := group_service.QuerySS(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: ss,
	})
}

// @Summary 生成群二维码
// @Description
// @Tags    群组
// @Param   json body reqs.GenerateQRCodeReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/group/genqrcode [POST]
func GenerateQRCode(ctx *gin.Context) {
	var req reqs.GenerateQRCodeReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	data, err := group_service.GenQRCode(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	// 将图片作为响应输出给客户端
	ctx.Data(http.StatusOK, "image/png", data)
}

// @Summary 解析群二维码
// @Description
// @Tags    群组
// @Accept  multipart/form-data
// @Param   file formData file true "files"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/group/scanqrcode [POST]
func ScanQRCode(ctx *gin.Context) {
	data, err := group_service.ScanQRCode(ctx)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: data,
	})
}

// @Summary 添加群组成员
// @Description
// @Tags    群组
// @Param   json body reqs.AddGroupMembersReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/group/members/add [POST]
func AddGroupMembers(ctx *gin.Context) {
	var req reqs.AddGroupMembersReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	err := group_service.AddGroupMembers(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: true,
	})
}

// @Summary 移除群组成员
// @Description
// @Tags    群组
// @Param   json body reqs.DeleteGroupMemberReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/group/members/delete [POST]
func DeleteGroupMember(ctx *gin.Context) {
	var req reqs.DeleteGroupMemberReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	err := group_service.DeleteGroupMember(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: true,
	})
}

// @Summary 查询群组成员
// @Description
// @Tags    群组
// @Param   json body reqs.QueryGroupMembersReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/group/members/query [POST]
func QueryGroupMembers(ctx *gin.Context) {
	var req reqs.QueryGroupMembersReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	data, err := group_service.QueryGroupMember(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: data,
	})
}

// @Summary 查询群组信息
// @Description
// @Tags    群组
// @Param   json body reqs.QueryGroupInfoReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/group/info/query [POST]
func QueryGroupInfo(ctx *gin.Context) {
	var req reqs.QueryGroupInfoReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	groupInfo, err := group_service.QueryGroupInfo(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: groupInfo,
	})
}

// @Summary 修改群组信息
// @Description
// @Tags    群组
// @Param   json body reqs.UpdateGroupInfoReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/group/info/update [POST]
func UpdateUserInfo(ctx *gin.Context) {
	var req reqs.UpdateGroupInfoReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	err := group_service.UpdateGroupInfo(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: true,
	})
}

// @Summary 拉取各个群的最后一条离线消息
// @Description
// @Tags    群组
// @Param   json body reqs.PullGroupsLastOfflineMsgReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/group/msg/offline/last [POST]
func PullGroupsLastOfflineMsg(ctx *gin.Context) {
	var req reqs.PullGroupsLastOfflineMsgReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	data, err := group_service.PullGroupsLastOfflineMsg(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: data,
	})
}

// @Summary 拉取单个群的所有离线消息
// @Description
// @Tags    群组
// @Param   json body reqs.PullGroupsTotalOfflineMsgReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/group/msg/offline/total [POST]
func PullGroupsTotalOfflineMsg(ctx *gin.Context) {
	var req reqs.PullGroupsTotalOfflineMsgReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	data, err := group_service.PullGroupsTotalOfflineMsg(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: data,
	})
}

// @Summary 拉取单个群的最新消息（由新到旧）
// @Description
// @Tags    群组
// @Param   json body reqs.PullGroupsPartOfflineMsgReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/group/msg/offline/part [POST]
func PullGroupsPartOfflineMsg(ctx *gin.Context) {
	var req reqs.PullGroupsPartOfflineMsgReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	data, err := group_service.PullGroupsPartOfflineMsg(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: data,
	})
}

// @Summary 群消息确认
// @Description
// @Tags    群组
// @Param   json body reqs.AckGroupMsgReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/group/msg/ack [POST]
func AckGroupMsg(ctx *gin.Context) {
	var req reqs.AckGroupMsgReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	err := gu_repo.GroupUserRepo.AckGroupMsg(req.GUuid, req.UserId, req.Seq)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: true,
	})
}

// @Summary 获取用户信息
// @Description
// @Tags    好友
// @Param   json body reqs.GetUserInfoReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/user/info/get [POST]
func GetUserInfo(ctx *gin.Context) {
	var req reqs.GetUserInfoReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	data, err := user.GetUserInfo(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: data,
	})
}

// @Summary 举报消息
// @Description
// @Tags    消息
// @Param   json body reqs.SendMessageReq true "请求体"
// @Produce json
// @Success 200 {object} reqs.GeneralRes "成功"
// @Failure 400 {string} string          "参数错误"
// @Failure 500 {string} string          "服务错误"
// @Router  /v1/chat/message/report [POST]
func ReportMessage(ctx *gin.Context) {
	var req reqs.ReportMessageReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validate.HandleValidatorError(ctx, err)
		return
	}

	err := service.ReportMessage(req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, reqs.GeneralRes{
		Code: http.StatusOK,
		Msg:  http.StatusText(http.StatusOK),
		Data: true,
	})
}
