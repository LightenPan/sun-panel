<script setup lang="ts">
import { computed, ref } from 'vue'
import type { DropdownOption } from 'naive-ui'
import { NButton, NDropdown, NSwitch } from 'naive-ui'
import { DockerContainerInfoState } from '@/enums/docker'
import { SvgIcon } from '@/components/common'
import { t } from '@/locales'

const props = defineProps<{
  value: Docker.Container.Info
  loading?: boolean
}>()

const emit = defineEmits<{
  (e: 'action', action: Docker.Container.Action): void
  (e: 'detail' | 'logs' | 'terminal' | 'files' | 'recreate' | 'delete' | 'add'): void
}>()

const dropdownShow = ref(false)

const canStart = computed(() => {
  return [
    DockerContainerInfoState.created,
    DockerContainerInfoState.exited,
    DockerContainerInfoState.dead,
  ].includes(props.value.state as DockerContainerInfoState)
})

const canStop = computed(() => props.value.state === DockerContainerInfoState.running)
const canRestart = computed(() => props.value.state === DockerContainerInfoState.running)
const canPause = computed(() => props.value.state === DockerContainerInfoState.running)
const canUnpause = computed(() => props.value.state === DockerContainerInfoState.paused)
const switchEnabled = computed(() => canStart.value || canStop.value)

const switchValue = computed({
  get: () => props.value.state === DockerContainerInfoState.running,
  set: (value: boolean) => {
    emit('action', value ? 'start' : 'stop')
  },
})

const options = computed<DropdownOption[]>(() => {
  const list: DropdownOption[] = [
    { label: t('apps.dockerManage.detail'), key: 'detail' },
    { label: t('apps.dockerManage.logs'), key: 'logs' },
    {
      label: t('apps.dockerManage.terminal'),
      key: 'terminal',
      disabled: props.value.state !== DockerContainerInfoState.running,
    },
    { label: t('apps.dockerManage.files'), key: 'files' },
    { type: 'divider', key: 'divider-primary' },
  ]

  if (canStart.value)
    list.push({ label: t('apps.dockerManage.start'), key: 'start' })
  if (canStop.value)
    list.push({ label: t('apps.dockerManage.stop'), key: 'stop' })
  if (canRestart.value)
    list.push({ label: t('apps.dockerManage.restart'), key: 'restart' })
  if (canPause.value)
    list.push({ label: t('apps.dockerManage.pause'), key: 'pause' })
  if (canUnpause.value)
    list.push({ label: t('apps.dockerManage.unpause'), key: 'unpause' })

  list.push(
    { type: 'divider', key: 'divider-secondary' },
    { label: t('apps.dockerManage.recreate'), key: 'recreate' },
    { label: t('common.addCardToGroup'), key: 'add' },
    { type: 'divider', key: 'divider-danger' },
    { label: t('common.delete'), key: 'delete' },
  )
  return list
})

function handleSelect(key: string | number) {
  dropdownShow.value = false
  if (['start', 'stop', 'restart', 'pause', 'unpause'].includes(String(key))) {
    emit('action', String(key) as Docker.Container.Action)
    return
  }
  if (key === 'detail' || key === 'logs' || key === 'terminal' || key === 'files' || key === 'recreate' || key === 'delete' || key === 'add')
    emit(key)
}
</script>

<template>
  <div class="flex items-center justify-center gap-1">
    <NSwitch
      v-if="switchEnabled"
      v-model:value="switchValue"
      size="small"
      :loading="loading"
    />
    <NDropdown
      v-model:show="dropdownShow"
      trigger="click"
      :options="options"
      placement="bottom-end"
      @select="handleSelect"
    >
      <NButton
        text
        size="small"
        class="row-action-more"
        :disabled="loading"
        :title="t('iconItem.moreOptions')"
      >
        <SvgIcon icon="mingcute-more-1-fill" class="text-lg" />
      </NButton>
    </NDropdown>
  </div>
</template>

<style scoped>
.row-action-more {
  color: var(--n-text-color-3);
}

.row-action-more:hover {
  color: var(--n-color-target);
}
</style>
