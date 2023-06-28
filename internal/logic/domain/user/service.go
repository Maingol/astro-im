package user

import (
	"gitee.com/starlink-world/astro-im/internal/logic/reqs"
)

type service struct{}

var Service = new(service)

// SearchFriendByEmail 通过邮箱搜索好友
func SearchFriendByEmail(req reqs.SearchFriendReq) (*reqs.SearchFriendRes, error) {
	user, err := Repo.Search(req.Email)
	if err != nil {
		return nil, err
	}

	name := user.Name
	if user.Name == "" {
		name = user.Email
	}

	res := &reqs.SearchFriendRes{
		Uuid:     user.UUID,
		Email:    user.Email,
		Name:     name,
		Portrait: user.Image,
		UpdateDt: user.Updated,
	}

	return res, nil
}

// GetFriendsInfo 获取好友列表
func GetFriendsInfo(req reqs.GetFriendListReq) ([]*MoreInfoUser, error) {
	return Repo.GetFriends(req.UUID)
}
