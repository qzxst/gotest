package response

// LoginResponse 统一的完整返回数据大结构体
type LoginResponse struct {
	Sk                 string      `json:"sk"`
	IsNewer            bool        `json:"isNewer"`
	UID                int64       `json:"uid"`
	ChannelID          string      `json:"channelId"`
	PlatformID         string      `json:"platformId"`
	AdvertisingID      string      `json:"advertisingId"`
	LoginID            int         `json:"loginId"`
	OsID               int         `json:"osId"`
	Name               string      `json:"name"`
	Spicture           string      `json:"spicture"`
	Gender             string      `json:"gender"`
	Birthday           string      `json:"birthday"`
	LoginTime          int64       `json:"loginTime"`    // Unix 时间戳
	RegisterTime       int64       `json:"registerTime"` // Unix 时间戳
	UpdateTime         int64       `json:"updateTime"`   // Unix 时间戳
	Status             int         `json:"status"`
	UnlockTime         int64       `json:"unlockTime"`
	Version            string      `json:"version"`
	Profile            string      `json:"profile"`
	TotalOfWithdraw    float64     `json:"totalOfWithdraw"`
	NumOfWithdraw      int         `json:"numOfWithdraw"`
	TotalOfRecharge    float64     `json:"totalOfRecharge"`
	NumOfRecharge      int         `json:"numOfRecharge"`
	RegisterIP         string      `json:"registerIp"`
	LoginIP            string      `json:"loginIp"`
	UserType           string      `json:"userType"`
	AreaCode           string      `json:"areaCode"`
	Phone              string      `json:"phone"`
	Email              string      `json:"email"`
	LastTime           int64       `json:"lastTime"`
	Money              float64     `json:"money"`
	Buyin              float64     `json:"buyin"`
	Withdraw           float64     `json:"withdraw"`
	WinCount           int         `json:"winCount"`
	LoseCount          int         `json:"loseCount"`
	MaxWithdraw        string      `json:"maxWithdraw"`
	AppID              string      `json:"appId"`
	TaskOpen           int         `json:"taskOpen"`
	IsDailyFirst       int         `json:"isDailyFirst"`
	AppReviewState     int         `json:"appReviewState"`
	TelegramURL        string      `json:"telegramUrl"`
	PayCount           int         `json:"payCount"`
	ConnectorList      []Connector `json:"connectorList"`
	VipOpen            int         `json:"vipOpen"`
	BetCoefficientList string      `json:"betCoefficientList"` // 原始数据为空字符串 ""
	Bonuspaystore      int         `json:"bonuspaystore"`

	EmptyKeyObj ExtraState `json:"-"` // 下文有提供手动解析或兜底策略

	Paynextdayrakeback      int              `json:"paynextdayrakeback"`
	Prizewheel              int              `json:"prizewheel"`
	InterestOpen            int              `json:"interestOpen"`
	AlreadyClaimInterest    int              `json:"alreadyClaimInterest"`
	Signin                  int              `json:"signin"`
	Vipmessage              int              `json:"vipmessage"`
	Cdkcode                 int              `json:"cdkcode"`
	Serviceinfo             int              `json:"serviceinfo"`
	Orderpriceinconsistency int              `json:"orderpriceinconsistency"`
	Overtimecompensation    int              `json:"overtimecompensation"`
	Share                   int              `json:"share"`
	WebActivity             []interface{}    `json:"webActivity"`
	ActCenter               []interface{}    `json:"actCenter"`
	WebURL                  string           `json:"webUrl"`
	FeedbackURL             string           `json:"feedbackUrl"`
	ApiURL                  string           `json:"apiUrl"`
	UploadURL               string           `json:"uploadUrl"`
	AgentURL                string           `json:"agentUrl"`
	DownloadURL             string           `json:"downloadUrl"`
	DownloadIosUrl          string           `json:"downloadIosUrl"`
	ChipsMultiple           int              `json:"chipsMultiple"`
	ScreenShotOpen          int              `json:"screenShotOpen"`
	PayWithWebView          int              `json:"payWithWebView"`
	ShowBindingBeforePay    int              `json:"showBindingBeforePay"`
	GameURL                 string           `json:"gameUrl"`
	ReportInterval          int              `json:"reportInterval"`
	SystemHead              []SystemHeadItem `json:"systemHead"`
	PathJSON                string           `json:"pathJson"`
	WithdrawAction          string           `json:"withdrawAction"`
	Vip                     int              `json:"vip"`
	PayNextDayRakeBackAct   int              `json:"payNextDayRakeBackAct"`
	Language                string           `json:"language"`
	Frozen                  int              `json:"frozen"`
	BloggerTaskInfo         bool             `json:"bloggerTaskInfo"`
	Medias                  MediaLinks       `json:"medias"`
	VipVersion              int              `json:"vipVersion"`
	BetRanking              int              `json:"betRanking"`
	PwdSetting              int              `json:"pwdSetting"`
	NoRechargeAlertOpen     int              `json:"noRechargeAlertOpen"`
	MyInvitationCode        string           `json:"myInvitationCode"`
	BindInvitationCode      string           `json:"bindInvitationCode"`
	PrizeWheelPop           int              `json:"prizeWheelPop"`
	PrizeWheelOpen          int              `json:"prizeWheelOpen"`
	IsAlreadyBindPop        int              `json:"isAlreadyBindPop"`
}

// Connector 长连接 WebSocket 配置
type Connector struct {
	IP   string `json:"ip"`
	Port int    `json:"port"`
}

// ExtraState 对应额外开关状态
type ExtraState struct {
	IsOpen int `json:"isOpen"`
}

// SystemHeadItem 系统预设头像
type SystemHeadItem struct {
	Type    string `json:"type"`
	Picture string `json:"picture"`
}

// MediaLinks 官方客服及社交媒体链接
type MediaLinks struct {
	WhatsApp string `json:"whatsApp"`
	Facebook string `json:"facebook"`
	Telegram string `json:"telegram"`
}
// 后面需要处理
// func BuildResponse(userInfo *UserInfo) *UserResponse {

// }
