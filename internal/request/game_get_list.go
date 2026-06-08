package request

type GameListRequest struct {
	BaseRequest
	Uid string `form:"uid" json:"uid"`
	Sk  string `form:"sk" json:"sk"`
}

// 解析param 里面的json数据
type GameListParam struct {
	Uid string `form:"uid" json:"uid"`
}
