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
	PostBroadcastBattleFrame(frame *clientpb.SlgBattleFramePush)
	PostBattleFinished(result BattleFinishResult)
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
func (slgBattleManager *SlgBattleManager) initParticipant(p *battlemodel.BattleParticipant) {
	// 1. 初始化技能冷却表与施法统计表，并按兵种补齐默认攻击射程与移速
	if p.SkillCDMap == nil {
		p.SkillCDMap = make(map[int32]int32)
	}
	if p.SkillCasts == nil {
		p.SkillCasts = make(map[string]int)
	}
	if p.AttackRangeX100 <= 0 {
		switch xls.ESlgUnitClass(p.UnitClass) {
		case xls.ESlgUnitClass_archer:
			p.AttackRangeX100 = define.BattleDefaultArcherRangeX100
		case xls.ESlgUnitClass_mage:
			p.AttackRangeX100 = define.BattleDefaultMageRangeX100
		default:
			p.AttackRangeX100 = define.BattleDefaultMeleeRangeX100
		}
	}
	if p.MoveSpeedTiles <= 0 {
		p.MoveSpeedTiles = 2.0
	}
	// 2. 若未显式指定技能列表则按统帅英雄配置展开主动与被动技能 ID
	if len(p.SkillIDs) == 0 && len(p.HeroIDs) > 0 {
		for _, heroID := range p.HeroIDs {
			hCfg := config.Tables().TbSlgHeroConfig.Get(heroID)
			if hCfg == nil {
				continue
			}
			if hCfg.ActiveSkillId > 0 {
				p.SkillIDs = append(p.SkillIDs, hCfg.ActiveSkillId)
			}
			if hCfg.PassiveSkillId > 0 {
				p.SkillIDs = append(p.SkillIDs, hCfg.PassiveSkillId)
			}
		}
	}
	// 3. 补齐兵力上限与基础攻防保底值防止除零异常
	if p.MaxTroops <= 0 {
		p.MaxTroops = p.CurrentTroops
	}
	if p.Attr.Atk <= 0 {
		p.Attr.Atk = 120
	}
	if p.Attr.Def <= 0 {
		p.Attr.Def = 100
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
	ask *rpcpb.SlgBattleCreateAsk,
) (*rpcpb.SlgBattleCreateAnswer, error) {
	// 1. 解析战局创建载荷并初始化参战单位映射
	state := slgBattleActor.State
	var req BattleCreatePayload
	_ = json.Unmarshal(ask.GetPayloadJson(), &req)
	state.BattleID = req.BattleID
	state.ServerID = req.ServerID
	state.BattleKind = req.BattleKind
	state.TargetObjID = req.TargetObjID
	state.CenterX = req.CenterX
	state.CenterY = req.CenterY
	state.Units = make(map[int64]*battlemodel.BattleParticipant, len(req.Participants))
	state.UnitOrder = make([]int64, 0, len(req.Participants))
	for _, participant := range req.Participants {
		slgBattleManager.initParticipant(participant)
		state.Units[participant.UnitEntityID] = participant
		state.UnitOrder = append(state.UnitOrder, participant.UnitEntityID)
	}

	// 2. 第 0 拍锁定初始目标并触发全部 OnBattleStart(1) 被动开战技能
	var startEvents []*clientpb.SlgBattleEventFrame
	for _, uid := range state.UnitOrder {
		unit := state.Units[uid]
		slgBattleManager.ensureLockTarget(state, unit)
		slgBattleManager.triggerSkills(state, unit, 1, nil, &startEvents)
	}
	slgBattleManager.emitFrame(state, startEvents)
	return &rpcpb.SlgBattleCreateAnswer{Ok: true}, nil
}

/*
功能: HandleReinforceBattleUnit 向进行中的实时战局增援入团新部队并触发其开战被动技能
*/
func (slgBattleManager *SlgBattleManager) HandleReinforceBattleUnit(
	slgBattleActor *battleactor.SlgBattleActor,
	ask *rpcpb.SlgBattleReinforceAsk,
) (*rpcpb.SlgBattleReinforceAnswer, error) {
	// 1. 校验战局未结束并反序列化增援单位，已入团时做幂等跳过
	state := slgBattleActor.State
	if state.Finished {
		return &rpcpb.SlgBattleReinforceAnswer{Ok: false}, nil
	}
	var participant battlemodel.BattleParticipant
	_ = json.Unmarshal(ask.GetParticipantJson(), &participant)
	if _, exists := state.Units[participant.UnitEntityID]; exists {
		return &rpcpb.SlgBattleReinforceAnswer{Ok: true}, nil
	}
	// 2. 初始化增援单位并登记入战局顺序表，锁定敌方目标后触发开战被动技并广播帧
	slgBattleManager.initParticipant(&participant)
	state.Units[participant.UnitEntityID] = &participant
	state.UnitOrder = append(state.UnitOrder, participant.UnitEntityID)
	var events []*clientpb.SlgBattleEventFrame
	slgBattleManager.ensureLockTarget(state, &participant)
	slgBattleManager.triggerSkills(state, &participant, 1, nil, &events)
	if len(events) > 0 {
		slgBattleManager.emitFrame(state, events)
	}
	return &rpcpb.SlgBattleReinforceAnswer{Ok: true}, nil
}

/*
功能: HandleRedirectBattleUnit 处理战中切换锁定敌方目标或风筝拉扯走位坐标指令
*/
func (slgBattleManager *SlgBattleManager) HandleRedirectBattleUnit(
	slgBattleActor *battleactor.SlgBattleActor,
	ask *rpcpb.SlgBattleRedirectAsk,
) (*rpcpb.SlgBattleRedirectAnswer, error) {
	// 1. 校验战局未结束且目标部队处于存活在战状态
	state := slgBattleActor.State
	if state.Finished {
		return &rpcpb.SlgBattleRedirectAnswer{Ok: false}, nil
	}
	unit := state.Units[ask.GetUnitEntityId()]
	if unit == nil || unit.CurrentTroops <= 0 || unit.Retreated {
		return &rpcpb.SlgBattleRedirectAnswer{Ok: false}, nil
	}
	// 2. 按指令切换锁定敌方单位，或设置风筝拉扯目标走位坐标
	if ask.GetTargetTroopId() > 0 {
		if enemy := state.Units[ask.GetTargetTroopId()]; enemy != nil && enemy.Side != unit.Side && enemy.CurrentTroops > 0 {
			unit.LockTargetID = ask.GetTargetTroopId()
			unit.MoveTargetX100 = 0
			unit.MoveTargetY100 = 0
		}
	} else if ask.GetMoveX100() > 0 || ask.GetMoveY100() > 0 {
		unit.MoveTargetX100 = ask.GetMoveX100()
		unit.MoveTargetY100 = ask.GetMoveY100()
	}
	return &rpcpb.SlgBattleRedirectAnswer{Ok: true}, nil
}

/*
功能: HandleRetreatBattleUnit 触发指定部队提前脱战撤军（若被贴身则吃一次追击伤）并检查战局结束
*/
func (slgBattleManager *SlgBattleManager) HandleRetreatBattleUnit(
	slgBattleActor *battleactor.SlgBattleActor,
	ask *rpcpb.SlgBattleRetreatAsk,
) (*rpcpb.SlgBattleRetreatAnswer, error) {
	// 1. 校验战局与参战单位状态
	state := slgBattleActor.State
	if state.Finished {
		return &rpcpb.SlgBattleRetreatAnswer{Ok: false}, nil
	}
	unit := state.Units[ask.GetUnitEntityId()]
	if unit == nil || unit.Retreated {
		return &rpcpb.SlgBattleRetreatAnswer{Ok: false}, nil
	}

	// 2. 近战贴身强撤结算一次追击伤并标记脱战撤军
	var events []*clientpb.SlgBattleEventFrame
	for _, uid := range state.UnitOrder {
		enemy := state.Units[uid]
		if enemy.Side == unit.Side || enemy.CurrentTroops <= 0 || enemy.Retreated {
			continue
		}
		if battleutil.DistX100(enemy.X100, enemy.Y100, unit.X100, unit.Y100) <= effectiveAttackRangeX100(enemy, unit) {
			dmg := slgBattleManager.computeDamage(state, enemy, unit, 80, false, false)
			slgBattleManager.applyDamage(state, enemy, unit, dmg, 1, 0, "追击", &events)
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
	state := slgBattleActor.State
	if state.Finished {
		slgBattleActor.Close()
		return &rpcpb.SlgBattleHalfTickAnswer{Ok: true}, nil
	}
	state.HalfTickCount++
	var events []*clientpb.SlgBattleEventFrame

	// 1. 2Hz（每 500ms）空间追击、走位拉扯与野怪 leashRadius 仇恨拉脱检测
	leashed := slgBattleManager.stepSpatial2Hz(state, &events)
	if leashed {
		slgBattleManager.finishBattle(slgBattleActor, 0, events)
		return &rpcpb.SlgBattleHalfTickAnswer{Ok: true}, nil
	}

	// 2. 1Hz（每 2 次半拍 = 1000ms）权威回合：DOT/HOT -> 普攻/反击 -> 满怒大招/被动 -> 过期 Buff 递减
	if state.HalfTickCount%2 == 0 {
		state.Round++
		slgBattleManager.stepCombatRound1Hz(state, &events)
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
func (slgBattleManager *SlgBattleManager) stepSpatial2Hz(state *battleactor.SlgBattleActorState, events *[]*clientpb.SlgBattleEventFrame) bool {
	for _, uid := range state.UnitOrder {
		// 1. 过滤阵亡、已撤退及不可移动的纯静态建筑，优先执行玩家手动风筝拉扯走位
		u := state.Units[uid]
		if u.CurrentTroops <= 0 || u.Retreated {
			continue
		}
		// 静态城池/据点不移动（野怪可在 leashRadius 内小范围追击）
		if u.IsStaticObj && u.LeashRadiusX100 <= 0 {
			continue
		}

		// 主动拉扯风筝走位优先
		if u.MoveTargetX100 > 0 || u.MoveTargetY100 > 0 {
			step := u.MoveSpeedTiles * 50.0 // 0.5s * 100
			battleutil.MoveToward(&u.X100, &u.Y100, u.MoveTargetX100, u.MoveTargetY100, step)
			if battleutil.DistX100(u.X100, u.Y100, u.MoveTargetX100, u.MoveTargetY100) < 20 {
				u.MoveTargetX100 = 0
				u.MoveTargetY100 = 0
			}
			continue
		}

		// 2. 锁定最近敌方单位并沿边缘射程与最小防重叠间距逼近目标
		target := slgBattleManager.ensureLockTarget(state, u)
		if target == nil {
			continue
		}
		d := battleutil.DistX100(u.X100, u.Y100, target.X100, target.Y100)
		effRange := effectiveAttackRangeX100(u, target)
		minSep := minSeparationX100(u, target)
		desiredDist := effRange
		if desiredDist < minSep {
			desiredDist = minSep
		}
		if d > desiredDist {
			step := u.MoveSpeedTiles * 50.0
			maxStep := d - math.Max(minSep, desiredDist-20.0)
			if maxStep > 0 {
				if step > maxStep {
					step = maxStep
				}
				battleutil.MoveToward(&u.X100, &u.Y100, target.X100, target.Y100, step)
			}
		}

		// 3. 检测野怪是否超出 leashRadius 仇恨半径，超限时归位回满血并触发拉脱结束
		if u.IsStaticObj && u.LeashRadiusX100 > 0 {
			fromHome := battleutil.DistX100(u.X100, u.Y100, u.HomeX100, u.HomeY100)
			if fromHome > float64(u.LeashRadiusX100) {
				u.X100 = u.HomeX100
				u.Y100 = u.HomeY100
				u.CurrentTroops = u.MaxTroops
				*events = append(*events, &clientpb.SlgBattleEventFrame{
					EventType: define.BattleEventRetreatOrReset,
					SourceId:  u.UnitEntityID,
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
func (slgBattleManager *SlgBattleManager) stepCombatRound1Hz(state *battleactor.SlgBattleActorState, events *[]*clientpb.SlgBattleEventFrame) {
	// 1. 回合开始：结算所有单位的 DOT / HOT 及 OnRoundTick(6) 周期技能
	for _, uid := range state.UnitOrder {
		u := state.Units[uid]
		if u.CurrentTroops <= 0 || u.Retreated {
			continue
		}
		for _, b := range u.Buffs {
			if b.RemainRounds <= 0 {
				continue
			}
			if b.BuffType == 2 && b.TickFactor > 0 { // DOT 灼烧/流血
				src := state.Units[b.SourceID]
				if src == nil {
					src = u
				}
				dotDmg := slgBattleManager.computeDamage(state, src, u, b.TickFactor*b.Stacks, false, false)
				slgBattleManager.applyDamage(state, src, u, dotDmg, 7, b.BuffID, "灼烧", events)
			} else if b.BuffType == 3 && b.TickFactor > 0 { // HOT 持续治疗轻伤
				healAmt := slgBattleManager.computeHeal(u, b.TickFactor)
				slgBattleManager.applyHeal(u, healAmt, 0, "再生", events)
			}
		}
		if u.CurrentTroops > 0 {
			slgBattleManager.triggerSkills(state, u, 6, nil, events)
		}
	}

	// 2. 逐单位执行普攻、反击（仅在敌方射程内！远程风筝近战不触发隔空反伤）、满怒主动大招
	for _, uid := range state.UnitOrder {
		u := state.Units[uid]
		if u.CurrentTroops <= 0 || u.Retreated {
			continue
		}
		target := slgBattleManager.ensureLockTarget(state, u)
		if target == nil || target.CurrentTroops <= 0 {
			continue
		}
		d := battleutil.DistX100(u.X100, u.Y100, target.X100, target.Y100)
		if d > effectiveAttackRangeX100(u, target) {
			continue
		}

		stunned := battleutil.HasControlBuff(u, 6)
		disarmed := battleutil.HasControlBuff(u, 5)
		silenced := battleutil.HasControlBuff(u, 4)

		// 2a. 普攻阶段（未被眩晕且未被缴械）
		if !stunned && !disarmed {
			evType := int32(1)
			if u.AttackRangeX100 >= 300 {
				evType = 3 // 远程弹道
			}
			dmg := slgBattleManager.computeDamage(state, u, target, 100, false, true)
			slgBattleManager.applyDamage(state, u, target, dmg, evType, 0, "", events)

			// 普攻回怒（受 rage_gain 属性修正）
			rageGain := int32(math.Round(100.0 * (1.0 + float64(battleutil.EffectiveAttr(u, 14))/10000.0)))
			battleutil.AddRage(u, rageGain)

			// 触发 OnNormalAttack(3) 普攻后被动技
			slgBattleManager.triggerSkills(state, u, 3, target, events)

			// 触发受击方 OnBeHit(4) 及近战射程内反击（核心机制：远程 4.5~5.0 格风筝近战 1.5 格时，绝不触发隔空反击！）
			if target.CurrentTroops > 0 && !target.Retreated {
				battleutil.AddRage(target, 50)
				slgBattleManager.triggerSkills(state, target, 4, u, events)
				if effectiveAttackRangeX100(target, u) >= d && !battleutil.HasControlBuff(target, 6) && !battleutil.HasControlBuff(target, 5) {
					counterDmg := slgBattleManager.computeDamage(state, target, u, 45, false, false)
					slgBattleManager.applyDamage(state, target, u, counterDmg, 2, 0, "反击", events)
				}
			}
		}

		// 2b. 满怒主动大招阶段（怒气 >= 1000 且未被眩晕、未被沉默）
		if u.CurrentTroops > 0 && u.Rage >= 1000 && !stunned && !silenced {
			if slgBattleManager.triggerSkills(state, u, 2, target, events) {
				u.Rage = 0
			}
		}

		// 2c. 残血触发 OnHpBelow(5) 被动技
		if u.CurrentTroops > 0 {
			slgBattleManager.triggerSkills(state, u, 5, target, events)
		}
	}

	// 3. 回合末：全部 Buff 剩余拍数 -1 并清理过期 Buff
	for _, uid := range state.UnitOrder {
		u := state.Units[uid]
		kept := u.Buffs[:0]
		for _, b := range u.Buffs {
			b.RemainRounds--
			if b.RemainRounds > 0 {
				kept = append(kept, b)
			}
		}
		u.Buffs = kept
	}
}

/*
功能: triggerSkills 统一驱动 Skill -> Effect -> Buff 三层配置管线并按触发时机释放技能
*/
func (slgBattleManager *SlgBattleManager) triggerSkills(
	state *battleactor.SlgBattleActorState,
	caster *battlemodel.BattleParticipant,
	timing int32,
	primaryTarget *battlemodel.BattleParticipant,
	events *[]*clientpb.SlgBattleEventFrame,
) bool {
	triggeredAny := false
	for _, skillID := range caster.SkillIDs {
		// 1. 依次校验技能触发时机、兵种专精、冷却回合、血量/周期条件及触发概率
		sCfg := config.Tables().TbSlgSkillConfig.Get(skillID)
		if sCfg == nil || int32(sCfg.TriggerTiming) != timing {
			continue
		}
		// 兵种专精限制校验
		if sCfg.UnitClassLimit > 0 && caster.UnitClass != int32(sCfg.UnitClassLimit) {
			continue
		}
		// CD 校验
		if readyRound, ok := caster.SkillCDMap[skillID]; ok && state.Round < readyRound {
			continue
		}
		// 残血阈值校验（OnHpBelow）
		if timing == 5 && sCfg.TriggerParam > 0 {
			hpPct := int32(float64(caster.CurrentTroops) * 100.0 / math.Max(1, float64(caster.MaxTroops)))
			if hpPct > sCfg.TriggerParam {
				continue
			}
		}
		// 周期触发校验（OnRoundTick）
		if timing == 6 && sCfg.TriggerParam > 0 && (state.Round == 0 || state.Round%sCfg.TriggerParam != 0) {
			continue
		}
		// 概率判定
		if sCfg.ChancePct < 100 && slgBattleManager.randFloat()*100.0 >= float64(sCfg.ChancePct) {
			continue
		}

		// 2. 筛选目标集合、记录冷却与施法次数并依次执行关联原子技能效果
		targets := slgBattleManager.selectTargets(state, caster, sCfg, primaryTarget)
		if len(targets) == 0 {
			continue
		}
		if sCfg.CooldownRounds > 0 {
			caster.SkillCDMap[skillID] = state.Round + sCfg.CooldownRounds
		}
		caster.SkillCasts[sCfg.Name]++
		triggeredAny = true

		effectIDs := battleutil.ParseCSVInt32(sCfg.EffectIds)
		for _, effID := range effectIDs {
			eCfg := config.Tables().TbSlgSkillEffectConfig.Get(effID)
			if eCfg == nil {
				continue
			}
			slgBattleManager.executeEffect(state, caster, sCfg, eCfg, targets, events)
		}
	}
	return triggeredAny
}

/*
功能: selectTargets 根据技能目标类型（单体/自身/敌方或友方范围 AoE）筛选生效目标集合
*/
func (slgBattleManager *SlgBattleManager) selectTargets(
	state *battleactor.SlgBattleActorState,
	caster *battlemodel.BattleParticipant,
	sCfg *xls.SlgSkillConfig,
	primary *battlemodel.BattleParticipant,
) []*battlemodel.BattleParticipant {
	// 1. 确定技能最大作用目标数
	maxT := int(sCfg.MaxTargets)
	if maxT <= 0 {
		maxT = 1
	}
	// 2. 按技能目标类型分支筛选自身、友方范围 AoE、敌方范围 AoE 或当前锁定单体
	switch sCfg.TargetType {
	case xls.ESlgSkillTarget_self:
		return []*battlemodel.BattleParticipant{caster}
	case xls.ESlgSkillTarget_friendly_aoe:
		res := []*battlemodel.BattleParticipant{caster}
		rad := float64(sCfg.AoeRadiusX100)
		if rad <= 0 {
			rad = 350
		}
		for _, uid := range state.UnitOrder {
			if len(res) >= maxT {
				break
			}
			u := state.Units[uid]
			if u.UnitEntityID == caster.UnitEntityID || u.Side != caster.Side || u.CurrentTroops <= 0 || u.Retreated {
				continue
			}
			if battleutil.DistX100(caster.X100, caster.Y100, u.X100, u.Y100) <= rad {
				res = append(res, u)
			}
		}
		return res
	case xls.ESlgSkillTarget_enemy_aoe_circle, xls.ESlgSkillTarget_enemy_aoe_fan:
		anchor := primary
		if anchor == nil {
			anchor = slgBattleManager.ensureLockTarget(state, caster)
		}
		if anchor == nil {
			return nil
		}
		rad := float64(sCfg.AoeRadiusX100)
		if rad <= 0 {
			rad = 350
		}
		res := []*battlemodel.BattleParticipant{anchor}
		for _, uid := range state.UnitOrder {
			if len(res) >= maxT {
				break
			}
			u := state.Units[uid]
			if u.UnitEntityID == anchor.UnitEntityID || u.Side == caster.Side || u.CurrentTroops <= 0 || u.Retreated {
				continue
			}
			if battleutil.DistX100(anchor.X100, anchor.Y100, u.X100, u.Y100) <= rad {
				res = append(res, u)
			}
		}
		return res
	default: // 1: Current Target
		t := primary
		if t == nil {
			t = slgBattleManager.ensureLockTarget(state, caster)
		}
		if t == nil || t.CurrentTroops <= 0 || t.Retreated {
			return nil
		}
		return []*battlemodel.BattleParticipant{t}
	}
}

/*
功能: executeEffect 执行 9 种原子技能效果（直伤、技能伤、真伤、治轻伤、护盾、怒气、挂 Buff、驱散净化、连击）
*/
func (slgBattleManager *SlgBattleManager) executeEffect(
	state *battleactor.SlgBattleActorState,
	caster *battlemodel.BattleParticipant,
	sCfg *xls.SlgSkillConfig,
	eCfg *xls.SlgSkillEffectConfig,
	baseTargets []*battlemodel.BattleParticipant,
	events *[]*clientpb.SlgBattleEventFrame,
) {
	// 1. 解析效果目标覆盖规则（如强制指向施法者自身）
	effectTargets := baseTargets
	if eCfg.TargetOverride == define.SkillEffectTargetOverrideSelf {
		effectTargets = []*battlemodel.BattleParticipant{caster}
	}

	// 2. 遍历有效存活目标，按原子效果类型执行伤害、治疗、护盾、怒气、Buff 或驱散
	for _, target := range effectTargets {
		if target == nil || target.CurrentTroops <= 0 || target.Retreated {
			continue
		}
		switch eCfg.EffectType {
		case xls.ESlgEffectType_direct_damage, xls.ESlgEffectType_skill_damage:
			dmg := slgBattleManager.computeDamage(state, caster, target, eCfg.FactorX100, false, true)
			slgBattleManager.applyDamage(state, caster, target, dmg, define.BattleEventSkillDamage, sCfg.SkillId, sCfg.Name, events)
			if len(*events) > 0 {
				(*events)[len(*events)-1].AoeRadiusX100 = sCfg.AoeRadiusX100
			}
		case xls.ESlgEffectType_true_damage:
			dmg := slgBattleManager.computeDamage(state, caster, target, eCfg.FactorX100, true, false)
			slgBattleManager.applyDamage(state, caster, target, dmg, define.BattleEventSkillDamage, sCfg.SkillId, sCfg.Name+"(真伤)", events)
		case xls.ESlgEffectType_heal_light_wound:
			heal := slgBattleManager.computeHeal(target, eCfg.FactorX100)
			slgBattleManager.applyHeal(target, heal, sCfg.SkillId, sCfg.Name, events)
		case xls.ESlgEffectType_add_shield:
			shield := int32(math.Round(math.Sqrt(math.Max(1, float64(caster.CurrentTroops))) * float64(eCfg.FactorX100) / 10.0))
			if shield < 10 {
				shield = 10
			}
			target.ShieldPool += shield
			*events = append(*events, &clientpb.SlgBattleEventFrame{
				EventType: define.BattleEventShield,
				SourceId:  caster.UnitEntityID,
				TargetId:  target.UnitEntityID,
				SkillId:   sCfg.SkillId,
				Value:     shield,
				Label:     sCfg.Name + "·护盾",
			})
		case xls.ESlgEffectType_modify_rage:
			battleutil.AddRage(target, eCfg.ValueParam)
		case xls.ESlgEffectType_apply_buff:
			slgBattleManager.applyBuff(caster, target, eCfg.BuffId)
		case xls.ESlgEffectType_dispel_buff:
			wantDebuff := eCfg.ValueParam == define.SkillEffectCleanseSelfDebuff
			kept := target.Buffs[:0]
			for _, b := range target.Buffs {
				if b.Dispellable && b.IsDebuff == wantDebuff {
					continue
				}
				kept = append(kept, b)
			}
			target.Buffs = kept
		case xls.ESlgEffectType_extra_attack:
			dmg := slgBattleManager.computeDamage(state, caster, target, eCfg.FactorX100, false, true)
			slgBattleManager.applyDamage(state, caster, target, dmg, define.BattleEventNormalAttack, sCfg.SkillId, "连击", events)
		}
	}
}

/*
功能: applyBuff 按配置的叠层覆盖规则（刷新/叠层/取高/异源共存）为目标挂载 Buff 实例
*/
func (slgBattleManager *SlgBattleManager) applyBuff(caster, target *battlemodel.BattleParticipant, buffID int32) {
	// 1. 读取 Buff 配置并构造待挂载的运行期实例
	bCfg := config.Tables().TbSlgBuffConfig.Get(buffID)
	if bCfg == nil {
		return
	}
	newInst := &battlemodel.ActiveBuffInstance{
		BuffID:       bCfg.BuffId,
		SourceID:     caster.UnitEntityID,
		Stacks:       1,
		RemainRounds: bCfg.DurationRounds,
		IsDebuff:     bCfg.IsDebuff,
		BuffType:     int32(bCfg.BuffType),
		AttrType:     int32(bCfg.AttrType),
		AttrValue:    bCfg.AttrValue,
		TickFactor:   bCfg.TickFactorX100,
		Dispellable:  bCfg.Dispellable,
	}

	// 2. 按叠层覆盖规则处理异源共存、刷新、叠层或取高值替换，未命中同名时直接追加
	if bCfg.StackRule == xls.ESlgBuffStackRule_coexist {
		// 同源刷新，异源共存
		for _, ex := range target.Buffs {
			if ex.BuffID == buffID && ex.SourceID == caster.UnitEntityID {
				ex.RemainRounds = bCfg.DurationRounds
				return
			}
		}
		target.Buffs = append(target.Buffs, newInst)
		return
	}

	for i, ex := range target.Buffs {
		if ex.BuffID != buffID {
			continue
		}
		switch bCfg.StackRule {
		case xls.ESlgBuffStackRule_refresh:
			ex.RemainRounds = bCfg.DurationRounds
			return
		case xls.ESlgBuffStackRule_stack:
			if ex.Stacks < bCfg.MaxStacks {
				ex.Stacks++
			}
			ex.RemainRounds = bCfg.DurationRounds
			return
		case xls.ESlgBuffStackRule_replace_higher:
			if math.Abs(float64(bCfg.AttrValue)) >= math.Abs(float64(ex.AttrValue)) {
				target.Buffs[i] = newInst
			}
			return
		}
	}
	target.Buffs = append(target.Buffs, newInst)
}

/*
功能: computeDamage 按开方非线性公式计算单次攻防伤害（综合兵力开方、克制、夹击增伤与暴击）
*/
func (slgBattleManager *SlgBattleManager) computeDamage(
	state *battleactor.SlgBattleActorState,
	atk, def *battlemodel.BattleParticipant,
	factorX100 int32,
	trueDamage bool,
	allowCrit bool,
) int32 {
	// 1. 提取攻守有效攻防属性与增减伤系数（真伤无视防御）
	atkTroops := math.Max(1, float64(atk.CurrentTroops))
	atkAttr := math.Max(50, float64(battleutil.EffectiveAttr(atk, 1)))
	defAttr := math.Max(100, float64(battleutil.EffectiveAttr(def, 2)))
	if trueDamage {
		defAttr = 100
	}
	skillFactor := float64(factorX100) / 100.0
	dmgUp := float64(battleutil.EffectiveAttr(atk, 12)) / 10000.0
	dmgDown := float64(battleutil.EffectiveAttr(def, 13)) / 10000.0
	dmgMod := math.Max(0.25, 1.0+dmgUp-dmgDown)

	// 2. 计算兵种克制、多队围殴夹击增伤与暴击倍率
	counterMult := 1.0
	if battleutil.IsCounter(atk.UnitClass, def.UnitClass) {
		bonus := atk.CounterBonusPct
		if bonus <= 0 {
			bonus = 15
		}
		counterMult = 1.0 + float64(bonus)/100.0
	}

	// 多队围殴夹击增伤（锁定同一目标的第 2 队起每队 +5%，上限 +25%）
	flankCount := 0
	for _, uid := range state.UnitOrder {
		u := state.Units[uid]
		if u.Side == atk.Side && u.CurrentTroops > 0 && !u.Retreated && u.LockTargetID == def.UnitEntityID {
			flankCount++
		}
	}
	flankBonus := 0.0
	if flankCount > 1 {
		flankBonus = math.Min(0.25, float64(flankCount-1)*0.05)
	}
	flankMult := 1.0 + flankBonus

	critMult := 1.0
	if allowCrit {
		critRate := float64(battleutil.EffectiveAttr(atk, 17)) / 10000.0
		if critRate > 0 && slgBattleManager.randFloat() < critRate {
			critMult = 1.5 + float64(battleutil.EffectiveAttr(atk, 18))/10000.0
		}
	}

	// 3. 合成开方非线性伤害值并做保底 1 点裁剪
	raw := math.Sqrt(atkTroops) * (atkAttr / defAttr) * skillFactor * dmgMod * counterMult * flankMult * critMult * 8.0
	dmg := int32(math.Round(raw))
	if dmg < 1 {
		dmg = 1
	}
	return dmg
}

/*
功能: applyDamage 扣减目标护盾与在战兵力，按战局类型拆分轻伤/重伤/阵亡并追加战斗事件帧
*/
func (slgBattleManager *SlgBattleManager) applyDamage(
	state *battleactor.SlgBattleActorState,
	atk, def *battlemodel.BattleParticipant,
	dmg int32,
	eventType int32,
	skillID int32,
	label string,
	events *[]*clientpb.SlgBattleEventFrame,
) {
	// 1. 校验伤害与目标存活状态，非真伤时优先扣除吸收护盾池并扣减在战兵力
	if dmg <= 0 || def.CurrentTroops <= 0 {
		return
	}
	actual := dmg
	// 真伤无视护盾，其余先扣吸收护盾池
	if !strings.Contains(label, "真伤") && def.ShieldPool > 0 {
		if def.ShieldPool >= actual {
			def.ShieldPool -= actual
			actual = 0
		} else {
			actual -= def.ShieldPool
			def.ShieldPool = 0
		}
	}
	if actual > def.CurrentTroops {
		actual = def.CurrentTroops
	}
	def.CurrentTroops -= actual
	atk.TotalDamage += int64(actual)

	// 2. 按战局类型拆分轻伤/重伤/阵亡三层伤亡归宿并追加战斗事件帧
	lightPct, heavyPct := battleutil.CasualtyRatio(state.BattleKind, def.Side)
	light := int32(math.Round(float64(actual) * lightPct))
	heavy := int32(math.Round(float64(actual) * heavyPct))
	dead := actual - light - heavy
	if dead < 0 {
		dead = 0
	}
	def.LightWounded += light
	def.HeavyWounded += heavy
	def.DeadTroops += dead

	*events = append(*events, &clientpb.SlgBattleEventFrame{
		EventType: eventType,
		SourceId:  atk.UnitEntityID,
		TargetId:  def.UnitEntityID,
		SkillId:   skillID,
		Value:     actual,
		Label:     label,
	})
}

/*
功能: computeHeal 根据当前兵力开方与技能系数计算单次可恢复的轻伤兵力数量
*/
func (slgBattleManager *SlgBattleManager) computeHeal(u *battlemodel.BattleParticipant, factorX100 int32) int32 {
	amt := int32(math.Round(math.Sqrt(math.Max(1, float64(u.CurrentTroops))) * float64(factorX100) / 14.0))
	if amt < 1 {
		amt = 1
	}
	if amt > u.LightWounded {
		amt = u.LightWounded
	}
	return amt
}

/*
功能: applyHeal 将轻伤兵力治疗恢复为在战兵力并记录治疗战斗事件帧
*/
func (slgBattleManager *SlgBattleManager) applyHeal(u *battlemodel.BattleParticipant, heal int32, skillID int32, label string, events *[]*clientpb.SlgBattleEventFrame) {
	// 1. 将轻伤兵力恢复至在战兵力（不超过初始兵力上限）并累计总治疗量
	if heal <= 0 {
		return
	}
	u.LightWounded -= heal
	u.CurrentTroops += heal
	if u.CurrentTroops > u.MaxTroops {
		u.CurrentTroops = u.MaxTroops
	}
	u.TotalHeal += int64(heal)
	// 2. 追加治疗战斗事件帧用于前端表现
	*events = append(*events, &clientpb.SlgBattleEventFrame{
		EventType: define.BattleEventHeal,
		SourceId:  u.UnitEntityID,
		TargetId:  u.UnitEntityID,
		SkillId:   skillID,
		Value:     heal,
		Label:     label,
	})
}

/*
功能: checkFinishAndEmit 判定双方存活状态或回合上限，若结束则进入战毕结算否则广播本拍战斗帧
*/
func (slgBattleManager *SlgBattleManager) checkFinishAndEmit(slgBattleActor *battleactor.SlgBattleActor, events []*clientpb.SlgBattleEventFrame) {
	// 1. 巡检红蓝双方是否仍有未撤退的存活参战部队
	state := slgBattleActor.State
	side1Alive := false
	side2Alive := false
	for _, uid := range state.UnitOrder {
		u := state.Units[uid]
		if u.CurrentTroops > 0 && !u.Retreated {
			if u.Side == 1 {
				side1Alive = true
			} else {
				side2Alive = true
			}
		}
	}
	// 2. 任一方全灭或达到 120 拍上限则判定胜负并进入终结结算，否则广播本拍战斗帧
	if !side1Alive || !side2Alive || state.Round >= 120 {
		var winner int32
		if side1Alive && !side2Alive {
			winner = 1
		} else if side2Alive && !side1Alive {
			winner = 2
		}
		slgBattleManager.finishBattle(slgBattleActor, winner, events)
		return
	}
	slgBattleManager.emitFrame(state, events)
}

/*
功能: finishBattle 完成战局终结结算、投递结构化战报邮件并单向回调 Region 回写伤亡与战利品
*/
func (slgBattleManager *SlgBattleManager) finishBattle(slgBattleActor *battleactor.SlgBattleActor, winnerSide int32, events []*clientpb.SlgBattleEventFrame) {
	// 1. 标记战局结束并广播最后一拍终结帧
	state := slgBattleActor.State
	state.Finished = true
	slgBattleManager.emitFrame(state, events)

	// 2. 统计双方总战损与野怪掉落奖励，并按兵种比例拆解各单位存活/重伤与结构化战报
	var rewardExp int32
	var rewardItemID int32
	var rewardItemCount int64
	reportUnits := make([]worldmodel.SlgBattleReportUnit, 0, len(state.UnitOrder))
	outcomes := make([]BattleUnitOutcome, 0, len(state.UnitOrder))

	var side1Losses, side2Losses int64
	for _, uid := range state.UnitOrder {
		u := state.Units[uid]
		loss := int64(u.HeavyWounded + u.DeadTroops)
		if u.Side == 1 {
			side1Losses += loss
		} else {
			side2Losses += loss
			if u.RewardExp > 0 {
				rewardExp = u.RewardExp
			}
			if u.RewardItemID > 0 {
				rewardItemID = u.RewardItemID
				rewardItemCount = u.RewardItemCount
			}
		}
	}

	for _, uid := range state.UnitOrder {
		u := state.Units[uid]
		// 轻伤战毕回城自愈，归入 survived
		totalSurvived := u.CurrentTroops + u.LightWounded
		if totalSurvived > u.MaxTroops {
			totalSurvived = u.MaxTroops
		}
		survivedMap := battleutil.SplitByRatio(u.InitialUnits, totalSurvived)
		woundedMap := battleutil.SplitByRatio(u.InitialUnits, u.HeavyWounded)

		killsGain := int64(0)
		if u.Side == 1 && side2Losses > 0 {
			killsGain = side2Losses
		} else if u.Side == 2 && side1Losses > 0 {
			killsGain = side1Losses
		}
		expGain := int32(0)
		if winnerSide == u.Side && rewardExp > 0 {
			expGain = rewardExp
		}

		outcomes = append(outcomes, BattleUnitOutcome{
			UnitEntityID:  u.UnitEntityID,
			IsStaticObj:   u.IsStaticObj,
			Side:          u.Side,
			OwnerPlayerID: u.OwnerPlayerID,
			RemainTroops:  u.CurrentTroops,
			LightWounded:  u.LightWounded,
			HeavyWounded:  u.HeavyWounded,
			DeadTroops:    u.DeadTroops,
			SurvivedUnits: survivedMap,
			WoundedUnits:  woundedMap,
			Retreated:     u.Retreated,
			HeroExpGain:   expGain,
			KillsGain:     killsGain,
		})
		reportUnits = append(reportUnits, worldmodel.SlgBattleReportUnit{
			UnitEntityID:  u.UnitEntityID,
			Side:          u.Side,
			OwnerPlayerID: u.OwnerPlayerID,
			Name:          u.Name,
			LeadHeroID:    u.LeadHeroID,
			UnitClass:     u.UnitClass,
			InitialTroops: u.MaxTroops,
			RemainTroops:  u.CurrentTroops,
			LightWounded:  u.LightWounded,
			HeavyWounded:  u.HeavyWounded,
			DeadTroops:    u.DeadTroops,
			TotalDamage:   u.TotalDamage,
			TotalHeal:     u.TotalHeal,
			SkillCasts:    u.SkillCasts,
		})
	}

	report := worldmodel.SlgBattleReport{
		BattleID:   state.BattleID,
		ServerID:   state.ServerID,
		BattleKind: state.BattleKind,
		CenterX:    state.CenterX,
		CenterY:    state.CenterY,
		Rounds:     state.Round,
		WinnerSide: winnerSide,
		Units:      reportUnits,
		Timestamp:  clock.NowMillis(),
	}
	reportBytes, _ := json.Marshal(report)

	// 3. 异步向所有参战玩家邮箱投递结构化战报邮件（center.MailActor 跨服互通）
	sentPlayers := make(map[int64]bool)
	for _, u := range state.Units {
		if u.OwnerPlayerID <= 0 || sentPlayers[u.OwnerPlayerID] {
			continue
		}
		sentPlayers[u.OwnerPlayerID] = true
		resultWord := "平局/脱战"
		if winnerSide == u.Side {
			resultWord = "胜利"
		} else if winnerSide > 0 {
			resultWord = "战败"
		}
		rpc.PostCenter(rpcpb.CenterRpcServiceClient.SendMail, &rpcpb.CenterSendMailAsk{
			ReceiverId:     u.OwnerPlayerID,
			ReceiverServer: state.ServerID,
			Category:       int32(clientpb.MailCategory_MAIL_CATEGORY_BATTLE),
			Title:          fmt.Sprintf("战斗战报（%s · (%d,%d)）", resultWord, state.CenterX, state.CenterY),
			Content:        fmt.Sprintf("在坐标 (%d,%d) 经历 %d 拍激战，战斗结果：%s。", state.CenterX, state.CenterY, state.Round, resultWord),
			ReportJson:     string(reportBytes),
		})
	}

	// 4. 异步单向回调大地图回写战毕结果并关闭当前 SlgBattleActor
	if slgBattleManager.battleMapCallback != nil {
		slgBattleManager.battleMapCallback.PostBattleFinished(BattleFinishResult{
			BattleID:        state.BattleID,
			ServerID:        state.ServerID,
			BattleKind:      state.BattleKind,
			TargetObjID:     state.TargetObjID,
			CenterX:         state.CenterX,
			CenterY:         state.CenterY,
			WinnerSide:      winnerSide,
			Rounds:          state.Round,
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
func (slgBattleManager *SlgBattleManager) emitFrame(state *battleactor.SlgBattleActorState, events []*clientpb.SlgBattleEventFrame) {
	// 1. 校验地图回调可用并汇总所有参战单位的实时兵力、位置、怒气与 Buff 快照
	if slgBattleManager.battleMapCallback == nil {
		return
	}
	unitFrames := make([]*clientpb.SlgBattleUnitFrame, 0, len(state.UnitOrder))
	for _, uid := range state.UnitOrder {
		u := state.Units[uid]
		buffViews := make([]*clientpb.SlgActiveBuffView, 0, len(u.Buffs))
		for _, b := range u.Buffs {
			buffViews = append(buffViews, &clientpb.SlgActiveBuffView{
				BuffId:       b.BuffID,
				Stacks:       b.Stacks,
				RemainRounds: b.RemainRounds,
				IsDebuff:     b.IsDebuff,
			})
		}
		unitFrames = append(unitFrames, &clientpb.SlgBattleUnitFrame{
			UnitEntityId:  u.UnitEntityID,
			Side:          u.Side,
			OwnerPlayerId: u.OwnerPlayerID,
			Name:          u.Name,
			LeadHeroId:    u.LeadHeroID,
			UnitClass:     u.UnitClass,
			X100:          u.X100,
			Y100:          u.Y100,
			CurrentTroops: u.CurrentTroops,
			MaxTroops:     u.MaxTroops,
			ShieldPool:    u.ShieldPool,
			Rage:          u.Rage,
			LockTargetId:  u.LockTargetID,
			Buffs:         buffViews,
		})
	}
	// 2. 通过异步回调将本拍完整战斗帧推送给大地图九宫格订阅者
	slgBattleManager.battleMapCallback.PostBroadcastBattleFrame(&clientpb.SlgBattleFramePush{
		ServerId: state.ServerID,
		BattleId: state.BattleID,
		Round:    state.Round,
		Finished: state.Finished,
		CenterX:  state.CenterX,
		CenterY:  state.CenterY,
		Units:    unitFrames,
		Events:   events,
	})
}

/*
功能: ensureLockTarget 校验当前锁定敌方目标是否有效，失效时自动就近选择存活敌方单位
*/
func (slgBattleManager *SlgBattleManager) ensureLockTarget(state *battleactor.SlgBattleActorState, u *battlemodel.BattleParticipant) *battlemodel.BattleParticipant {
	// 1. 若当前锁定敌方单位仍存活且未撤退则直接复用
	if u.LockTargetID > 0 {
		if t := state.Units[u.LockTargetID]; t != nil && t.Side != u.Side && t.CurrentTroops > 0 && !t.Retreated {
			return t
		}
	}
	// 2. 否则扫描全部存活敌方单位，按空间距离就近重新锁定目标
	var best *battlemodel.BattleParticipant
	bestDist := math.MaxFloat64
	for _, uid := range state.UnitOrder {
		cand := state.Units[uid]
		if cand.Side == u.Side || cand.CurrentTroops <= 0 || cand.Retreated {
			continue
		}
		d := battleutil.DistX100(u.X100, u.Y100, cand.X100, cand.Y100)
		if d < bestDist {
			bestDist = d
			best = cand
		}
	}
	if best != nil {
		u.LockTargetID = best.UnitEntityID
	} else {
		u.LockTargetID = 0
	}
	return best
}
