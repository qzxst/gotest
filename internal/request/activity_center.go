package request

type ActivityCenterRequest struct {
	BaseRequest
	Uid string `form:"uid" json:"uid"`
	Sk  string `form:"sk" json:"sk"`
}

type ActivityCenterParam struct {
}
