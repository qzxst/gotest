package model

import (
	"time"
)

// Order 订单模型
type Order struct {
	ID              string  `json:"id" gorm:"column:id;type:varchar(128);primaryKey"`
	ProviderOrderID string  `json:"provider_order_id" gorm:"column:providerOrderId;type:varchar(64);not null"` // 第三方订单id
	AppID           int     `json:"app_id" gorm:"column:appId;not null"`
	UID             int     `json:"uid" gorm:"column:uid;not null"`              // 用户uid
	ChannelID       int     `json:"channel_id" gorm:"column:channelId;not null"` // 渠道id
	GID             int     `json:"gid" gorm:"column:gid;not null"`              // 商品id
	Price           int     `json:"price" gorm:"column:price;not null"`          // 价格
	ChannelFee      float64 `json:"channel_fee" gorm:"column:channelFee;not null"`
	Discount        int     `json:"discount" gorm:"column:discount;not null"`          // 打折
	Unit            string  `json:"unit" gorm:"column:unit;type:varchar(10);not null"` // 币种
	Type            int     `json:"type" gorm:"column:type;not null"`                  // 购买道具类型
	Num             int64   `json:"num" gorm:"column:num;not null"`                    // 购买数量
	CreateTime      int64   `json:"create_time" gorm:"column:createTime;not null"`
	SendTime        int64   `json:"send_time" gorm:"column:sendTime;not null"`
	RefundTime      int64   `json:"refund_time" gorm:"column:refundTime;not null"`
	Status          int16   `json:"status" gorm:"column:status;not null"`
	Try             int     `json:"try" gorm:"column:try;not null"`
	Remark          int     `json:"remark" gorm:"column:remark;not null"`
	UpdateTime      int64   `json:"update_time" gorm:"column:updateTime;default:0"`
	ExtInfo         string  `json:"ext_info" gorm:"column:extInfo;type:text;not null"`           // 订单额外信息
	BankCard        string  `json:"bank_card" gorm:"column:bankCard;type:varchar(150);not null"` // usdt支付用户支付账户
	RegisterTime    int64   `json:"register_time" gorm:"column:registerTime;not null"`
	CurrCnt         int     `json:"curr_cnt" gorm:"column:currCnt;not null"`
	PromoterID      int     `json:"promoter_id" gorm:"column:promoterId;not null"`
}

// TableName 指定表名
func (Order) TableName() string {
	return "order"
}

// 订单状态常量
const (
	OrderStatusWaiting   int16 = 1 // 等待付款
	OrderStatusSuccess   int16 = 2 // 发货成功
	OrderStatusWaitCheck int16 = 3 // 延迟发货
	OrderStatusFailed    int16 = 4 // 发货失败
	OrderStatusRefunded  int16 = 5 // 玩家退单
)

// StatusText 获取订单状态文本
func (o *Order) StatusText() string {
	switch o.Status {
	case OrderStatusWaiting:
		return "等待付款"
	case OrderStatusSuccess:
		return "发货成功"
	case OrderStatusWaitCheck:
		return "延迟发货"
	case OrderStatusFailed:
		return "发货失败"
	case OrderStatusRefunded:
		return "玩家退单"
	default:
		return "未知状态"
	}
}

// 时间转换辅助方法

// GetCreateTime 获取创建时间
func (o *Order) GetCreateTime() time.Time {
	return time.Unix(o.CreateTime, 0)
}

// GetSendTime 获取发送时间
func (o *Order) GetSendTime() time.Time {
	return time.Unix(o.SendTime, 0)
}

// GetRefundTime 获取退款时间
func (o *Order) GetRefundTime() time.Time {
	return time.Unix(o.RefundTime, 0)
}

// GetUpdateTime 获取更新时间
func (o *Order) GetUpdateTime() time.Time {
	return time.Unix(o.UpdateTime, 0)
}

// GetRegisterTime 获取注册时间
func (o *Order) GetRegisterTime() time.Time {
	return time.Unix(o.RegisterTime, 0)
}
