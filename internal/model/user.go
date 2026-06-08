package model

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID uint `json:"id" gorm:"primaryKey"`
	// 增加 gorm:"type:time" 显式指定，数据库层面会以标准的 YYYY-MM-DD HH:MM:SS 存储
	CreatedAt time.Time      `json:"created_at" gorm:"type:time"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"type:time"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`
	Username  string         `json:"username" gorm:"uniqueIndex;not null"`
	Email     string         `json:"email" gorm:"uniqueIndex;not null"`
	Password  string         `json:"password" gorm:"not null"`
	Nickname  string         `json:"nickname"`
	Status    int            `json:"status" gorm:"default:1"` // 1:正常, 0:禁用
}

type UserInfo struct {
	Uid             int64   `gorm:"primaryKey;column:uid;type:int(11);not null" json:"uid"`                          // 用户uid
	ChannelId       int     `gorm:"column:channelId;type:int(11);index:channelId;not null" json:"channelId"`         // 渠道id(appid)
	PlatformId      string  `gorm:"column:platformId;type:varchar(100);index:platformId;not null" json:"platformId"` // 设备id
	AdvertisingId   string  `gorm:"column:advertisingId;type:varchar(128);index:advertisingId;not null" json:"advertisingId"`
	LoginId         int16   `gorm:"column:loginId;type:smallint(6);not null" json:"loginId"`                          // 登录方式
	OsId            int16   `gorm:"column:osId;type:smallint(6);not null" json:"osId"`                                // 操作系统
	Name            string  `gorm:"column:name;type:varchar(32);not null" json:"name"`                                // 用户昵称
	Spicture        string  `gorm:"column:spicture;type:varchar(512);not null" json:"spicture"`                       // 头像url
	Gender          string  `gorm:"column:gender;type:varchar(10);not null" json:"gender"`                            // 性别
	Birthday        string  `gorm:"column:birthday;type:varchar(20);not null" json:"birthday"`                        // 生日
	LoginTime       int64   `gorm:"column:loginTime;type:int(11);index:loginTime;not null" json:"loginTime"`          // 登录时间
	RegisterTime    int64   `gorm:"column:registerTime;type:int(11);index:registerTime;not null" json:"registerTime"` // 注册时间
	UpdateTime      int64   `gorm:"column:updateTime;type:int(10);index:updateTime;not null" json:"updateTime"`       // 更新时间
	Status          int16   `gorm:"column:status;type:smallint(6);not null" json:"status"`                            // 状态
	UnlockTime      int64   `gorm:"column:unlockTime;type:int(11);not null" json:"unlockTime"`                        // 解封时间
	Version         string  `gorm:"column:version;type:varchar(32);not null" json:"version"`                          // 版本
	Profile         string  `gorm:"column:profile;type:varchar(100);not null" json:"profile"`                         // 个性签名
	TotalOfWithdraw float32 `gorm:"column:totalOfWithdraw;type:float;not null" json:"totalOfWithdraw"`                // 总提现金额(INR)
	NumOfWithdraw   int     `gorm:"column:numOfWithdraw;type:int(11);not null" json:"numOfWithdraw"`                  // 总提现次数
	TotalOfRecharge float32 `gorm:"column:totalOfRecharge;type:float;not null" json:"totalOfRecharge"`                // 总充值金额(INR)
	NumOfRecharge   int     `gorm:"column:numOfRecharge;type:int(11);not null" json:"numOfRecharge"`                  // 总充值次数
	RegisterIp      string  `gorm:"column:registerIp;type:varchar(100);index:registerIp;not null" json:"registerIp"`
	LoginIp         string  `gorm:"column:loginIp;type:varchar(100);index:loginIp;not null" json:"loginIp"`
	UserType        int     `gorm:"column:userType;type:int(11);index:userType;not null;default:1" json:"userType"`
	AreaCode        string  `gorm:"column:areaCode;type:varchar(10);not null" json:"areaCode"`
	Phone           string  `gorm:"column:phone;type:varchar(16);index:phone;not null" json:"phone"` // 手机号
	Email           string  `gorm:"column:email;type:varchar(128);not null" json:"email"`            // 邮箱
}

type UserMapTag struct {
	PlatformId string `gorm:"column:platformId;type:varchar(100);uniqueIndex:platformId_loginId_appTag;not null" json:"platformId"`
	LoginId    int16  `gorm:"column:loginId;type:smallint(6);uniqueIndex:platformId_loginId_appTag;not null" json:"loginId"`
	AppTag     string `gorm:"column:appTag;type:varchar(100);uniqueIndex:platformId_loginId_appTag;not null" json:"appTag"`
	OsId       int    `gorm:"column:osId;type:int(11);not null" json:"osId"`
	Uid        int    `gorm:"column:uid;type:int(11);index:uid;not null" json:"uid"`
}

type UserId struct {
	ID int64 `gorm:"primaryKey;column:id;type:int(11);autoIncrement;not null" json:"id"` // 用户uid
}
