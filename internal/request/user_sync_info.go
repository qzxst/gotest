package request

type SyncInfoRequest struct {
	BaseRequest
	UID int    `form:"uid" json:"uid"`
	SK  string `form:"sk" json:"sk"`
}

type SyncInfoParam struct {
	DeviceInfo DeviceInfo `json:"deviceInfo" form:"deviceInfo"`
}

type DeviceInfo struct {
	DeviceID     string `json:"deviceId" form:"deviceId"`
	PlatformID   string `json:"platformId" form:"platformId"`
	DeviceModel  string `json:"deviceModel" form:"deviceModel"`
	AdID         string `json:"adId" form:"adId"`
	AndroidID    string `json:"androidId" form:"androidId"`
	Finger       string `json:"finger" form:"finger"`
	UserAgent    string `json:"userAgent" form:"userAgent"`
	BrowserType  string `json:"browserType" form:"browserType"`
	PackageName  string `json:"packageName" form:"packageName"`
	LanguageCode string `json:"languageCode" form:"languageCode"`
	IsNative     int    `json:"isNative" form:"isNative"`
}
