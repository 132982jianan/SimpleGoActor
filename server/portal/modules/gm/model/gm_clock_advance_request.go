package model

/*
Portal GM 逻辑时钟推进接口请求载荷
*/
type GmClockAdvanceRequest struct {
	DeltaSec int64 `json:"deltaSec"` //快进秒数（当 DeltaMs 为 0 时生效）
	DeltaMs  int64 `json:"deltaMs"`  //快进毫秒数
	Reset    bool  `json:"reset"`    //是否将逻辑时钟偏移量归零重置
}
