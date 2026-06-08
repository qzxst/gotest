package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	"gotest/internal/cache"
	"gotest/internal/helpers"
	"gotest/internal/model"
	"gotest/internal/repository"
	"gotest/internal/request"
	"gotest/internal/response"
	"gotest/internal/utils/oconst"
)

type UserService struct {
	repo   *repository.UserRepository
	online *OnlineService
}

func NewUserService(online *OnlineService) *UserService {
	return &UserService{
		repo:   repository.NewUserRepository(),
		online: online,
	}
}

func (s *UserService) CreateUser(user *model.User) error {
	// 检查用户是否已存在
	existingUser := &model.User{}
	if err := s.repo.FindByEmail(existingUser, user.Email); err == nil && existingUser.ID != 0 {
		return errors.New("用户邮箱已存在")
	}

	return s.repo.Create(user)
}

func (s *UserService) GetUserByID(id uint) (*model.User, error) {
	user := &model.User{}

	// 尝试从缓存获取
	cacheKey := "user:" + string(rune(id))
	cachedUser, err := cache.Get(cacheKey)
	if err == nil {
		// 如果缓存命中，返回缓存数据（这里需要反序列化）
		// 为简化示例，直接从数据库获取并更新缓存
		fmt.Printf("缓存命中，返回缓存数据%v", cachedUser)
		return user, nil
	}

	// 从数据库获取
	if err := s.repo.GetByID(user, id); err != nil {
		return nil, err
	}

	// 存入缓存，设置过期时间
	cache.Set(cacheKey, user.Email, 10*time.Minute)

	return user, nil
}

func (s *UserService) UpdateUser(id uint, user *model.User) (*model.User, error) {
	user.ID = id
	err := s.repo.Update(user)
	if err != nil {
		return nil, err
	}

	// 删除相关缓存
	cacheKey := "user:" + string(rune(user.ID))
	cache.Del(cacheKey)

	return user, nil
}

func (s *UserService) DeleteUser(id uint) error {
	err := s.repo.Delete(id)
	if err != nil {
		return err
	}

	// 删除相关缓存
	cacheKey := "user:" + string(rune(id))
	cache.Del(cacheKey)

	return nil
}

func (s *UserService) ListUsers(page, pageSize int) ([]model.User, int64, error) {
	var users []model.User
	total, err := s.repo.List(&users, page, pageSize, nil)
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func (s *UserService) GetUserByEmail(email string) (*model.User, error) {
	user := &model.User{}
	err := s.repo.FindByEmail(user, email)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) Login(ctx context.Context, req request.LoginRequest, form request.LoginParam, device request.DeviceInfoDetail) (*response.LoginResponse, error) {
	if !s.isGameOpen() {
		return nil, errors.New("Dear players, In order to better optimize the experience, we will for Shutdown maintenance at 20:30...")
	}

	loginType := form.LoginType
	switch loginType {
	case "visitor":
		return s.handleVisitorLogin(ctx, req, form, device)
	default:
		return nil, errors.New("unsupported login type")
	}

}

func (s *UserService) isGameOpen() bool {
	return true
}

func (s *UserService) handleVisitorLogin(ctx context.Context, req request.LoginRequest, form request.LoginParam, device request.DeviceInfoDetail) (*response.LoginResponse, error) {
	defer func() {
		if err := recover(); err != nil {
			log.Println("handleVisitorLogin recovered:", err)
		}
	}()
	var resp response.LoginResponse
	var clientIp = ctx.Value("clientIp").(string)
	var longIp = strconv.Itoa(int(helpers.IPToLong(clientIp)))
	var userInfo model.UserInfo
	var deviceInfo = form.DeviceInfo
	var deviceInfoModel request.DeviceInfoDetail
	if deviceInfo != "" {
		json.Unmarshal([]byte(deviceInfo), &deviceInfoModel)
	}


	// 根据
	platformID := func() string {
		if form.AdvertisingID != "" {
			return form.AdvertisingID
		}
		if form.PlatformID != "" {
			return form.PlatformID
		}
		return device.Finger
	}()
	// 获取user_map_new 是否有这个id
	userMapTag, isNewUser, err := s.repo.FindByPlatformID(ctx, platformID)
	if err != nil {
		return nil, err
	}
	if isNewUser {
		// 创建用户基础数据
		userInfo := &model.UserInfo{
			Uid:             int64(userMapTag.Uid),                        // 用户uid
			ChannelId:       13001,                                        // 渠道id(appid)
			PlatformId:      form.PlatformID,                              // 设备id
			AdvertisingId:   form.AdvertisingID,                           // 广告id
			LoginId:         int16(oconst.LoginTypeMap[form.LoginType]),   // 登录方式
			OsId:            int16(oconst.LoginTypeMap[req.Os]),           // 操作系统
			Name:            "Player" + strconv.Itoa(int(userMapTag.Uid)), // 用户昵称
			Spicture:        "",                                           // 头像url
			Gender:          "m",                                          // 性别
			Birthday:        "",                                           // 生日
			LoginTime:       time.Now().Unix(),                            // 登录时间
			RegisterTime:    time.Now().Unix(),                            // 注册时间
			UpdateTime:      time.Now().Unix(),                            // 更新时间
			Status:          0,                                            // 状态
			UnlockTime:      0,                                            // 解封时间
			Version:         req.Version,                                  // 版本
			Profile:         "",                                           // 个性签名
			TotalOfWithdraw: 0,                                            // 总提现金额
			NumOfWithdraw:   0,                                            // 提现次数
			TotalOfRecharge: 0,                                            // 总充值金额
			NumOfRecharge:   0,                                            // 充值次数
			RegisterIp:      longIp,                                       // 注册ip
			LoginIp:         longIp,                                       // 登录ip
			UserType:        2,                                            // 用户类型
			AreaCode:        "9",                                          // 区号
			Phone:           "",                                           // 手机号
			Email:           "",                                           // 邮箱
		}
		if err = s.repo.CreateUserInfo(ctx, userInfo); err != nil {
			return nil, err
		}
	} else {
		err = s.repo.UpdateUserLoginInfo(ctx, int64(userMapTag.Uid), req.Version, longIp)
		if err != nil {
			return nil, err
		}
		// 获取userInfo
		err := s.repo.GetUserInfoByUID(ctx, &userInfo, userMapTag.Uid)
		if err != nil {
			return nil, err
		}
		sk, err := s.online.Update(ctx, int64(userMapTag.Uid))
		if err != nil {
			return nil, err
		}

		resp.Sk = sk
		resp.IsNewer = isNewUser
		resp.UID = int64(userMapTag.Uid)
		resp.ChannelID = strconv.Itoa(userInfo.ChannelId)
		resp.PlatformID = userInfo.PlatformId
		resp.Name = userInfo.Name
		resp.AdvertisingID = userInfo.AdvertisingId
		resp.LoginID = int(userInfo.LoginId)
		resp.OsID = int(userInfo.OsId)
		resp.LoginTime = userInfo.LoginTime
		resp.RegisterTime = userInfo.RegisterTime
		resp.UpdateTime = userInfo.UpdateTime
		resp.Status = int(userInfo.Status)
		resp.UnlockTime = userInfo.UnlockTime
		resp.Version = userInfo.Version
		resp.Profile = userInfo.Profile
		resp.TotalOfWithdraw = float64(userInfo.TotalOfWithdraw)
		resp.NumOfWithdraw = int(userInfo.NumOfWithdraw)
		resp.TotalOfRecharge = float64(userInfo.TotalOfRecharge)
		resp.NumOfRecharge = int(userInfo.NumOfRecharge)
		resp.UserType = strconv.Itoa(userInfo.UserType)
		resp.AreaCode = userInfo.AreaCode
		resp.Phone = userInfo.Phone
		resp.Email = userInfo.Email
	}
	return &resp, nil
}
