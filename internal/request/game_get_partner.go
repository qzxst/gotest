package request

type GamePartnerRequest struct {
	BaseRequest
	Uid string `form:"uid" json:"uid"`
	Sk  string `form:"sk" json:"sk"`
}

type GamePartnerParam struct {
	Uid string `form:"uid" json:"uid"`
}
