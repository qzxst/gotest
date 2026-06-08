package request

type LoginRequest struct {
	BaseRequest
}

type LoginParam struct {
	LoginType     string `json:"loginType" form:"loginType"`           // visitor
	PlatformID    string `json:"platformId" form:"platformId"`         // device_1762742023009_1762742023353
	AdvertisingID string `json:"advertising_id" form:"advertising_id"` // adId_1762742023354
	DeviceID      string `json:"deviceId" form:"deviceId"`             // device_1762742023009
	AndroidID     string `json:"androidId" form:"androidId"`           // platformId
	DeviceModel   string `json:"deviceModel" form:"deviceModel"`       // deviceModel
	DeviceInfo    string `json:"deviceInfo" form:"deviceInfo"`
}

type DeviceInfoDetail struct {
	DeviceID     string `json:"deviceId" form:"deviceId"`         // device_1762742023009
	PlatformID   string `json:"platformId" form:"platformId"`     // device_1762742023009_1762742023353
	DeviceModel  string `json:"deviceModel" form:"deviceModel"`   // deviceModel
	AdID         string `json:"adId" form:"adId"`                 // adId_1762742023354
	AndroidID    string `json:"androidId" form:"androidId"`       // androidId
	Finger       string `json:"finger" form:"finger"`             // 091f8708cf90f8c2460b62b70459f58e
	UserAgent    string `json:"userAgent" form:"userAgent"`       // Mozilla/5.0...
	BrowserType  string `json:"browserType" form:"browserType"`   // chrome
	PackageName  string `json:"packageName" form:"packageName"`   // ""
	LanguageCode string `json:"languageCode" form:"languageCode"` // zh-cn
	IsNative     int    `json:"isNative" form:"isNative"`         // 0
}
