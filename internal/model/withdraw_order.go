package model

import (
	"time"
)

// WithdrawOrder 提现订单模型
type WithdrawOrder struct {
	ID              string  `json:"id" gorm:"column:id;type:varchar(128);primaryKey"`
	ProviderOrderID string  `json:"provider_order_id" gorm:"column:providerOrderId;type:varchar(64);not null"`
	UID             int     `json:"uid" gorm:"column:uid;not null"`
	AppID           int     `json:"app_id" gorm:"column:appId;not null"`
	ChannelID       int     `json:"channel_id" gorm:"column:channelId;not null"`
	FundType        string  `json:"fund_type" gorm:"column:fundType;type:varchar(128);not null"`
	PhoneNo         string  `json:"phone_no" gorm:"column:phoneNo;type:varchar(16);not null"`
	Amount          float64 `json:"amount" gorm:"column:amount;default:0"`
	TaxFee          float64 `json:"tax_fee" gorm:"column:taxFee;default:0"`
	IsSendOk        int     `json:"is_send_ok" gorm:"column:isSendOk;not null;default:1"` // 1:未发放 2:正在发放 3：发放成功 4：发放失败 5：退款
	IsAgent         int8    `json:"is_agent" gorm:"column:is_agent;not null;default:0"`   // 是否代理奖励提现:0=否,1=是
	CreateTime      int64   `json:"create_time" gorm:"column:createTime;not null"`
	SendTime        int64   `json:"send_time" gorm:"column:sendTime;not null"`
	UpdateTime      int64   `json:"update_time" gorm:"column:updateTime;not null"` // 操作时间
	ReviewTime      int64   `json:"review_time" gorm:"column:reviewTime;not null"` // 审核时间
	Extinfo         string  `json:"extinfo" gorm:"column:extinfo;type:text;not null"`
	CurrCnt         int     `json:"curr_cnt" gorm:"column:currCnt;not null"` // 当前提现次数
	RemarkText      string  `json:"remark_text" gorm:"column:remarkText;type:varchar(256);not null"`
	APIMessage      string  `json:"api_message" gorm:"column:apiMessage;type:varchar(256);not null"` // 请求返回信息
	MgrID           int     `json:"mgr_id" gorm:"column:mgrId;not null"`                             // 运营人员ID
	IsAutoSend      int     `json:"is_auto_send" gorm:"column:isAutoSend;not null;default:0"`        // 是否是自动发放订单  0 否  1是
	RegisterTime    int64   `json:"register_time" gorm:"column:registerTime;not null"`
	PromoterID      int     `json:"promoter_id" gorm:"column:promoterId;not null"`
	ChannelFee      float64 `json:"channel_fee" gorm:"column:channelFee;default:0"`
}

// TableName 指定表名
func (WithdrawOrder) TableName() string {
	return "withdraworder"
}

// SendStatus 发放状态常量
const (
	SendStatusPending   = 1 // 等待发放
	SendStatusSending   = 2 // 正在发放
	SendStatusSuccess   = 3 // 发放成功
	SendStatusFailed    = 4 // 发放失败
	SendStatusRefund    = 5 // 取消提现
	SendStatusIgnored   = 6 // 已忽略
	SendStatusUnignored = 7 // 解除忽略
	SendStatusVirtual   = 8 // 虚拟发放
)

// IsSendOkText 发放状态文本
func (w *WithdrawOrder) IsSendOkText() string {
	switch w.IsSendOk {
	case SendStatusPending:
		return "等待发放"
	case SendStatusSending:
		return "正在发放"
	case SendStatusSuccess:
		return "发放成功"
	case SendStatusFailed:
		return "发放失败"
	case SendStatusRefund:
		return "取消提现"
	case SendStatusIgnored:
		return "已忽略"
	case SendStatusUnignored:
		return "解除忽略"
	case SendStatusVirtual:
		return "虚拟发放"
	default:
		return "未知状态"
	}
}

// 时间转换辅助方法

// GetCreateTime 获取创建时间
func (w *WithdrawOrder) GetCreateTime() time.Time {
	return time.Unix(w.CreateTime, 0)
}

// GetSendTime 获取发放时间
func (w *WithdrawOrder) GetSendTime() time.Time {
	return time.Unix(w.SendTime, 0)
}

// GetUpdateTime 获取更新时间
func (w *WithdrawOrder) GetUpdateTime() time.Time {
	return time.Unix(w.UpdateTime, 0)
}

// GetReviewTime 获取审核时间
func (w *WithdrawOrder) GetReviewTime() time.Time {
	return time.Unix(w.ReviewTime, 0)
}

// GetRegisterTime 获取注册时间
func (w *WithdrawOrder) GetRegisterTime() time.Time {
	return time.Unix(w.RegisterTime, 0)
}
