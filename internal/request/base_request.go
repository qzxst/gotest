package request

type BaseRequest struct {
	Action    string `form:"action" json:"action"`
	Param     string `form:"param" json:"param"` // 注意：Form 提交时，这里先用 string 接收
	T         int64  `form:"t" json:"t"`
	AppID     int    `form:"appId" json:"appId"`
	Version   string `form:"version" json:"version"`
	Os        string `form:"os" json:"os"`
	EncrptKey string `form:"encrptKey" json:"encrptKey"`
}
