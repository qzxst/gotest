package oconst

const (
	OS_ANDRIOD    = "android"
	OS_IOS        = "ios"
	OS_WEB        = "web"
	OS_ANDRIOD_ID = 1
	OS_IOS_ID     = 2
	OS_WEB_ID     = 3
)

var (
	OsMap = map[string]int{
		OS_ANDRIOD: OS_ANDRIOD_ID,
		OS_IOS:     OS_IOS_ID,
		OS_WEB:     OS_WEB_ID,
	}
)
