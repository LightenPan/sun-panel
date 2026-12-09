<script setup lang="ts">
import { computed } from 'vue'
import { NEllipsis, NTag } from 'naive-ui'
import { t } from '@/locales'

const props = defineProps<{
  value: Docker.Container.Info
}>()

const healthType = computed<'success' | 'warning' | 'error' | 'default'>(() => {
  if (props.value.health === 'healthy')
    return 'success'
  if (props.value.health === 'unhealthy')
    return 'error'
  if (props.value.health === 'starting')
    return 'warning'
  return 'default'
})

const healthText = computed(() => {
  if (!props.value.health)
    return ''
  const textMap: Record<string, string> = {
    healthy: t('apps.dockerManage.healthHealthy'),
    unhealthy: t('apps.dockerManage.healthUnhealthy'),
    starting: t('apps.dockerManage.healthStarting'),
    none: t('apps.dockerManage.healthNone'),
  }
  return textMap[props.value.health] || props.value.health
})
</script>

<template>
  <NEllipsis :line-clamp="2">
    <div class="flex flex-wrap items-center gap-1">
      <span class="font-medium">{{ value.name }}</span>
      <NTag
        v-if="value.composeProject"
        size="tiny"
        :bordered="false"
        type="info"
      >
        {{ value.composeProject }}{{ value.composeService ? ` / ${value.composeService}` : '' }}
      </NTag>
      <NTag v-if="healthText" size="tiny" :bordered="false" :type="healthType">
        {{ healthText }}
      </NTag>
    </div>
    <div class="text-xs text-slate-400">
      {{ value.image }}
    </div>
  </NEllipsis>
</template>
