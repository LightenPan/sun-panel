<script setup lang="ts">
import type { StyleValue } from 'vue'
import { computed, nextTick, onUnmounted, reactive, useAttrs, watch } from 'vue'
import { NModal } from 'naive-ui'
import startDrag from './Drag'
import startResize from './Resize'

const props = defineProps<{
  title?: string
  show: boolean
  size?: 'medium' | 'small' | 'large' | 'huge' | undefined
  move?: boolean
  resizable?: boolean
}>()

const emit = defineEmits<Emit>()
interface Emit {
  (e: 'update:show', show: boolean): void
//   (e: 'done', item: Panel.Info): void// 创建完成
}

const attrs = useAttrs()
const modalStyle = reactive<Record<string, string>>({})
const bindAttrs = computed(() => {
  const { class: className, style, ...rest } = attrs
  return {
    ...rest,
    class: (className as string) || '',
    style: [(style as StyleValue) || '', modalStyle] as StyleValue,
  }
})

const modalId = `s-model-${getRandomInt(10000, 99999)}`
const modalMoveBarId = `${modalId}-move-bar`

// 更新值父组件传来的值
const showModal = computed({
  get: () => props.show,
  set: (show: boolean) => {
    emit('update:show', show)
  },
})

let cleanupResize: (() => void) | null = null
let resizeHandle: HTMLElement | null = null

function cleanupResizeHandle() {
  cleanupResize?.()
  cleanupResize = null
  resizeHandle?.remove()
  resizeHandle = null
}

function setupResize() {
  cleanupResizeHandle()
  if (!props.resizable)
    return

  const box = document.getElementById(modalId) as HTMLElement | null
  if (!box)
    return

  const rect = box.getBoundingClientRect()
  if (!box.style.width && rect.width > 0) {
    box.style.width = `${rect.width}px`
    modalStyle.width = box.style.width
  }
  if (!box.style.height && rect.height > 0) {
    box.style.height = `${rect.height}px`
    modalStyle.height = box.style.height
  }

  const handle = document.createElement('div')
  handle.className = 's-modal-resize-handle'
  handle.setAttribute('aria-hidden', 'true')
  box.appendChild(handle)
  resizeHandle = handle
  cleanupResize = startResize(handle, box, {
    onResize: (width, height, left, top) => {
      modalStyle.width = `${width}px`
      modalStyle.height = `${height}px`
      modalStyle.left = `${left}px`
      modalStyle.top = `${top}px`
    },
  })
}

watch(() => showModal.value, (v: boolean) => {
  if (v) {
    nextTick(() => {
      if (props.move) {
        const oBox = document.getElementById(modalId)
        const oBar = document.getElementById(modalMoveBarId)
        startDrag(oBar as HTMLElement, oBox as HTMLElement, (left, top) => {
          modalStyle.left = `${left}px`
          modalStyle.top = `${top}px`
        })
      }
      setupResize()
    })
  }
  else {
    cleanupResizeHandle()
  }
}, { immediate: true })

onUnmounted(cleanupResizeHandle)

function getRandomInt(min: number, max: number): number {
  // 确保min小于max
  if (min > max)
    [min, max] = [max, min] // 交换min和max的值

  // 生成随机数并四舍五入到最近的整数
  return Math.floor(Math.random() * (max - min + 1)) + min
}
</script>

<script lang="ts">
export default {
  inheritAttrs: false,
}
</script>

<template>
  <NModal
    :id="modalId"
    v-bind="bindAttrs"
    v-model:show="showModal"
    preset="card"
    :size="size"
  >
    <template #header>
      <div :id="modalMoveBarId" class="w-full" :class="move ? 'cursor-move select-none' : ''">
        {{ title }}
        <slot name="header" />
      </div>
    </template>

    <template #cover>
      <slot name="cover" />
    </template>

    <template #header-extra>
      <slot name="header-extra" />
    </template>

    <template #footer>
      <slot name="footer" />
    </template>

    <template #action>
      <slot name="action" />
    </template>

    <slot />
  </NModal>
</template>

<style>
.s-modal-resize-handle {
  position: absolute;
  right: 4px;
  bottom: 4px;
  z-index: 20;
  width: 14px;
  height: 14px;
  border-right: 2px solid rgba(128, 128, 128, 0.55);
  border-bottom: 2px solid rgba(128, 128, 128, 0.55);
  border-radius: 0 0 3px 0;
  cursor: nwse-resize;
  touch-action: none;
}
</style>
