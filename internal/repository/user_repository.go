package repository

import (
	"context"
	"errors"
	"gotest/internal/db"
	"gotest/internal/model"
	"gotest/internal/utils/oconst"
	"gotest/internal/utils/otable"
	"time"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository() *UserRepository {
	return &UserRepository{
		db: db.GetDB(),
	}
}

func (r *UserRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}

func (r *UserRepository) GetByID(user *model.User, id uint) error {
	return r.db.First(user, id).Error
}

func (r *UserRepository) Update(user *model.User) error {
	return r.db.Save(user).Error
}

func (r *UserRepository) Delete(id uint) error {
	return r.db.Delete(&model.User{}, id).Error
}

func (r *UserRepository) List(users *[]model.User, page, pageSize int, where interface{}, args ...interface{}) (int64, error) {
	var total int64
	offset := (page - 1) * pageSize

	query := r.db.Model(&model.User{})
	if where != nil {
		query = query.Where(where, args...)
	}

	query = query.Order("id desc")
	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return 0, err
	}

	// 分页查询
	if err := query.Offset(offset).Limit(pageSize).Find(users).Error; err != nil {
		return 0, err
	}

	return total, nil
}

func (r *UserRepository) FindByEmail(user *model.User, email string) error {
	return r.db.Where("email = ?", email).First(user).Error
}

func (r *UserRepository) FindByUsername(user *model.User, username string) error {
	return r.db.Where("username = ?", username).First(user).Error
}

// FindByPlatformID 返回 userMapTag + 是否为新用户
func (r *UserRepository) FindByPlatformID(ctx context.Context, platformID string) (*model.UserMapTag, bool, error) {
	var userMapTag model.UserMapTag

	err := r.db.WithContext(ctx).Table(otable.UserMapTag()).
		Where("platformId = ?", platformID).
		First(&userMapTag).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 创建新用户映射
			var userId model.UserId
			if err := r.db.WithContext(ctx).Table(otable.UserId()).Create(&userId).Error; err != nil {
				return nil, false, err
			}

			userMapTag = model.UserMapTag{
				PlatformId: platformID,
				LoginId:    1,
				AppTag:     "i77club13001",
				OsId:       1,
				Uid:        int(userId.ID),
			}

			if err := r.db.WithContext(ctx).Table(otable.UserMapTag()).Create(&userMapTag).Error; err != nil {
				return nil, false, err
			}

			return &userMapTag, true, nil // 是新用户
		}
		return nil, false, err
	}

	return &userMapTag, false, nil // 老用户
}

// CreateUserInfo 创建用户基础信息
func (r *UserRepository) CreateUserInfo(ctx context.Context, userInfo *model.UserInfo) error {
	return r.db.WithContext(ctx).Table(otable.UserInfo()).Create(userInfo).Error
}

// UpdateLoginInfo 更新用户登录信息（老用户登录时使用）
func (r *UserRepository) UpdateUserLoginInfo(ctx context.Context, uid int64, version string, loginIP string) error {
	return r.db.WithContext(ctx).Table(otable.UserInfo()).
		Where("uid = ?", uid).
		Updates(map[string]interface{}{
			"loginTime":  time.Now().Unix(),
			"loginIp":    loginIP,
			"updateTime": time.Now().Unix(),
		}).Error
	//
}

func (r *UserRepository) GetVisitorInfo(ctx context.Context, loginType string, ids []string) (interface{}, error) {
	loginId := oconst.LoginTypeMap[loginType]
	var userMapTag model.UserMapTag
	err := r.db.WithContext(ctx).Table(otable.UserMapTag()).Where("platformId IN ? AND loginId = ?", ids, loginId).First(&userMapTag).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return true, nil
		}
		return false, err
	}
	if userMapTag.Uid > 0 {
		return userMapTag, nil
	}
	return true, nil
}
func (r *UserRepository) GetNewUid(ctx context.Context, userId *model.UserId) error {
	return r.db.WithContext(ctx).Table(otable.UserId()).Create(userId).Error
}

func (r *UserRepository) CreateUserMapTag(ctx context.Context, userMapTag *model.UserMapTag) error {
	return r.db.WithContext(ctx).Table(otable.UserMapTag()).Create(userMapTag).Error
}

func (r *UserRepository) GetByFields(ctx context.Context, userInfo *model.UserInfo, fields []string, where string, args ...interface{}) error {
	return r.db.WithContext(ctx).Table(otable.UserInfo()).Select(fields).Where(where, args...).First(userInfo).Error
}

func (r *UserRepository) UpdateUserInfo(ctx context.Context, userInfo *model.UserInfo) error {
	return r.db.WithContext(ctx).Table(otable.UserInfo()).Where("uid = ?", userInfo.Uid).Updates(userInfo).Error
}

func (r *UserRepository) GetUserInfoByUID(ctx context.Context, userInfo *model.UserInfo, uid int) error {
	return r.db.WithContext(ctx).Table(otable.UserInfo()).Where("uid = ?", uid).First(userInfo).Error
}

func (r *UserRepository) GetUserInfoByPlatformID(ctx context.Context, userInfo *model.UserInfo, platformId string) error {
	return r.db.WithContext(ctx).Table(otable.UserInfo()).Where("platformId = ?", platformId).First(userInfo).Error
}
