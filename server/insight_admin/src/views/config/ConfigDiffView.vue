<template>
  <div class="cfg-diff-wrapper">
    <div class="diff-toolbar">
      <div class="diff-titles">
        <span class="title-left">{{ leftTitle }}</span>
        <span class="title-arrow">→</span>
        <span class="title-right">{{ rightTitle }}</span>
      </div>
      <div class="diff-stats">
        <el-tag type="success" size="small" effect="light">+{{ addedCount }} 行</el-tag>
        <el-tag type="danger" size="small" effect="light">-{{ removedCount }} 行</el-tag>
        <el-radio-group v-model="viewMode" size="small">
          <el-radio-button value="side">并排对比</el-radio-button>
          <el-radio-button value="inline">行内对比</el-radio-button>
        </el-radio-group>
      </div>
    </div>

    <div v-if="isIdentical" class="diff-identical">
      两侧配置内容完全一致，无行级差异。
    </div>

    <div v-else-if="viewMode === 'inline'" class="diff-scroll mono-text">
      <div
        v-for="(row, idx) in unifiedRows"
        :key="idx"
        class="diff-line"
        :class="'line-' + row.kind"
      >
        <span class="ln">{{ row.oldLine ?? '' }}</span>
        <span class="ln">{{ row.newLine ?? '' }}</span>
        <span class="sign">{{ row.kind === 'add' ? '+' : row.kind === 'remove' ? '-' : ' ' }}</span>
        <span class="code">{{ row.text }}</span>
      </div>
    </div>

    <div v-else class="diff-side-grid diff-scroll mono-text">
      <div v-for="(row, idx) in sideRows" :key="idx" class="side-pair">
        <div class="side-cell" :class="'line-' + row.leftKind">
          <span class="ln">{{ row.leftLine ?? '' }}</span>
          <span class="sign">{{ row.leftKind === 'remove' ? '-' : ' ' }}</span>
          <span class="code">{{ row.leftText }}</span>
        </div>
        <div class="side-cell" :class="'line-' + row.rightKind">
          <span class="ln">{{ row.rightLine ?? '' }}</span>
          <span class="sign">{{ row.rightKind === 'add' ? '+' : ' ' }}</span>
          <span class="code">{{ row.rightText }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'

interface UnifiedDiffRow {
  kind: 'equal' | 'add' | 'remove'
  oldLine: number | null
  newLine: number | null
  text: string
}

interface SideDiffRow {
  leftKind: 'equal' | 'remove' | 'empty'
  leftLine: number | null
  leftText: string
  rightKind: 'equal' | 'add' | 'empty'
  rightLine: number | null
  rightText: string
}

const props = withDefaults(
  defineProps<{
    oldText: string
    newText: string
    leftTitle?: string
    rightTitle?: string
  }>(),
  {
    leftTitle: '变更前',
    rightTitle: '变更后'
  }
)

const viewMode = ref<'side' | 'inline'>('side')

function splitLines(text: string): string[] {
  if (!text) return []
  return text.replace(/\r\n/g, '\n').split('\n')
}

function computeLineDiff(oldLines: string[], newLines: string[]): UnifiedDiffRow[] {
  const m = oldLines.length
  const n = newLines.length
  // 对于超大文本做线性兜底保护，防止 O(m*n) 内存暴涨
  if (m * n > 250000) {
    const fallback: UnifiedDiffRow[] = []
    const maxLen = Math.max(m, n)
    for (let i = 0; i < maxLen; i++) {
      const a = i < m ? oldLines[i] : undefined
      const b = i < n ? newLines[i] : undefined
      if (a === b && a !== undefined) {
        fallback.push({ kind: 'equal', oldLine: i + 1, newLine: i + 1, text: a })
      } else {
        if (a !== undefined) fallback.push({ kind: 'remove', oldLine: i + 1, newLine: null, text: a })
        if (b !== undefined) fallback.push({ kind: 'add', oldLine: null, newLine: i + 1, text: b })
      }
    }
    return fallback
  }

  const dp: Uint32Array[] = Array.from({ length: m + 1 }, () => new Uint32Array(n + 1))
  for (let i = m - 1; i >= 0; i--) {
    for (let j = n - 1; j >= 0; j--) {
      if (oldLines[i] === newLines[j]) {
        dp[i][j] = dp[i + 1][j + 1] + 1
      } else {
        dp[i][j] = dp[i + 1][j] >= dp[i][j + 1] ? dp[i + 1][j] : dp[i][j + 1]
      }
    }
  }

  const rows: UnifiedDiffRow[] = []
  let i = 0
  let j = 0
  while (i < m && j < n) {
    if (oldLines[i] === newLines[j]) {
      rows.push({ kind: 'equal', oldLine: i + 1, newLine: j + 1, text: oldLines[i] })
      i++
      j++
    } else if (dp[i + 1][j] >= dp[i][j + 1]) {
      rows.push({ kind: 'remove', oldLine: i + 1, newLine: null, text: oldLines[i] })
      i++
    } else {
      rows.push({ kind: 'add', oldLine: null, newLine: j + 1, text: newLines[j] })
      j++
    }
  }
  while (i < m) {
    rows.push({ kind: 'remove', oldLine: i + 1, newLine: null, text: oldLines[i] })
    i++
  }
  while (j < n) {
    rows.push({ kind: 'add', oldLine: null, newLine: j + 1, text: newLines[j] })
    j++
  }
  return rows
}

const unifiedRows = computed(() => computeLineDiff(splitLines(props.oldText), splitLines(props.newText)))

const addedCount = computed(() => unifiedRows.value.filter((r) => r.kind === 'add').length)
const removedCount = computed(() => unifiedRows.value.filter((r) => r.kind === 'remove').length)
const isIdentical = computed(() => addedCount.value === 0 && removedCount.value === 0)

const sideRows = computed<SideDiffRow[]>(() => {
  const result: SideDiffRow[] = []
  const rows = unifiedRows.value
  let idx = 0
  while (idx < rows.length) {
    if (rows[idx].kind === 'equal') {
      result.push({
        leftKind: 'equal',
        leftLine: rows[idx].oldLine,
        leftText: rows[idx].text,
        rightKind: 'equal',
        rightLine: rows[idx].newLine,
        rightText: rows[idx].text
      })
      idx++
      continue
    }
    const removes: UnifiedDiffRow[] = []
    const adds: UnifiedDiffRow[] = []
    while (idx < rows.length && rows[idx].kind !== 'equal') {
      if (rows[idx].kind === 'remove') removes.push(rows[idx])
      else adds.push(rows[idx])
      idx++
    }
    const pairCount = Math.max(removes.length, adds.length)
    for (let k = 0; k < pairCount; k++) {
      const rem = removes[k]
      const add = adds[k]
      result.push({
        leftKind: rem ? 'remove' : 'empty',
        leftLine: rem ? rem.oldLine : null,
        leftText: rem ? rem.text : '',
        rightKind: add ? 'add' : 'empty',
        rightLine: add ? add.newLine : null,
        rightText: add ? add.text : ''
      })
    }
  }
  return result
})
</script>

<style scoped>
.cfg-diff-wrapper {
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  overflow: hidden;
  background: #ffffff;
}

.diff-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 8px 12px;
  background: #f8fafc;
  border-bottom: 1px solid #e2e8f0;
  font-size: 12px;
}

.diff-titles {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
  color: #334155;
}

.title-arrow {
  color: #94a3b8;
}

.diff-stats {
  display: flex;
  align-items: center;
  gap: 8px;
}

.diff-identical {
  padding: 20px;
  text-align: center;
  color: #64748b;
  font-size: 13px;
}

.diff-scroll {
  max-height: 380px;
  overflow: auto;
  font-size: 12px;
  line-height: 1.55;
}

.diff-line {
  display: grid;
  grid-template-columns: 44px 44px 20px 1fr;
  white-space: pre;
}

.side-pair {
  display: grid;
  grid-template-columns: 1fr 1fr;
  border-bottom: 1px solid #f1f5f9;
}

.side-cell {
  display: grid;
  grid-template-columns: 40px 18px 1fr;
  white-space: pre;
  overflow-x: auto;
  border-right: 1px solid #e2e8f0;
}

.side-cell:last-child {
  border-right: none;
}

.ln {
  padding: 0 6px;
  text-align: right;
  color: #94a3b8;
  background: #f8fafc;
  user-select: none;
  border-right: 1px solid #edf2f7;
}

.sign {
  text-align: center;
  user-select: none;
  font-weight: 700;
}

.code {
  padding: 0 8px;
}

.line-add {
  background: #ecfdf5;
  color: #065f46;
}

.line-remove {
  background: #fef2f2;
  color: #991b1b;
}

.line-empty {
  background: #f8fafc;
}
</style>
