<script setup lang="ts">
import { ref, watch } from 'vue'
import { NAlert, NButton, NFlex, NModal, NSwitch, useMessage } from 'naive-ui'
import { recreateContainer } from '@/api/docker/container'
import { t } from '@/locales'

const props = defineProps<{
  show: boolean
  container: Docker.Container.Info | null
}>()

const emit = defineEmits<{
  (e: 'update:show', show: boolean): void
  (e: 'recreated'): void
}>()

const message = useMessage()
const loading = ref(false)
const pullImage = ref(true)

watch(() => props.show, (show) => {
  if (show)
    pullImage.value = true
})

function close() {
  emit('update:show', false)
}

async function submit() {
  if (!props.container)
    return

  loading.value = true
  try {
    await recreateContainer<Docker.Container.CreateResponse>({
      id: props.container.id,
      pullImage: pullImage.value,
    })
    message.success(t('apps.dockerManage.recreateSuccess'))
    emit('recreated')
    close()
  }
  catch (error) {
    message.error(`${t('apps.dockerManage.recreateFailed')}: ${(error as { msg?: string })?.msg || t('common.failed')}`)
  }
  finally {
    loading.value = false
  }
}
</script>

<template>
  <NModal
    :show="props.show"
    preset="card"
    :title="t('apps.dockerManage.recreate')"
    style="width: 520px; max-width: 94vw;"
    @update:show="emit('update:show', $event)"
  >
    <div class="space-y-3">
      <NAlert type="warning" :bordered="false">
        {{ t('apps.dockerManage.recreateWarning', { name: props.container?.name || '-' }) }}
      </NAlert>
      <div class="flex items-center gap-3">
        <NSwitch v-model:value="pullImage" />
        <span class="text-sm">{{ t('apps.dockerManage.pullLatestImage') }}</span>
      </div>
    </div>

    <template #footer>
      <NFlex justify="end">
        <NButton :disabled="loading" @click="close">
          {{ t('common.cancel') }}
        </NButton>
        <NButton type="warning" :loading="loading" @click="submit">
          {{ t('common.confirm') }}
        </NButton>
      </NFlex>
    </template>
  </NModal>
</template>
