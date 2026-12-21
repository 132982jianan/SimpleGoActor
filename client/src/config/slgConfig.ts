import { Tables } from './gen/schema';
import tbGlobal from './json/tbglobalconfig.json';
import tbItem from './json/tbitemconfig.json';
import tbBuilding from './json/tbslgbuildingconfig.json';
import tbTech from './json/tbslgtechconfig.json';
import tbUnit from './json/tbslgunitconfig.json';
import tbHero from './json/tbslgheroconfig.json';
import tbSkill from './json/tbslgskillconfig.json';
import tbSkillEffect from './json/tbslgskilleffectconfig.json';
import tbBuff from './json/tbslgbuffconfig.json';
import tbMapObj from './json/tbslgmapobjconfig.json';
import tbKvk from './json/tbslgkvkconfig.json';

const rawJsonMap: Record<string, unknown> = {
  tbglobalconfig: tbGlobal,
  tbitemconfig: tbItem,
  tbslgbuildingconfig: tbBuilding,
  tbslgtechconfig: tbTech,
  tbslgunitconfig: tbUnit,
  tbslgheroconfig: tbHero,
  tbslgskillconfig: tbSkill,
  tbslgskilleffectconfig: tbSkillEffect,
  tbslgbuffconfig: tbBuff,
  tbslgmapobjconfig: tbMapObj,
  tbslgkvkconfig: tbKvk,
};

let cachedTables: Tables | null = null;

export function getSlgTables(): Tables {
  if (!cachedTables) {
    cachedTables = new Tables((file: string) => rawJsonMap[file]);
  }
  return cachedTables;
}

export function getItemName(itemId: number): string {
  const item = getSlgTables().TbItemConfig.get(itemId);
  return item?.name || `道具#${itemId}`;
}

export function getUnitName(unitId: number): string {
  const u = getSlgTables().TbSlgUnitConfig.get(unitId);
  return u?.name || `兵种#${unitId}`;
}

export function getHeroName(heroId: number): string {
  const h = getSlgTables().TbSlgHeroConfig.get(heroId);
  return h?.name || `英雄#${heroId}`;
}

export function getBuildingName(buildingType: number): string {
  const b = getSlgTables().TbSlgBuildingConfig.get(buildingType * 100 + 1);
  return b?.name || `建筑#${buildingType}`;
}

export function getTechName(techId: number): string {
  const t = getSlgTables().TbSlgTechConfig.get(techId);
  return t?.name || `科技#${techId}`;
}

export function getBuffName(buffId: number): string {
  const b = getSlgTables().TbSlgBuffConfig.get(buffId);
  return b?.name || `状态#${buffId}`;
}

export function getSkillName(skillId: number): string {
  const s = getSlgTables().TbSlgSkillConfig.get(skillId);
  return s?.name || `技能#${skillId}`;
}

export const BUILDING_TYPE_NAMES: Record<number, string> = {
  1: '主城大厅',
  2: '农田',
  3: '伐木场',
  4: '采石场',
  5: '金矿场',
  6: '学院',
  7: '步兵营',
  8: '骑兵营',
  9: '弓兵营',
  10: '法师塔',
  11: '医院',
  12: '仓库',
  13: '城墙',
  14: '使馆与战争大厅',
};

export const ATTR_TYPE_NAMES: Record<number, string> = {
  1: '部队攻击',
  2: '部队防御',
  3: '部队生命',
  4: '行军速度',
  5: '建造速度',
  6: '科研速度',
  7: '采集速度',
  8: '医院容量',
  9: '集结容量',
  10: '带兵上限',
};
