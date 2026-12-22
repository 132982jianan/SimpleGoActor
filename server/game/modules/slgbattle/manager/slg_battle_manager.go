package manager

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"strings"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/define"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/common/xls"
	battleactor "simplegoactor/server/game/modules/slgbattle/actor"
	battlemodel "simplegoactor/server/game/modules/slgbattle/model"
	battleutil "simplegoactor/server/game/modules/slgbattle/util"
	worldmodel "simplegoactor/server/game/modules/slgworld/model"
)

/*
战斗向大地图 SlgMapActor 异步反馈回调接口（由 SlgWorldService 自动按接口注入）
*/
type BattleMapCallback interface {
	PostSlgMapActorBroadcastBattleFrame(frame *clientpb.SlgBattleFramePush)
	PostSlgMapActorBattleFinished(result BattleFinishResult)
}

/*
在 SlgBattleActor 邮箱内串行驱动 2Hz 空间追击射程 + 1Hz Skill->Effect->Buff 实时战斗
*/
type SlgBattleManager struct {
	battleMapCallback BattleMapCallback `inject:"optional"` //回调 SlgWorldService 异步广播战斗帧与回写战毕结果
	rng               *rand.Rand        //战局内伪随机数生成器（用于技能概率与暴击判定）
}

/*
功能: SetMapCallback 供单元测试或运行时显式注入战局回写大地图的回调接口
*/
func (slgBattleManager *SlgBattleManager) SetMapCallback(callback BattleMapCallback) {
	slgBattleManager.battleMapCallback = callback
}

/*
功能: randFloat 生成 [0,1) 区间随机浮点数用于技能触发概率与暴击判定
*/
func (slgBattleManager *SlgBattleManager) randFloat() float64 {
	if slgBattleManager.rng == nil {
		slgBattleManager.rng = rand.New(rand.NewPCG(0xba771e01, 0x51605160))
	}
	return slgBattleManager.rng.Float64()
}

/*
功能: initParticipant 补齐参战单位的默认射程、移速、英雄技能列表与保底攻防属性
*/
func (slgBattleManager *SlgBattleManager) initParticipant(participant *battlemodel.BattleParticipant) {
	// 1. 初始化技能冷却表与施法统计表，并按兵种补齐默认攻击射程与移速
	if participant.SkillCDMap == nil {
		participant.SkillCDMap = make(map[int32]int32)
	}
	if participant.SkillCasts == nil {
		participant.SkillCasts = make(map[string]int)
	}
	if participant.AttackRangeX100 <= 0 {
		switch xls.ESlgUnitClass(participant.UnitClass) {
		case xls.ESlgUnitClass_archer:
			participant.AttackRangeX100 = define.BattleDefaultArcherRangeX100
		case xls.ESlgUnitClass_mage:
			participant.AttackRangeX100 = define.BattleDefaultMageRangeX100
		default:
			participant.AttackRangeX100 = define.BattleDefaultMeleeRangeX100
		}
	}
	if participant.MoveSpeedTiles <= 0 {
		participant.MoveSpeedTiles = 2.0
	}
	// 2. 若未显式指定技能列表则按统帅英雄配置展开主动与被动技能 ID
	if len(participant.SkillIDs) == 0 && len(participant.HeroIDs) > 0 {
		for _, heroID := range participant.HeroIDs {
			heroConfig := config.Tables().TbSlgHeroConfig.Get(heroID)
			if heroConfig == nil {
				continue
			}
			if heroConfig.ActiveSkillId > 0 {
				participant.SkillIDs = append(participant.SkillIDs, heroConfig.ActiveSkillId)
			}
			if heroConfig.PassiveSkillId > 0 {
				participant.SkillIDs = append(participant.SkillIDs, heroConfig.PassiveSkillId)
			}
		}
	}
	// 3. 补齐兵力上限与基础攻防保底值防止除零异常
	if participant.MaxTroops <= 0 {
		participant.MaxTroops = participant.CurrentTroops
	}
	if participant.Attr.Atk <= 0 {
		participant.Attr.Atk = 120
	}
	if participant.Attr.Def <= 0 {
		participant.Attr.Def = 100
	}
}

/*
功能: effectiveAttackRangeX100 计算攻守双方边缘对齐后的实际中心点攻击判定距离（攻击射程 + 双方物理半径）
*/
func effectiveAttackRangeX100(attacker, target *battlemodel.BattleParticipant) float64 {
	return float64(attacker.AttackRangeX100 + attacker.BodyRadiusX100 + target.BodyRadiusX100)
}

/*
功能: minSeparationX100 计算两参战单位的最小不重叠中心间距
*/
func minSeparationX100(unitA, unitB *battlemodel.BattleParticipant) float64 {
	sum := unitA.BodyRadiusX100 + unitB.BodyRadiusX100
	if sum <= 0 {
		return 0
	}
	return float64(sum + 30)
}

/*
功能: HandleCreateBattleInstance 创建新战局、登记初始参战单位并触发第 0 拍开战被动技能
*/
func (slgBattleManager *SlgBattleManager) HandleCreateBattleInstance(
	slgBattleActor *battleactor.SlgBattleActor,
	slgBattleCreateAsk *rpcpb.SlgBattleCreateAsk,
) (*rpcpb.SlgBattleCreateAnswer, error) {
	// 1. 解析战局创建载荷并初始化参战单位映射
	battleState := slgBattleActor.State
	var createPayload BattleCreatePayload
	_ = json.Unmarshal(slgBattleCreateAsk.GetPayloadJson(), &createPayload)
	battleState.BattleID = createPayload.BattleID
	battleState.ServerID = createPayload.ServerID
	battleState.BattleKind = createPayload.BattleKind
	battleState.TargetObjID = createPayload.TargetObjID
	battleState.CenterX = createPayload.CenterX
	battleState.CenterY = createPayload.CenterY
	battleState.Units = make(map[int64]*battlemodel.BattleParticipant, len(createPayload.Participants))
	battleState.UnitOrder = make([]int64, 0, len(createPayload.Participants))
	for _, participant := range createPayload.Participants {
		slgBattleManager.initParticipant(participant)
		battleState.Units[participant.UnitEntityID] = participant
		battleState.UnitOrder = append(battleState.UnitOrder, participant.UnitEntityID)
	}

	// 2. 第 0 拍锁定初始目标并触发全部 OnBattleStart(1) 被动开战技能
	var startEvents []*clientpb.SlgBattleEventFrame
	for _, unitID := range battleState.UnitOrder {
		unit := battleState.Units[unitID]
		slgBattleManager.ensureLockTarget(battleState, unit)
		slgBattleManager.triggerSkills(battleState, unit, 1, nil, &startEvents)
	}
	slgBattleManager.emitFrame(battleState, startEvents)
	return &rpcpb.SlgBattleCreateAnswer{Ok: true}, nil
}

/*
功能: HandleReinforceBattleUnit 向进行中的实时战局增援入团新部队并触发其开战被动技能
*/
func (slgBattleManager *SlgBattleManager) HandleReinforceBattleUnit(
	slgBattleActor *battleactor.SlgBattleActor,
	slgBattleReinforceAsk *rpcpb.SlgBattleReinforceAsk,
) (*rpcpb.SlgBattleReinforceAnswer, error) {
	// 1. 校验战局未结束并反序列化增援单位，已入团时做幂等跳过
	battleState := slgBattleActor.State
	if battleState.Finished {
		return &rpcpb.SlgBattleReinforceAnswer{Ok: false}, nil
	}
	var participant battlemodel.BattleParticipant
	_ = json.Unmarshal(slgBattleReinforceAsk.GetParticipantJson(), &participant)
	if _, exists := battleState.Units[participant.UnitEntityID]; exists {
		return &rpcpb.SlgBattleReinforceAnswer{Ok: true}, nil
	}
	// 2. 初始化增援单位并登记入战局顺序表，锁定敌方目标后触发开战被动技并广播帧
	slgBattleManager.initParticipant(&participant)
	battleState.Units[participant.UnitEntityID] = &participant
	battleState.UnitOrder = append(battleState.UnitOrder, participant.UnitEntityID)
	var events []*clientpb.SlgBattleEventFrame
	slgBattleManager.ensureLockTarget(battleState, &participant)
	slgBattleManager.triggerSkills(battleState, &participant, 1, nil, &events)
	if len(events) > 0 {
		slgBattleManager.emitFrame(battleState, events)
	}
	return &rpcpb.SlgBattleReinforceAnswer{Ok: true}, nil
}

/*
功能: HandleRedirectBattleUnit 处理战中切换锁定敌方目标或风筝拉扯走位坐标指令
*/
func (slgBattleManager *SlgBattleManager) HandleRedirectBattleUnit(
	slgBattleActor *battleactor.SlgBattleActor,
	slgBattleRedirectAsk *rpcpb.SlgBattleRedirectAsk,
) (*rpcpb.SlgBattleRedirectAnswer, error) {
	// 1. 校验战局未结束且目标部队处于存活在战状态
	battleState := slgBattleActor.State
	if battleState.Finished {
		return &rpcpb.SlgBattleRedirectAnswer{Ok: false}, nil
	}
	unit := battleState.Units[slgBattleRedirectAsk.GetUnitEntityId()]
	if unit == nil || unit.CurrentTroops <= 0 || unit.Retreated {
		return &rpcpb.SlgBattleRedirectAnswer{Ok: false}, nil
	}
	// 2. 按指令切换锁定敌方单位，或设置风筝拉扯目标走位坐标
	if slgBattleRedirectAsk.GetTargetTroopId() > 0 {
		if enemy := battleState.Units[slgBattleRedirectAsk.GetTargetTroopId()]; enemy != nil && enemy.Side != unit.Side && enemy.CurrentTroops > 0 {
			unit.LockTargetID = slgBattleRedirectAsk.GetTargetTroopId()
			unit.MoveTargetX100 = 0
			unit.MoveTargetY100 = 0
		}
	} else if slgBattleRedirectAsk.GetMoveX100() > 0 || slgBattleRedirectAsk.GetMoveY100() > 0 {
		unit.MoveTargetX100 = slgBattleRedirectAsk.GetMoveX100()
		unit.MoveTargetY100 = slgBattleRedirectAsk.GetMoveY100()
	}
	return &rpcpb.SlgBattleRedirectAnswer{Ok: true}, nil
}

/*
功能: HandleRetreatBattleUnit 触发指定部队提前脱战撤军（若被贴身则吃一次追击伤）并检查战局结束
*/
func (slgBattleManager *SlgBattleManager) HandleRetreatBattleUnit(
	slgBattleActor *battleactor.SlgBattleActor,
	slgBattleRetreatAsk *rpcpb.SlgBattleRetreatAsk,
) (*rpcpb.SlgBattleRetreatAnswer, error) {
	// 1. 校验战局与参战单位状态
	battleState := slgBattleActor.State
	if battleState.Finished {
		return &rpcpb.SlgBattleRetreatAnswer{Ok: false}, nil
	}
	unit := battleState.Units[slgBattleRetreatAsk.GetUnitEntityId()]
	if unit == nil || unit.Retreated {
		return &rpcpb.SlgBattleRetreatAnswer{Ok: false}, nil
	}

	// 2. 近战贴身强撤结算一次追击伤并标记脱战撤军
	var events []*clientpb.SlgBattleEventFrame
	for _, unitID := range battleState.UnitOrder {
		enemy := battleState.Units[unitID]
		if enemy.Side == unit.Side || enemy.CurrentTroops <= 0 || enemy.Retreated {
			continue
		}
		if battleutil.DistX100(enemy.X100, enemy.Y100, unit.X100, unit.Y100) <= effectiveAttackRangeX100(enemy, unit) {
			damage := slgBattleManager.computeDamage(battleState, enemy, unit, 80, false, false)
			slgBattleManager.applyDamage(battleState, enemy, unit, damage, 1, 0, "追击", &events)
			break
		}
	}
	unit.Retreated = true
	events = append(events, &clientpb.SlgBattleEventFrame{
		EventType: define.BattleEventRetreatOrReset,
		SourceId:  unit.UnitEntityID,
		Label:     "脱战撤军",
	})
	slgBattleManager.checkFinishAndEmit(slgBattleActor, events)
	return &rpcpb.SlgBattleRetreatAnswer{Ok: true}, nil
}

/*
功能: HandleTickBattleHalfStep 2Hz(500ms) 空间追击移动 + 逢偶拍 1Hz 权威回合结算
*/
func (slgBattleManager *SlgBattleManager) HandleTickBattleHalfStep(
	slgBattleActor *battleactor.SlgBattleActor,
	_ *rpcpb.SlgBattleHalfTickAsk,
) (*rpcpb.SlgBattleHalfTickAnswer, error) {
	battleState := slgBattleActor.State
	if battleState.Finished {
		slgBattleActor.Close()
		return &rpcpb.SlgBattleHalfTickAnswer{Ok: true}, nil
	}
	battleState.HalfTickCount++
	var events []*clientpb.SlgBattleEventFrame

	// 1. 2Hz（每 500ms）空间追击、走位拉扯与野怪 leashRadius 仇恨拉脱检测
	leashed := slgBattleManager.stepSpatial2Hz(battleState, &events)
	if leashed {
		slgBattleManager.finishBattle(slgBattleActor, 0, events)
		return &rpcpb.SlgBattleHalfTickAnswer{Ok: true}, nil
	}

	// 2. 1Hz（每 2 次半拍 = 1000ms）权威回合：DOT/HOT -> 普攻/反击 -> 满怒大招/被动 -> 过期 Buff 递减
	if battleState.HalfTickCount%2 == 0 {
		battleState.Round++
		slgBattleManager.stepCombatRound1Hz(battleState, &events)
		slgBattleManager.checkFinishAndEmit(slgBattleActor, events)
	}
	return &rpcpb.SlgBattleHalfTickAnswer{Ok: true}, nil
}

/*
功能: HandleForceEndBattle 优雅停服或外部强制中止战局并安全脱战回写全部单位
*/
func (slgBattleManager *SlgBattleManager) HandleForceEndBattle(
	slgBattleActor *battleactor.SlgBattleActor,
	_ *rpcpb.SlgBattleForceEndStopAsk,
) (*rpcpb.SlgBattleForceEndStopAnswer, error) {
	if !slgBattleActor.State.Finished {
		slgBattleManager.finishBattle(slgBattleActor, 0, nil)
	}
	return &rpcpb.SlgBattleForceEndStopAnswer{Ok: true}, nil
}

/*
功能: HandleShutdownBattleInstance 优雅停服时强制结束进行中的战局并关闭对应 BattleActor
*/
func (slgBattleManager *SlgBattleManager) HandleShutdownBattleInstance(slgBattleActor *battleactor.SlgBattleActor) (*rpcpb.SlgBattleShutdownAnswer, error) {
	if slgBattleActor.State != nil && !slgBattleActor.State.Finished {
		slgBattleManager.finishBattle(slgBattleActor, 0, nil)
	}
	slgBattleActor.Close()
	return &rpcpb.SlgBattleShutdownAnswer{Ok: true}, nil
}

/*
功能: stepSpatial2Hz 执行 2Hz 空间移动、射程逼近与野怪拉脱回血检测
*/
func (slgBattleManager *SlgBattleManager) stepSpatial2Hz(battleState *battleactor.SlgBattleActorState, events *[]*clientpb.SlgBattleEventFrame) bool {
	for _, unitID := range battleState.UnitOrder {
		// 1. 过滤阵亡、已撤退及不可移动的纯静态建筑，优先执行玩家手动风筝拉扯走位
		unit := battleState.Units[unitID]
		if unit.CurrentTroops <= 0 || unit.Retreated {
			continue
		}
		// 静态城池/据点不移动（野怪可在 leashRadius 内小范围追击）
		if unit.IsStaticObj && unit.LeashRadiusX100 <= 0 {
			continue
		}

		// 主动拉扯风筝走位优先
		if unit.MoveTargetX100 > 0 || unit.MoveTargetY100 > 0 {
			step := unit.MoveSpeedTiles * 50.0 // 0.5s * 100
			battleutil.MoveToward(&unit.X100, &unit.Y100, unit.MoveTargetX100, unit.MoveTargetY100, step)
			if battleutil.DistX100(unit.X100, unit.Y100, unit.MoveTargetX100, unit.MoveTargetY100) < 20 {
				unit.MoveTargetX100 = 0
				unit.MoveTargetY100 = 0
			}
			continue
		}

		// 2. 锁定最近敌方单位并沿边缘射程与最小防重叠间距逼近目标
		target := slgBattleManager.ensureLockTarget(battleState, unit)
		if target == nil {
			continue
		}
		distance := battleutil.DistX100(unit.X100, unit.Y100, target.X100, target.Y100)
		effectiveRange := effectiveAttackRangeX100(unit, target)
		minSeparation := minSeparationX100(unit, target)
		desiredDistance := effectiveRange
		if desiredDistance < minSeparation {
			desiredDistance = minSeparation
		}
		if distance > desiredDistance {
			step := unit.MoveSpeedTiles * 50.0
			maxStep := distance - math.Max(minSeparation, desiredDistance-20.0)
			if maxStep > 0 {
				if step > maxStep {
					step = maxStep
				}
				battleutil.MoveToward(&unit.X100, &unit.Y100, target.X100, target.Y100, step)
			}
		}

		// 3. 检测野怪是否超出 leashRadius 仇恨半径，超限时归位回满血并触发拉脱结束
		if unit.IsStaticObj && unit.LeashRadiusX100 > 0 {
			distanceFromHome := battleutil.DistX100(unit.X100, unit.Y100, unit.HomeX100, unit.HomeY100)
			if distanceFromHome > float64(unit.LeashRadiusX100) {
				unit.X100 = unit.HomeX100
				unit.Y100 = unit.HomeY100
				unit.CurrentTroops = unit.MaxTroops
				*events = append(*events, &clientpb.SlgBattleEventFrame{
					EventType: define.BattleEventRetreatOrReset,
					SourceId:  unit.UnitEntityID,
					Label:     "脱战回血",
				})
				return true
			}
		}
	}
	return false
}

/*
功能: stepCombatRound1Hz 执行 1Hz 权威战斗回合（DOT/HOT、普攻与射程内反击、满怒大招与 Buff 过期清理）
*/
func (slgBattleManager *SlgBattleManager) stepCombatRound1Hz(battleState *battleactor.SlgBattleActorState, events *[]*clientpb.SlgBattleEventFrame) {
	// 1. 回合开始：结算所有单位的 DOT / HOT 及 OnRoundTick(6) 周期技能
	for _, unitID := range battleState.UnitOrder {
		unit := battleState.Units[unitID]
		if unit.CurrentTroops <= 0 || unit.Retreated {
			continue
		}
		for _, activeBuff := range unit.Buffs {
			if activeBuff.RemainRounds <= 0 {
				continue
			}
			if activeBuff.BuffType == 2 && activeBuff.TickFactor > 0 { // DOT 灼烧/流血
				sourceUnit := battleState.Units[activeBuff.SourceID]
				if sourceUnit == nil {
					sourceUnit = unit
				}
				dotDamage := slgBattleManager.computeDamage(battleState, sourceUnit, unit, activeBuff.TickFactor*activeBuff.Stacks, false, false)
				slgBattleManager.applyDamage(battleState, sourceUnit, unit, dotDamage, 7, activeBuff.BuffID, "灼烧", events)
			} else if activeBuff.BuffType == 3 && activeBuff.TickFactor > 0 { // HOT 持续治疗轻伤
				healAmount := slgBattleManager.computeHeal(unit, activeBuff.TickFactor)
				slgBattleManager.applyHeal(unit, healAmount, 0, "再生", events)
			}
		}
		if unit.CurrentTroops > 0 {
			slgBattleManager.triggerSkills(battleState, unit, 6, nil, events)
		}
	}

	// 2. 逐单位执行普攻、反击（仅在敌方射程内！远程风筝近战不触发隔空反伤）、满怒主动大招
	for _, unitID := range battleState.UnitOrder {
		unit := battleState.Units[unitID]
		if unit.CurrentTroops <= 0 || unit.Retreated {
			continue
		}
		target := slgBattleManager.ensureLockTarget(battleState, unit)
		if target == nil || target.CurrentTroops <= 0 {
			continue
		}
		distance := battleutil.DistX100(unit.X100, unit.Y100, target.X100, target.Y100)
		if distance > effectiveAttackRangeX100(unit, target) {
			continue
		}

		stunned := battleutil.HasControlBuff(unit, 6)
		disarmed := battleutil.HasControlBuff(unit, 5)
		silenced := battleutil.HasControlBuff(unit, 4)

		// 2a. 普攻阶段（未被眩晕且未被缴械）
		if !stunned && !disarmed {
			eventType := int32(1)
			if unit.AttackRangeX100 >= 300 {
				eventType = 3 // 远程弹道
			}
			damage := slgBattleManager.computeDamage(battleState, unit, target, 100, false, true)
			slgBattleManager.applyDamage(battleState, unit, target, damage, eventType, 0, "", events)

			// 普攻回怒（受 rage_gain 属性修正）
			rageGain := int32(math.Round(100.0 * (1.0 + float64(battleutil.EffectiveAttr(unit, 14))/10000.0)))
			battleutil.AddRage(unit, rageGain)

			// 触发 OnNormalAttack(3) 普攻后被动技
			slgBattleManager.triggerSkills(battleState, unit, 3, target, events)

			// 触发受击方 OnBeHit(4) 及近战射程内反击（核心机制：远程 4.5~5.0 格风筝近战 1.5 格时，绝不触发隔空反击！）
			if target.CurrentTroops > 0 && !target.Retreated {
				battleutil.AddRage(target, 50)
				slgBattleManager.triggerSkills(battleState, target, 4, unit, events)
				if effectiveAttackRangeX100(target, unit) >= distance && !battleutil.HasControlBuff(target, 6) && !battleutil.HasControlBuff(target, 5) {
					counterDamage := slgBattleManager.computeDamage(battleState, target, unit, 45, false, false)
					slgBattleManager.applyDamage(battleState, target, unit, counterDamage, 2, 0, "反击", events)
				}
			}
		}

		// 2b. 满怒主动大招阶段（怒气 >= 1000 且未被眩晕、未被沉默）
		if unit.CurrentTroops > 0 && unit.Rage >= 1000 && !stunned && !silenced {
			if slgBattleManager.triggerSkills(battleState, unit, 2, target, events) {
				unit.Rage = 0
			}
		}

		// 2c. 残血触发 OnHpBelow(5) 被动技
		if unit.CurrentTroops > 0 {
			slgBattleManager.triggerSkills(battleState, unit, 5, target, events)
		}
	}

	// 3. 回合末：全部 Buff 剩余拍数 -1 并清理过期 Buff
	for _, unitID := range battleState.UnitOrder {
		unit := battleState.Units[unitID]
		keptBuffs := unit.Buffs[:0]
		for _, activeBuff := range unit.Buffs {
			activeBuff.RemainRounds--
			if activeBuff.RemainRounds > 0 {
				keptBuffs = append(keptBuffs, activeBuff)
			}
		}
		unit.Buffs = keptBuffs
	}
}

/*
功能: triggerSkills 统一驱动 Skill -> Effect -> Buff 三层配置管线并按触发时机释放技能
*/
func (slgBattleManager *SlgBattleManager) triggerSkills(
	battleState *battleactor.SlgBattleActorState,
	caster *battlemodel.BattleParticipant,
	timing int32,
	primaryTarget *battlemodel.BattleParticipant,
	events *[]*clientpb.SlgBattleEventFrame,
) bool {
	triggeredAny := false
	for _, skillID := range caster.SkillIDs {
		// 1. 依次校验技能触发时机、兵种专精、冷却回合、血量/周期条件及触发概率
		skillConfig := config.Tables().TbSlgSkillConfig.Get(skillID)
		if skillConfig == nil || int32(skillConfig.TriggerTiming) != timing {
			continue
		}
		// 兵种专精限制校验
		if skillConfig.UnitClassLimit > 0 && caster.UnitClass != int32(skillConfig.UnitClassLimit) {
			continue
		}
		// CD 校验
		if readyRound, ok := caster.SkillCDMap[skillID]; ok && battleState.Round < readyRound {
			continue
		}
		// 残血阈值校验（OnHpBelow）
		if timing == 5 && skillConfig.TriggerParam > 0 {
			hpPercent := int32(float64(caster.CurrentTroops) * 100.0 / math.Max(1, float64(caster.MaxTroops)))
			if hpPercent > skillConfig.TriggerParam {
				continue
			}
		}
		// 周期触发校验（OnRoundTick）
		if timing == 6 && skillConfig.TriggerParam > 0 && (battleState.Round == 0 || battleState.Round%skillConfig.TriggerParam != 0) {
			continue
		}
		// 概率判定
		if skillConfig.ChancePct < 100 && slgBattleManager.randFloat()*100.0 >= float64(skillConfig.ChancePct) {
			continue
		}

		// 2. 筛选目标集合、记录冷却与施法次数并依次执行关联原子技能效果
		targets := slgBattleManager.selectTargets(battleState, caster, skillConfig, primaryTarget)
		if len(targets) == 0 {
			continue
		}
		if skillConfig.CooldownRounds > 0 {
			caster.SkillCDMap[skillID] = battleState.Round + skillConfig.CooldownRounds
		}
		caster.SkillCasts[skillConfig.Name]++
		triggeredAny = true

		effectIDs := battleutil.ParseCSVInt32(skillConfig.EffectIds)
		for _, effectID := range effectIDs {
			effectConfig := config.Tables().TbSlgSkillEffectConfig.Get(effectID)
			if effectConfig == nil {
				continue
			}
			slgBattleManager.executeEffect(battleState, caster, skillConfig, effectConfig, targets, events)
		}
	}
	return triggeredAny
}

/*
功能: selectTargets 根据技能目标类型（单体/自身/敌方或友方范围 AoE）筛选生效目标集合
*/
func (slgBattleManager *SlgBattleManager) selectTargets(
	battleState *battleactor.SlgBattleActorState,
	caster *battlemodel.BattleParticipant,
	skillConfig *xls.SlgSkillConfig,
	primaryTarget *battlemodel.BattleParticipant,
) []*battlemodel.BattleParticipant {
	// 1. 确定技能最大作用目标数
	maxTargets := int(skillConfig.MaxTargets)
	if maxTargets <= 0 {
		maxTargets = 1
	}
	// 2. 按技能目标类型分支筛选自身、友方范围 AoE、敌方范围 AoE 或当前锁定单体
	switch skillConfig.TargetType {
	case xls.ESlgSkillTarget_self:
		return []*battlemodel.BattleParticipant{caster}
	case xls.ESlgSkillTarget_friendly_aoe:
		selectedTargets := []*battlemodel.BattleParticipant{caster}
		radius := float64(skillConfig.AoeRadiusX100)
		if radius <= 0 {
			radius = 350
		}
		for _, unitID := range battleState.UnitOrder {
			if len(selectedTargets) >= maxTargets {
				break
			}
			unit := battleState.Units[unitID]
			if unit.UnitEntityID == caster.UnitEntityID || unit.Side != caster.Side || unit.CurrentTroops <= 0 || unit.Retreated {
				continue
			}
			if battleutil.DistX100(caster.X100, caster.Y100, unit.X100, unit.Y100) <= radius {
				selectedTargets = append(selectedTargets, unit)
			}
		}
		return selectedTargets
	case xls.ESlgSkillTarget_enemy_aoe_circle, xls.ESlgSkillTarget_enemy_aoe_fan:
		anchor := primaryTarget
		if anchor == nil {
			anchor = slgBattleManager.ensureLockTarget(battleState, caster)
		}
		if anchor == nil {
			return nil
		}
		radius := float64(skillConfig.AoeRadiusX100)
		if radius <= 0 {
			radius = 350
		}
		selectedTargets := []*battlemodel.BattleParticipant{anchor}
		for _, unitID := range battleState.UnitOrder {
			if len(selectedTargets) >= maxTargets {
				break
			}
			unit := battleState.Units[unitID]
			if unit.UnitEntityID == anchor.UnitEntityID || unit.Side == caster.Side || unit.CurrentTroops <= 0 || unit.Retreated {
				continue
			}
			if battleutil.DistX100(anchor.X100, anchor.Y100, unit.X100, unit.Y100) <= radius {
				selectedTargets = append(selectedTargets, unit)
			}
		}
		return selectedTargets
	default: // 1: Current Target
		target := primaryTarget
		if target == nil {
			target = slgBattleManager.ensureLockTarget(battleState, caster)
		}
		if target == nil || target.CurrentTroops <= 0 || target.Retreated {
			return nil
		}
		return []*battlemodel.BattleParticipant{target}
	}
}

/*
功能: executeEffect 执行 9 种原子技能效果（直伤、技能伤、真伤、治轻伤、护盾、怒气、挂 Buff、驱散净化、连击）
*/
func (slgBattleManager *SlgBattleManager) executeEffect(
	battleState *battleactor.SlgBattleActorState,
	caster *battlemodel.BattleParticipant,
	skillConfig *xls.SlgSkillConfig,
	effectConfig *xls.SlgSkillEffectConfig,
	baseTargets []*battlemodel.BattleParticipant,
	events *[]*clientpb.SlgBattleEventFrame,
) {
	// 1. 解析效果目标覆盖规则（如强制指向施法者自身）
	effectTargets := baseTargets
	if effectConfig.TargetOverride == define.SkillEffectTargetOverrideSelf {
		effectTargets = []*battlemodel.BattleParticipant{caster}
	}

	// 2. 遍历有效存活目标，按原子效果类型执行伤害、治疗、护盾、怒气、Buff 或驱散
	for _, target := range effectTargets {
		if target == nil || target.CurrentTroops <= 0 || target.Retreated {
			continue
		}
		switch effectConfig.EffectType {
		case xls.ESlgEffectType_direct_damage, xls.ESlgEffectType_skill_damage:
			damage := slgBattleManager.computeDamage(battleState, caster, target, effectConfig.FactorX100, false, true)
			slgBattleManager.applyDamage(battleState, caster, target, damage, define.BattleEventSkillDamage, skillConfig.SkillId, skillConfig.Name, events)
			if len(*events) > 0 {
				(*events)[len(*events)-1].AoeRadiusX100 = skillConfig.AoeRadiusX100
			}
		case xls.ESlgEffectType_true_damage:
			damage := slgBattleManager.computeDamage(battleState, caster, target, effectConfig.FactorX100, true, false)
			slgBattleManager.applyDamage(battleState, caster, target, damage, define.BattleEventSkillDamage, skillConfig.SkillId, skillConfig.Name+"(真伤)", events)
		case xls.ESlgEffectType_heal_light_wound:
			healAmount := slgBattleManager.computeHeal(target, effectConfig.FactorX100)
			slgBattleManager.applyHeal(target, healAmount, skillConfig.SkillId, skillConfig.Name, events)
		case xls.ESlgEffectType_add_shield:
			shield := int32(math.Round(math.Sqrt(math.Max(1, float64(caster.CurrentTroops))) * float64(effectConfig.FactorX100) / 10.0))
			if shield < 10 {
				shield = 10
			}
			target.ShieldPool += shield
			*events = append(*events, &clientpb.SlgBattleEventFrame{
				EventType: define.BattleEventShield,
				SourceId:  caster.UnitEntityID,
				TargetId:  target.UnitEntityID,
				SkillId:   skillConfig.SkillId,
				Value:     shield,
				Label:     skillConfig.Name + "·护盾",
			})
		case xls.ESlgEffectType_modify_rage:
			battleutil.AddRage(target, effectConfig.ValueParam)
		case xls.ESlgEffectType_apply_buff:
			slgBattleManager.applyBuff(caster, target, effectConfig.BuffId)
		case xls.ESlgEffectType_dispel_buff:
			wantDebuff := effectConfig.ValueParam == define.SkillEffectCleanseSelfDebuff
			keptBuffs := target.Buffs[:0]
			for _, activeBuff := range target.Buffs {
				if activeBuff.Dispellable && activeBuff.IsDebuff == wantDebuff {
					continue
				}
				keptBuffs = append(keptBuffs, activeBuff)
			}
			target.Buffs = keptBuffs
		case xls.ESlgEffectType_extra_attack:
			damage := slgBattleManager.computeDamage(battleState, caster, target, effectConfig.FactorX100, false, true)
			slgBattleManager.applyDamage(battleState, caster, target, damage, define.BattleEventNormalAttack, skillConfig.SkillId, "连击", events)
		}
	}
}

/*
功能: applyBuff 按配置的叠层覆盖规则（刷新/叠层/取高/异源共存）为目标挂载 Buff 实例
*/
func (slgBattleManager *SlgBattleManager) applyBuff(caster, target *battlemodel.BattleParticipant, buffID int32) {
	// 1. 读取 Buff 配置并构造待挂载的运行期实例
	buffConfig := config.Tables().TbSlgBuffConfig.Get(buffID)
	if buffConfig == nil {
		return
	}
	newBuff := &battlemodel.ActiveBuffInstance{
		BuffID:       buffConfig.BuffId,
		SourceID:     caster.UnitEntityID,
		Stacks:       1,
		RemainRounds: buffConfig.DurationRounds,
		IsDebuff:     buffConfig.IsDebuff,
		BuffType:     int32(buffConfig.BuffType),
		AttrType:     int32(buffConfig.AttrType),
		AttrValue:    buffConfig.AttrValue,
		TickFactor:   buffConfig.TickFactorX100,
		Dispellable:  buffConfig.Dispellable,
	}

	// 2. 按叠层覆盖规则处理异源共存、刷新、叠层或取高值替换，未命中同名时直接追加
	if buffConfig.StackRule == xls.ESlgBuffStackRule_coexist {
		// 同源刷新，异源共存
		for _, existingBuff := range target.Buffs {
			if existingBuff.BuffID == buffID && existingBuff.SourceID == caster.UnitEntityID {
				existingBuff.RemainRounds = buffConfig.DurationRounds
				return
			}
		}
		target.Buffs = append(target.Buffs, newBuff)
		return
	}

	for i, existingBuff := range target.Buffs {
		if existingBuff.BuffID != buffID {
			continue
		}
		switch buffConfig.StackRule {
		case xls.ESlgBuffStackRule_refresh:
			existingBuff.RemainRounds = buffConfig.DurationRounds
			return
		case xls.ESlgBuffStackRule_stack:
			if existingBuff.Stacks < buffConfig.MaxStacks {
				existingBuff.Stacks++
			}
			existingBuff.RemainRounds = buffConfig.DurationRounds
			return
		case xls.ESlgBuffStackRule_replace_higher:
			if math.Abs(float64(buffConfig.AttrValue)) >= math.Abs(float64(existingBuff.AttrValue)) {
				target.Buffs[i] = newBuff
			}
			return
		}
	}
	target.Buffs = append(target.Buffs, newBuff)
}

/*
功能: computeDamage 按开方非线性公式计算单次攻防伤害（综合兵力开方、克制、夹击增伤与暴击）
*/
func (slgBattleManager *SlgBattleManager) computeDamage(
	battleState *battleactor.SlgBattleActorState,
	attacker, defender *battlemodel.BattleParticipant,
	factorX100 int32,
	trueDamage bool,
	allowCrit bool,
) int32 {
	// 1. 提取攻守有效攻防属性与增减伤系数（真伤无视防御）
	attackerTroops := math.Max(1, float64(attacker.CurrentTroops))
	attackerAttack := math.Max(50, float64(battleutil.EffectiveAttr(attacker, 1)))
	defenderDefense := math.Max(100, float64(battleutil.EffectiveAttr(defender, 2)))
	if trueDamage {
		defenderDefense = 100
	}
	skillFactor := float64(factorX100) / 100.0
	damageUp := float64(battleutil.EffectiveAttr(attacker, 12)) / 10000.0
	damageDown := float64(battleutil.EffectiveAttr(defender, 13)) / 10000.0
	damageModifier := math.Max(0.25, 1.0+damageUp-damageDown)

	// 2. 计算兵种克制、多队围殴夹击增伤与暴击倍率
	counterMultiplier := 1.0
	if battleutil.IsCounter(attacker.UnitClass, defender.UnitClass) {
		bonus := attacker.CounterBonusPct
		if bonus <= 0 {
			bonus = 15
		}
		counterMultiplier = 1.0 + float64(bonus)/100.0
	}

	// 多队围殴夹击增伤（锁定同一目标的第 2 队起每队 +5%，上限 +25%）
	flankCount := 0
	for _, unitID := range battleState.UnitOrder {
		unit := battleState.Units[unitID]
		if unit.Side == attacker.Side && unit.CurrentTroops > 0 && !unit.Retreated && unit.LockTargetID == defender.UnitEntityID {
			flankCount++
		}
	}
	flankBonus := 0.0
	if flankCount > 1 {
		flankBonus = math.Min(0.25, float64(flankCount-1)*0.05)
	}
	flankMultiplier := 1.0 + flankBonus

	critMultiplier := 1.0
	if allowCrit {
		critRate := float64(battleutil.EffectiveAttr(attacker, 17)) / 10000.0
		if critRate > 0 && slgBattleManager.randFloat() < critRate {
			critMultiplier = 1.5 + float64(battleutil.EffectiveAttr(attacker, 18))/10000.0
		}
	}

	// 3. 合成开方非线性伤害值并做保底 1 点裁剪
	rawDamage := math.Sqrt(attackerTroops) * (attackerAttack / defenderDefense) * skillFactor * damageModifier * counterMultiplier * flankMultiplier * critMultiplier * 8.0
	damage := int32(math.Round(rawDamage))
	if damage < 1 {
		damage = 1
	}
	return damage
}

/*
功能: applyDamage 扣减目标护盾与在战兵力，按战局类型拆分轻伤/重伤/阵亡并追加战斗事件帧
*/
func (slgBattleManager *SlgBattleManager) applyDamage(
	battleState *battleactor.SlgBattleActorState,
	attacker, defender *battlemodel.BattleParticipant,
	damage int32,
	eventType int32,
	skillID int32,
	label string,
	events *[]*clientpb.SlgBattleEventFrame,
) {
	// 1. 校验伤害与目标存活状态，非真伤时优先扣除吸收护盾池并扣减在战兵力
	if damage <= 0 || defender.CurrentTroops <= 0 {
		return
	}
	actualDamage := damage
	// 真伤无视护盾，其余先扣吸收护盾池
	if !strings.Contains(label, "真伤") && defender.ShieldPool > 0 {
		if defender.ShieldPool >= actualDamage {
			defender.ShieldPool -= actualDamage
			actualDamage = 0
		} else {
			actualDamage -= defender.ShieldPool
			defender.ShieldPool = 0
		}
	}
	if actualDamage > defender.CurrentTroops {
		actualDamage = defender.CurrentTroops
	}
	defender.CurrentTroops -= actualDamage
	attacker.TotalDamage += int64(actualDamage)

	// 2. 按战局类型拆分轻伤/重伤/阵亡三层伤亡归宿并追加战斗事件帧
	lightRatio, heavyRatio := battleutil.CasualtyRatio(battleState.BattleKind, defender.Side)
	lightWounded := int32(math.Round(float64(actualDamage) * lightRatio))
	heavyWounded := int32(math.Round(float64(actualDamage) * heavyRatio))
	deadTroops := actualDamage - lightWounded - heavyWounded
	if deadTroops < 0 {
		deadTroops = 0
	}
	defender.LightWounded += lightWounded
	defender.HeavyWounded += heavyWounded
	defender.DeadTroops += deadTroops

	*events = append(*events, &clientpb.SlgBattleEventFrame{
		EventType: eventType,
		SourceId:  attacker.UnitEntityID,
		TargetId:  defender.UnitEntityID,
		SkillId:   skillID,
		Value:     actualDamage,
		Label:     label,
	})
}

/*
功能: computeHeal 根据当前兵力开方与技能系数计算单次可恢复的轻伤兵力数量
*/
func (slgBattleManager *SlgBattleManager) computeHeal(unit *battlemodel.BattleParticipant, factorX100 int32) int32 {
	healAmount := int32(math.Round(math.Sqrt(math.Max(1, float64(unit.CurrentTroops))) * float64(factorX100) / 14.0))
	if healAmount < 1 {
		healAmount = 1
	}
	if healAmount > unit.LightWounded {
		healAmount = unit.LightWounded
	}
	return healAmount
}

/*
功能: applyHeal 将轻伤兵力治疗恢复为在战兵力并记录治疗战斗事件帧
*/
func (slgBattleManager *SlgBattleManager) applyHeal(unit *battlemodel.BattleParticipant, healAmount int32, skillID int32, label string, events *[]*clientpb.SlgBattleEventFrame) {
	// 1. 将轻伤兵力恢复至在战兵力（不超过初始兵力上限）并累计总治疗量
	if healAmount <= 0 {
		return
	}
	unit.LightWounded -= healAmount
	unit.CurrentTroops += healAmount
	if unit.CurrentTroops > unit.MaxTroops {
		unit.CurrentTroops = unit.MaxTroops
	}
	unit.TotalHeal += int64(healAmount)
	// 2. 追加治疗战斗事件帧用于前端表现
	*events = append(*events, &clientpb.SlgBattleEventFrame{
		EventType: define.BattleEventHeal,
		SourceId:  unit.UnitEntityID,
		TargetId:  unit.UnitEntityID,
		SkillId:   skillID,
		Value:     healAmount,
		Label:     label,
	})
}

/*
功能: checkFinishAndEmit 判定双方存活状态或回合上限，若结束则进入战毕结算否则广播本拍战斗帧
*/
func (slgBattleManager *SlgBattleManager) checkFinishAndEmit(slgBattleActor *battleactor.SlgBattleActor, events []*clientpb.SlgBattleEventFrame) {
	// 1. 巡检红蓝双方是否仍有未撤退的存活参战部队
	battleState := slgBattleActor.State
	side1Alive := false
	side2Alive := false
	for _, unitID := range battleState.UnitOrder {
		unit := battleState.Units[unitID]
		if unit.CurrentTroops > 0 && !unit.Retreated {
			if unit.Side == 1 {
				side1Alive = true
			} else {
				side2Alive = true
			}
		}
	}
	// 2. 任一方全灭或达到 120 拍上限则判定胜负并进入终结结算，否则广播本拍战斗帧
	if !side1Alive || !side2Alive || battleState.Round >= 120 {
		var winner int32
		if side1Alive && !side2Alive {
			winner = 1
		} else if side2Alive && !side1Alive {
			winner = 2
		}
		slgBattleManager.finishBattle(slgBattleActor, winner, events)
		return
	}
	slgBattleManager.emitFrame(battleState, events)
}

/*
功能: finishBattle 完成战局终结结算、投递结构化战报邮件并单向回调 Region 回写伤亡与战利品
*/
func (slgBattleManager *SlgBattleManager) finishBattle(slgBattleActor *battleactor.SlgBattleActor, winnerSide int32, events []*clientpb.SlgBattleEventFrame) {
	// 1. 标记战局结束并广播最后一拍终结帧
	battleState := slgBattleActor.State
	battleState.Finished = true
	slgBattleManager.emitFrame(battleState, events)

	// 2. 统计双方总战损与野怪掉落奖励，并按兵种比例拆解各单位存活/重伤与结构化战报
	var rewardExp int32
	var rewardItemID int32
	var rewardItemCount int64
	reportUnits := make([]worldmodel.SlgBattleReportUnit, 0, len(battleState.UnitOrder))
	outcomes := make([]BattleUnitOutcome, 0, len(battleState.UnitOrder))

	var side1Losses, side2Losses int64
	for _, unitID := range battleState.UnitOrder {
		unit := battleState.Units[unitID]
		loss := int64(unit.HeavyWounded + unit.DeadTroops)
		if unit.Side == 1 {
			side1Losses += loss
		} else {
			side2Losses += loss
			if unit.RewardExp > 0 {
				rewardExp = unit.RewardExp
			}
			if unit.RewardItemID > 0 {
				rewardItemID = unit.RewardItemID
				rewardItemCount = unit.RewardItemCount
			}
		}
	}

	for _, unitID := range battleState.UnitOrder {
		unit := battleState.Units[unitID]
		// 轻伤战毕回城自愈，归入 survived
		totalSurvived := unit.CurrentTroops + unit.LightWounded
		if totalSurvived > unit.MaxTroops {
			totalSurvived = unit.MaxTroops
		}
		survivedMap := battleutil.SplitByRatio(unit.InitialUnits, totalSurvived)
		woundedMap := battleutil.SplitByRatio(unit.InitialUnits, unit.HeavyWounded)

		killsGain := int64(0)
		if unit.Side == 1 && side2Losses > 0 {
			killsGain = side2Losses
		} else if unit.Side == 2 && side1Losses > 0 {
			killsGain = side1Losses
		}
		expGain := int32(0)
		if winnerSide == unit.Side && rewardExp > 0 {
			expGain = rewardExp
		}

		outcomes = append(outcomes, BattleUnitOutcome{
			UnitEntityID:  unit.UnitEntityID,
			IsStaticObj:   unit.IsStaticObj,
			Side:          unit.Side,
			OwnerPlayerID: unit.OwnerPlayerID,
			RemainTroops:  unit.CurrentTroops,
			LightWounded:  unit.LightWounded,
			HeavyWounded:  unit.HeavyWounded,
			DeadTroops:    unit.DeadTroops,
			SurvivedUnits: survivedMap,
			WoundedUnits:  woundedMap,
			Retreated:     unit.Retreated,
			HeroExpGain:   expGain,
			KillsGain:     killsGain,
		})
		reportUnits = append(reportUnits, worldmodel.SlgBattleReportUnit{
			UnitEntityID:  unit.UnitEntityID,
			Side:          unit.Side,
			OwnerPlayerID: unit.OwnerPlayerID,
			Name:          unit.Name,
			LeadHeroID:    unit.LeadHeroID,
			UnitClass:     unit.UnitClass,
			InitialTroops: unit.MaxTroops,
			RemainTroops:  unit.CurrentTroops,
			LightWounded:  unit.LightWounded,
			HeavyWounded:  unit.HeavyWounded,
			DeadTroops:    unit.DeadTroops,
			TotalDamage:   unit.TotalDamage,
			TotalHeal:     unit.TotalHeal,
			SkillCasts:    unit.SkillCasts,
		})
	}

	report := worldmodel.SlgBattleReport{
		BattleID:   battleState.BattleID,
		ServerID:   battleState.ServerID,
		BattleKind: battleState.BattleKind,
		CenterX:    battleState.CenterX,
		CenterY:    battleState.CenterY,
		Rounds:     battleState.Round,
		WinnerSide: winnerSide,
		Units:      reportUnits,
		Timestamp:  clock.NowMillis(),
	}
	reportBytes, _ := json.Marshal(report)

	// 3. 异步向所有参战玩家邮箱投递结构化战报邮件（center.MailActor 跨服互通）
	sentPlayers := make(map[int64]bool)
	for _, unit := range battleState.Units {
		if unit.OwnerPlayerID <= 0 || sentPlayers[unit.OwnerPlayerID] {
			continue
		}
		sentPlayers[unit.OwnerPlayerID] = true
		resultWord := "平局/脱战"
		if winnerSide == unit.Side {
			resultWord = "胜利"
		} else if winnerSide > 0 {
			resultWord = "战败"
		}
		rpc.PostCenter(rpcpb.CenterRpcServiceClient.SendMail, &rpcpb.CenterSendMailAsk{
			ReceiverId:     unit.OwnerPlayerID,
			ReceiverServer: battleState.ServerID,
			Category:       int32(clientpb.MailCategory_MAIL_CATEGORY_BATTLE),
			Title:          fmt.Sprintf("战斗战报（%s · (%d,%d)）", resultWord, battleState.CenterX, battleState.CenterY),
			Content:        fmt.Sprintf("在坐标 (%d,%d) 经历 %d 拍激战，战斗结果：%s。", battleState.CenterX, battleState.CenterY, battleState.Round, resultWord),
			ReportJson:     string(reportBytes),
		})
	}

	// 4. 异步单向回调大地图回写战毕结果并关闭当前 SlgBattleActor
	if slgBattleManager.battleMapCallback != nil {
		slgBattleManager.battleMapCallback.PostSlgMapActorBattleFinished(BattleFinishResult{
			BattleID:        battleState.BattleID,
			ServerID:        battleState.ServerID,
			BattleKind:      battleState.BattleKind,
			TargetObjID:     battleState.TargetObjID,
			CenterX:         battleState.CenterX,
			CenterY:         battleState.CenterY,
			WinnerSide:      winnerSide,
			Rounds:          battleState.Round,
			RewardExp:       rewardExp,
			RewardItemID:    rewardItemID,
			RewardItemCount: rewardItemCount,
			Units:           outcomes,
			ReportJSON:      string(reportBytes),
		})
	}
	slgBattleActor.Close()
}

/*
功能: emitFrame 组装当前拍次的参战单位快照与事件帧并通过回调异步广播给大地图九宫格订阅者
*/
func (slgBattleManager *SlgBattleManager) emitFrame(battleState *battleactor.SlgBattleActorState, events []*clientpb.SlgBattleEventFrame) {
	// 1. 校验地图回调可用并汇总所有参战单位的实时兵力、位置、怒气与 Buff 快照
	if slgBattleManager.battleMapCallback == nil {
		return
	}
	unitFrames := make([]*clientpb.SlgBattleUnitFrame, 0, len(battleState.UnitOrder))
	for _, unitID := range battleState.UnitOrder {
		unit := battleState.Units[unitID]
		buffViews := make([]*clientpb.SlgActiveBuffView, 0, len(unit.Buffs))
		for _, activeBuff := range unit.Buffs {
			buffViews = append(buffViews, &clientpb.SlgActiveBuffView{
				BuffId:       activeBuff.BuffID,
				Stacks:       activeBuff.Stacks,
				RemainRounds: activeBuff.RemainRounds,
				IsDebuff:     activeBuff.IsDebuff,
			})
		}
		unitFrames = append(unitFrames, &clientpb.SlgBattleUnitFrame{
			UnitEntityId:  unit.UnitEntityID,
			Side:          unit.Side,
			OwnerPlayerId: unit.OwnerPlayerID,
			Name:          unit.Name,
			LeadHeroId:    unit.LeadHeroID,
			UnitClass:     unit.UnitClass,
			X100:          unit.X100,
			Y100:          unit.Y100,
			CurrentTroops: unit.CurrentTroops,
			MaxTroops:     unit.MaxTroops,
			ShieldPool:    unit.ShieldPool,
			Rage:          unit.Rage,
			LockTargetId:  unit.LockTargetID,
			Buffs:         buffViews,
		})
	}
	// 2. 通过异步回调将本拍完整战斗帧推送给大地图九宫格订阅者
	slgBattleManager.battleMapCallback.PostSlgMapActorBroadcastBattleFrame(&clientpb.SlgBattleFramePush{
		ServerId: battleState.ServerID,
		BattleId: battleState.BattleID,
		Round:    battleState.Round,
		Finished: battleState.Finished,
		CenterX:  battleState.CenterX,
		CenterY:  battleState.CenterY,
		Units:    unitFrames,
		Events:   events,
	})
}

/*
功能: ensureLockTarget 校验当前锁定敌方目标是否有效，失效时自动就近选择存活敌方单位
*/
func (slgBattleManager *SlgBattleManager) ensureLockTarget(battleState *battleactor.SlgBattleActorState, unit *battlemodel.BattleParticipant) *battlemodel.BattleParticipant {
	// 1. 若当前锁定敌方单位仍存活且未撤退则直接复用
	if unit.LockTargetID > 0 {
		if lockedTarget := battleState.Units[unit.LockTargetID]; lockedTarget != nil && lockedTarget.Side != unit.Side && lockedTarget.CurrentTroops > 0 && !lockedTarget.Retreated {
			return lockedTarget
		}
	}
	// 2. 否则扫描全部存活敌方单位，按空间距离就近重新锁定目标
	var bestTarget *battlemodel.BattleParticipant
	bestDistance := math.MaxFloat64
	for _, unitID := range battleState.UnitOrder {
		candidate := battleState.Units[unitID]
		if candidate.Side == unit.Side || candidate.CurrentTroops <= 0 || candidate.Retreated {
			continue
		}
		distance := battleutil.DistX100(unit.X100, unit.Y100, candidate.X100, candidate.Y100)
		if distance < bestDistance {
			bestDistance = distance
			bestTarget = candidate
		}
	}
	if bestTarget != nil {
		unit.LockTargetID = bestTarget.UnitEntityID
	} else {
		unit.LockTargetID = 0
	}
	return bestTarget
}
