package model

/*
推进或重置全局逻辑时钟请求参数
*/
type ClockAdvanceRequest struct {
	DeltaSec int64 `json:"deltaSec"` //快进偏移秒数
	DeltaMs  int64 `json:"deltaMs"`  //快进偏移毫秒数（优先于 deltaSec）
	Reset    bool  `json:"reset"`    //true=归零重置逻辑时钟偏移
}
