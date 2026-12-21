package mongo

/*
WriteBehindOp 异步写回缓冲区合并后的持久化操作类型（参考 LF_20250513 OperateTypeEum）
*/
type WriteBehindOp uint8

const (
	WriteBehindOpInsert WriteBehindOp = 1 //本周期新建文档（若同周期被删除可直接零 IO 抵消）
	WriteBehindOpUpdate WriteBehindOp = 2 //已落库文档更新覆盖（落盘时执行 Replace Upsert）
	WriteBehindOpDelete WriteBehindOp = 3 //已落库文档删除操作（落盘时执行 DeleteOne）
)

/*
异步写回缓冲区中单个主键对应的最新合并变更记录
*/
type WriteBehindEntry[ID comparable, Data any] struct {
	ID             ID            //实体文档主键 _id
	Op             WriteBehindOp //经过状态机坍缩后的最新操作类型
	CreatedInCycle bool          //是否在本周期首次创建（尚未写入 DB，用于 I+D 零写库抵消）
	Data           *Data         //不可变文档深拷贝快照（Delete 操作时为 nil）
}
