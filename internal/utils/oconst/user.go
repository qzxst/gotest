package oconst

const (
	LOGIN_VISITOR         = "visitor"
	LOGIN_VISITOR_ID      = 1
	LOGIN_FACEBOOK        = "facebook"
	LOGIN_FACEBOOK_ID     = 2
	LOGIN_PHONE           = "phone"
	LOGIN_PHONE_ID        = 3
	LOGIN_LINE            = "line"
	LOGIN_LINE_ID         = 4
	LOGIN_PHONE_CODE      = "phone_code"
	LOGIN_PHONE_CODE_ID   = 5
	LOGIN_GOOGLE_CODE     = "google_code"
	LOGIN_GOOGLE_CODE_ID  = 6
	LOGIN_ACCOUNT_CODE    = "account_code"
	LOGIN_ACCOUNT_CODE_ID = 7
)

var (
	LoginTypeMap = map[string]int{
		LOGIN_VISITOR:      LOGIN_VISITOR_ID,
		LOGIN_FACEBOOK:     LOGIN_FACEBOOK_ID,
		LOGIN_PHONE:        LOGIN_PHONE_ID,
		LOGIN_LINE:         LOGIN_LINE_ID,
		LOGIN_PHONE_CODE:   LOGIN_PHONE_CODE_ID,
		LOGIN_GOOGLE_CODE:  LOGIN_GOOGLE_CODE_ID,
		LOGIN_ACCOUNT_CODE: LOGIN_ACCOUNT_CODE_ID,
		"":                 0,
	}
)

const (
	USER_TYPE_PLAYER    = 1 //普通用户
	USER_TYPE_TEST      = 2 //测试号
	USER_TYPE_ROBOT     = 3 //机器人
	USER_TYPE_AGENT     = 4 //上分代理
	USER_TYPE_SERVICE   = 5 //客服
	USER_TYPE_CELEBRITY = 6 //网红号
	USER_TYPE_UP        = 7 //博主号
	USER_TYPE_DEMO      = 8 //演示账号
)

var UserTypeMap = map[int]string{
	USER_TYPE_PLAYER:    "普通用户",
	USER_TYPE_TEST:      "测试号",
	USER_TYPE_ROBOT:     "机器人",
	USER_TYPE_AGENT:     "上分代理",
	USER_TYPE_SERVICE:   "客服",
	USER_TYPE_CELEBRITY: "网红号",
	USER_TYPE_UP:        "博主号",
	USER_TYPE_DEMO:      "演示账号",
	0:                   "",
}
