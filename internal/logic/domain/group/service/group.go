package service

import (
	"bytes"
	"encoding/json"
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/group/entity"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/group/repo"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/message/model"
	msg_repo "gitee.com/starlink-world/astro-im/internal/logic/domain/message/repo"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/message/service"
	"gitee.com/starlink-world/astro-im/internal/logic/reqs"
	"github.com/gin-gonic/gin"
	"github.com/makiuchi-d/gozxing"
	zx_qrcode "github.com/makiuchi-d/gozxing/qrcode"
	"github.com/pkg/errors"
	"github.com/skip2/go-qrcode"
	"image"
	"image/png"
	"strings"
	"time"
)

const LimitGroupMemNum = 500

// CreateOneGroup 创建群组
func CreateOneGroup(req reqs.CreateGroupReq) (string, error) {
	if len(req.Members) < 2 {
		return "", config.ApiErrMembersNotEnough
	}

	if len(req.Members)+1 >= LimitGroupMemNum {
		return "", config.ApiErrGroupMembersNumLimited
	}

	group := entity.CreateGroup(req)

	if err := repo.GroupRepo.Save(group); err != nil {
		return "", err
	}

	config.GlobalConf.AvatarTaskChan <- group.GUuid

	msgRule := model.GroupNoticeMsgRule{
		Text:      "you invited {1} to join the group chat",
		Rule:      map[string][]string{"{1}": req.Members},
		WhiteUuid: req.OUuid,
	}

	if err := service.SendGroupNoticeMsg(group.GUuid, &msgRule); err != nil {
		return "", err
	}

	return group.GUuid, nil
}

func DisbandGroup(req reqs.DisbandGroupReq) error {
	msgRule := model.GroupNoticeMsgRule{
		Text: "{1} disbanded the group chat",
		Rule: map[string][]string{"{1}": {req.OUuid}},
	}

	// 因为执行Disband后群组和成员信息就全部真删了，所以这里要提前发送
	if err := service.SendGroupNoticeMsg(req.GUuid, &msgRule); err != nil {
		return err
	}

	return repo.GroupRepo.Disband(req)
}

func LeaveGroup(req reqs.LeaveGroupReq) error {
	/*
		群主退群，转让群主，不通知。普通成员退群，只通知给群主
	*/
	oUuid, err := repo.GroupUserRepo.GetGroupOwner(req.GUuid)
	if err != nil {
		return err
	}

	if err = repo.GroupRepo.Leave(req); err != nil {
		return err
	}

	config.GlobalConf.AvatarTaskChan <- req.GUuid

	msgRule := model.GroupNoticeMsgRule{
		Text:      "{1} leaved the group chat",
		Rule:      map[string][]string{"{1}": {req.LUuid}},
		WhiteUuid: oUuid,
	}

	return service.SendGroupNoticeMsg(req.GUuid, &msgRule)
}

func UploadSS(req reqs.UploadSSReq) error {
	return repo.GroupUserRepo.UploadSS(req)
}

func QuerySS(req reqs.QuerySSReq) (*entity.GroupUser, error) {
	return repo.GroupUserRepo.QuerySS(req)
}

// 定义一个结构体用于保存二维码生成时间和有效期
type QRCodeInfo struct {
	Guuid       string        `json:"guuid"`
	Inviter     string        `json:"inviter"`
	GeneratedAt time.Time     `json:"generated_at"` // 生成时间
	Expiration  time.Duration `json:"expiration"`   // 有效期
}

func GenQRCode(req reqs.GenerateQRCodeReq) ([]byte, error) {
	// 将size参数转换为int类型
	if req.Size == 0 {
		req.Size = 256
	}

	codeInfo := QRCodeInfo{
		Guuid:       req.GUuid,
		Inviter:     req.Inviter,
		GeneratedAt: time.Now(),
		Expiration:  time.Hour * 24 * 7, //二维码7天过期
	}
	codeInfoData, _ := json.Marshal(codeInfo)

	// 生成二维码图片
	qr, err := qrcode.New(string(codeInfoData), qrcode.Medium)
	if err != nil {
		return nil, errors.Wrap(config.ApiErrServer, err.Error())
	}
	qr.DisableBorder = true
	img := qr.Image(req.Size)

	// 将图片存储为PNG格式
	buffer := new(bytes.Buffer)
	err = png.Encode(buffer, img)
	if err != nil {
		return nil, errors.Wrap(config.ApiErrServer, err.Error())
	}

	return buffer.Bytes(), nil
}

func ScanQRCode(c *gin.Context) (*QRCodeInfo, error) {
	// 读取上传的图片文件
	file, err := c.FormFile("files")
	if err != nil {
		return nil, errors.Wrap(config.ApiErrBadRequest, err.Error())
	}

	// 打开上传的文件
	f, err := file.Open()
	if err != nil {
		return nil, errors.Wrap(config.ApiErrServer, err.Error())
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return nil, errors.Wrap(config.ApiErrServer, err.Error())
	}
	bmp, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		return nil, errors.Wrap(config.ApiErrServer, err.Error())
	}
	qrReader := zx_qrcode.NewQRCodeReader()
	result, err := qrReader.Decode(bmp, nil)
	if result == nil || err != nil {
		return nil, errors.Wrap(config.ApiErrServer, err.Error())
	}

	codeInfo := QRCodeInfo{}
	if err := json.Unmarshal([]byte(result.String()), &codeInfo); err != nil {
		return nil, errors.Wrap(config.ApiErrServer, err.Error())
	}

	if time.Since(codeInfo.GeneratedAt) > codeInfo.Expiration {
		return nil, errors.WithStack(config.ApiErrGroupQrCodeHasExpired)
	}

	return &codeInfo, nil
}

func AddGroupMembers(req reqs.AddGroupMembersReq) error {
	groupInfo, err := repo.GroupRepo.Get(req.GUuid)
	if err != nil {
		return err
	}

	if int32(len(req.Members))+groupInfo.UserNum >= LimitGroupMemNum {
		return config.ApiErrGroupMembersNumLimited
	}

	if err := repo.GroupUserRepo.AddGroupMembers(req); err != nil {
		return err
	}

	msgRule := model.GroupNoticeMsgRule{
		Text: "{1} invited {2} to join the group chat",
		Rule: map[string][]string{"{1}": {req.Inviter}, "{2}": req.Members},
	}

	return service.SendGroupNoticeMsg(req.GUuid, &msgRule)
}

func DeleteGroupMember(req reqs.DeleteGroupMemberReq) error {
	group, err := repo.GroupUserRepo.DeleteGroupMember(req)
	if err != nil {
		return err
	}

	config.GlobalConf.AvatarTaskChan <- group.GUuid

	msgRule := model.GroupNoticeMsgRule{
		Text: "{1} removed {2} from the group chat.",
		Rule: map[string][]string{"{1}": {req.Admin}, "{2}": req.Members},
	}

	return service.SendGroupNoticeMsg(group.GUuid, &msgRule)
}

// QueryGroupMember 查询群组成员
func QueryGroupMember(req reqs.QueryGroupMembersReq) ([]reqs.QueryGroupMembersRes, error) {
	return repo.GroupUserRepo.QueryMembers(req)
}

// QueryGroupInfo 查询群组信息
func QueryGroupInfo(req reqs.QueryGroupInfoReq) (*entity.GroupWithMemberType, error) {
	group, err := repo.GroupRepo.Get(req.GUuid)
	if err != nil {
		return nil, err
	}

	groupUser, err := repo.GroupUserRepo.Get(req.GUuid, req.MUuid)
	if err != nil {
		return nil, err
	}

	return &entity.GroupWithMemberType{
		Group:      *group,
		MemberType: groupUser.MemberType,
	}, nil
}

// QueryGroupMemberInfo 查询某个群成员的信息
func QueryGroupMemberInfo(req reqs.QueryGroupInfoReq) (*entity.GroupUser, error) {
	return repo.GroupUserRepo.Get(req.GUuid, req.MUuid)
}

// UpdateGroupInfo 更新群组信息
func UpdateGroupInfo(req reqs.UpdateGroupInfoReq) error {
	group, err := repo.GroupRepo.Update(req)
	if err != nil {
		return err
	}

	if strings.TrimSpace(req.GName) != "" {
		msgRule := model.GroupNoticeMsgRule{
			Text: `{1} changed the group name to ` + req.GName,
			Rule: map[string][]string{"{1}": {req.MUuid}},
		}

		if err := service.SendGroupNoticeMsg(req.GUuid, &msgRule); err != nil {
			return err
		}
	}

	if strings.TrimSpace(req.GIntroduction) != "" {
		msgRule := model.GroupNoticeMsgRule{
			Text: `{1} updated the group announcement`,
			Rule: map[string][]string{"{1}": {req.MUuid}},
		}

		if err := service.SendGroupNoticeMsg(req.GUuid, &msgRule); err != nil {
			return err
		}
	}

	if err := service.SendGroupInfoUpdatedNoticeMsg(reqs.SendMessageReq{
		FromUuid:     req.GUuid,
		ReceiverUuid: req.GUuid,
	}, *group); err != nil {
		return err
	}

	return nil
}

func PullGroupsLastOfflineMsg(req reqs.PullGroupsLastOfflineMsgReq) ([]reqs.PullGroupsLastOfflineMsgRes, error) {
	return msg_repo.MessageRepo.PullGroupsLastOfflineMsg(req)
}

func PullGroupsTotalOfflineMsg(req reqs.PullGroupsTotalOfflineMsgReq) (*reqs.PullGroupsTotalOfflineMsgRes, error) {
	return msg_repo.MessageRepo.PullGroupsTotalOfflineMsg(req)
}

func PullGroupsPartOfflineMsg(req reqs.PullGroupsPartOfflineMsgReq) (*reqs.PullGroupsPartOfflineMsgRes, error) {
	return msg_repo.MessageRepo.PullGroupsPartOfflineMsg(req)
}
