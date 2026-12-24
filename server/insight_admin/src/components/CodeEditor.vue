<template>
  <div ref="editorHost" class="cm-editor-host"></div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { EditorState, Compartment } from '@codemirror/state'
import { EditorView, keymap } from '@codemirror/view'
import { basicSetup } from 'codemirror'
import { json } from '@codemirror/lang-json'
import { yaml } from '@codemirror/lang-yaml'
import { indentWithTab } from '@codemirror/commands'

const props = withDefaults(
  defineProps<{
    modelValue: string
    language?: 'json' | 'yaml' | 'text'
    readonly?: boolean
  }>(),
  {
    language: 'json',
    readonly: false
  }
)

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
}>()

const editorHost = ref<HTMLElement | null>(null)
let editorView: EditorView | null = null
const languageCompartment = new Compartment()
const readonlyCompartment = new Compartment()

const editorTheme = EditorView.theme({
  '&': {
    height: '100%',
    fontSize: '13px',
    fontFamily: "'Cascadia Code', 'JetBrains Mono', Consolas, monospace"
  },
  '.cm-scroller': {
    overflow: 'auto'
  },
  '.cm-gutters': {
    backgroundColor: '#f8fafc',
    color: '#94a3b8',
    borderRight: '1px solid #e2e8f0'
  }
})

function buildLanguageExtension(mode: 'json' | 'yaml' | 'text') {
  if (mode === 'json') return json()
  if (mode === 'yaml') return yaml()
  return []
}

onMounted(() => {
  if (!editorHost.value) return
  const state = EditorState.create({
    doc: props.modelValue,
    extensions: [
      basicSetup,
      keymap.of([indentWithTab]),
      editorTheme,
      languageCompartment.of(buildLanguageExtension(props.language)),
      readonlyCompartment.of(EditorState.readOnly.of(props.readonly)),
      EditorView.updateListener.of((update) => {
        if (update.docChanged) {
          emit('update:modelValue', update.state.doc.toString())
        }
      })
    ]
  })
  editorView = new EditorView({ state, parent: editorHost.value })
})

watch(
  () => props.modelValue,
  (nextValue) => {
    if (!editorView) return
    const currentValue = editorView.state.doc.toString()
    if (nextValue !== currentValue) {
      editorView.dispatch({
        changes: { from: 0, to: currentValue.length, insert: nextValue }
      })
    }
  }
)

watch(
  () => props.language,
  (nextLang) => {
    if (!editorView) return
    editorView.dispatch({
      effects: languageCompartment.reconfigure(buildLanguageExtension(nextLang))
    })
  }
)

watch(
  () => props.readonly,
  (nextReadonly) => {
    if (!editorView) return
    editorView.dispatch({
      effects: readonlyCompartment.reconfigure(EditorState.readOnly.of(nextReadonly))
    })
  }
)

onBeforeUnmount(() => {
  editorView?.destroy()
  editorView = null
})
</script>

<style scoped>
.cm-editor-host {
  width: 100%;
  height: 100%;
  border: 1px solid #dcdfe6;
  border-radius: 6px;
  overflow: hidden;
  background: #ffffff;
}
</style>
