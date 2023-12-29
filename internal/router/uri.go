package router

import (
	"fmt"
	"gitee.com/starlink-world/astro-im/config"
	_ "gitee.com/starlink-world/astro-im/docs" // 这里需要引入本地已生成文档
	"gitee.com/starlink-world/astro-im/internal/logic/api"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func InitRouter(r *gin.Engine) {
	r.GET("/ping", func(c *gin.Context) {
		c.String(200, "pong")
	})

	url := ginSwagger.URL(fmt.Sprintf("%v/swagger/doc.json", config.GlobalConf.ConfToml.Domain.HttpAddr))
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, url))

	//v1 := r.Group("/v1", middleware.CheckLogin())
	v1 := r.Group("/v1")
	{
		// 发送消息
		v1.POST("/chat/send/one", api.SendMessageToFriend)
		// 获取消息列表（支持漫游、暂时弃用）
		//v1.POST("/chat/msg/list", api.GetMsgList)
		// 获取离线消息（不支持漫游）
		v1.POST("/chat/msg/offline", api.GetOfflineMsgList)
		// 搜索用户（前端添加好友前执行）
		v1.POST("/friend/search", api.SearchFriend)
		// 添加好友
		v1.POST("/friend/add", api.AddFriend)
		// 删除好友
		v1.POST("/friend/delete", api.DeleteFriend)
		// 拉黑好友
		v1.POST("/friend/block", api.BlockFriend)
		// 用户查询黑名单列表
		v1.POST("/friend/blacklist", api.GetBlackList)
		// 移出黑名单
		v1.POST("/friend/blacklist/remove", api.BlackListRemove)
		// 同意好友申请
		v1.POST("/friend/accept", api.AcceptFriendApply)
		// 获取好友列表
		v1.POST("/friend/list", api.GetFriendList)
		// 获取好友申请列表
		v1.POST("/friend/apply/list", api.GetFriendApplyList)
		// 创建群组
		v1.POST("/group/create", api.CreateGroup)
		// 解散群组
		v1.POST("/group/disband", api.DisbandGroup)
		// 获取群组成员
		v1.POST("/group/members/query", api.QueryGroupMembers)
		// 获取群组信息
		v1.POST("/group/info/query", api.QueryGroupInfo)
		// 群消息确认
		v1.POST("/group/msg/ack", api.AckGroupMsg)
		// 拉取各个群的最后一条离线消息
		v1.POST("/group/msg/offline/last", api.PullGroupsLastOfflineMsg)
		// 拉取单个群的所有离线消息
		v1.POST("/group/msg/offline/total", api.PullGroupsTotalOfflineMsg)
		// 拉取单个群的最新消息（由新到旧）
		v1.POST("/group/msg/offline/part", api.PullGroupsPartOfflineMsg)
		// 生成群二维码
		v1.POST("/group/genqrcode", api.GenerateQRCode)
		// 扫描群二维码
		v1.POST("/group/scanqrcode", api.ScanQRCode)
		// 添加群组成员
		v1.POST("/group/members/add", api.AddGroupMembers)
		// 删除群成员
		v1.POST("/group/members/delete", api.DeleteGroupMember)
		// 获取用户详情
		v1.POST("/user/info/get", api.GetUserInfo)
		// 修改群组信息
		v1.POST("/group/info/update", api.UpdateUserInfo)
		// 退出群组
		v1.POST("/group/user/leave", api.LeaveGroup)
		// 上传密文
		v1.POST("/group/upload/ss", api.UploadSS)
		// 查询密文
		v1.POST("/group/query/ss", api.QuerySS)
		// 举报消息
		v1.POST("/chat/message/report", api.ReportMessage)
	}
}
