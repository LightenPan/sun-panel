<script setup lang="ts">
import { reactive, ref } from 'vue'
import {
  NAlert, NButton, NCheckbox, NDivider, NFlex, NForm, NFormItem, NInput,
  NInputNumber, NModal, NSelect, useMessage,
} from 'naive-ui'
import { createContainer } from '@/api/docker/container'
import { t } from '@/locales'

const props = defineProps<{
  show: boolean
}>()

const emit = defineEmits<{
  (e: 'update:show', show: boolean): void
  (e: 'created'): void
}>()

const message = useMessage()
const loading = ref(false)

interface PortRow {
  hostPort: number | null
  containerPort: number | null
  protocol: 'tcp' | 'udp'
}

interface VolumeRow {
  hostPath: string
  containerPath: string
  readOnly: boolean
}

interface EnvRow {
  key: string
  value: string
}

const form = reactive({
  name: '',
  image: '',
  networkMode: 'bridge' as 'bridge' | 'host',
  restartPolicy: 'unless-stopped' as 'unless-stopped' | 'always' | 'on-failure' | 'no',
})

const ports = ref<PortRow[]>([])
const volumes = ref<VolumeRow[]>([])
const env = ref<EnvRow[]>([{ key: 'TZ', value: 'Asia/Shanghai' }])

const networkOptions = [
  { label: 'bridge', value: 'bridge' },
  { label: 'host', value: 'host' },
]

const restartPolicyOptions = [
  { label: 'unless-stopped', value: 'unless-stopped' },
  { label: 'always', value: 'always' },
  { label: 'on-failure', value: 'on-failure' },
  { label: 'no', value: 'no' },
]

const protocolOptions = [
  { label: 'tcp', value: 'tcp' },
  { label: 'udp', value: 'udp' },
]

function addPort() {
  ports.value.push({ hostPort: null, containerPort: null, protocol: 'tcp' })
}

function addVolume() {
  volumes.value.push({ hostPath: '', containerPath: '', readOnly: false })
}

function addEnv() {
  env.value.push({ key: '', value: '' })
}

function validate() {
  if (!form.name.trim()) {
    message.warning(t('apps.dockerManage.containerNameRequired'))
    return false
  }
  if (!/^[a-zA-Z0-9][a-zA-Z0-9_.-]*$/.test(form.name.trim())) {
    message.warning(t('apps.dockerManage.containerNameInvalid'))
    return false
  }
  if (!form.image.trim()) {
    message.warning(t('apps.dockerManage.imageRequired'))
    return false
  }

  for (const item of ports.value) {
    if (!item.containerPort && !item.hostPort)
      continue
    if (!item.containerPort || item.containerPort < 1 || item.containerPort > 65535) {
      message.warning(t('apps.dockerManage.portInvalid'))
      return false
    }
    if (item.hostPort && (item.hostPort < 1 || item.hostPort > 65535)) {
      message.warning(t('apps.dockerManage.portInvalid'))
      return false
    }
  }

  for (const item of volumes.value) {
    if (!item.hostPath.trim() || !item.hostPath.startsWith('/') || !item.containerPath.trim() || !item.containerPath.startsWith('/')) {
      message.warning(t('apps.dockerManage.volumePathInvalid'))
      return false
    }
  }

  for (const item of env.value) {
    if (!item.key.trim())
      continue
    if (!/^[A-Za-z_][A-Za-z0-9_]*$/.test(item.key.trim())) {
      message.warning(t('apps.dockerManage.envKeyInvalid'))
      return false
    }
  }

  return true
}

function close() {
  emit('update:show', false)
}

async function submit() {
  if (!validate())
    return

  loading.value = true
  try {
    await createContainer<Docker.Container.CreateResponse>({
      name: form.name.trim(),
      image: form.image.trim(),
      networkMode: form.networkMode,
      restartPolicy: form.restartPolicy,
      ports: ports.value
        .filter(item => item.containerPort)
        .map(item => ({
          hostPort: item.hostPort || undefined,
          containerPort: item.containerPort as number,
          protocol: item.protocol,
        })),
      volumes: volumes.value.map(item => ({
        hostPath: item.hostPath.trim(),
        containerPath: item.containerPath.trim(),
        readOnly: item.readOnly,
      })),
      env: env.value
        .filter(item => item.key.trim())
        .map(item => ({ key: item.key.trim(), value: item.value })),
    })
    message.success(t('apps.dockerManage.createContainerSuccess'))
    emit('created')
    close()
  }
  catch (error) {
    message.error(`${t('apps.dockerManage.createContainerFailed')}: ${(error as { msg?: string })?.msg || t('common.failed')}`)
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
    :title="t('apps.dockerManage.createContainer')"
    style="width: 760px; max-width: 94vw;"
    @update:show="emit('update:show', $event)"
  >
    <NForm label-placement="top">
      <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
        <NFormItem :label="t('apps.dockerManage.containerName')" required>
          <NInput v-model:value="form.name" :placeholder="t('apps.dockerManage.containerName')" />
        </NFormItem>
        <NFormItem :label="t('apps.dockerManage.image')" required>
          <NInput v-model:value="form.image" placeholder="nginx:latest" />
        </NFormItem>
        <NFormItem :label="t('apps.dockerManage.networkMode')">
          <NSelect v-model:value="form.networkMode" :options="networkOptions" />
        </NFormItem>
        <NFormItem :label="t('apps.dockerManage.restartPolicy')">
          <NSelect v-model:value="form.restartPolicy" :options="restartPolicyOptions" />
        </NFormItem>
      </div>

      <NAlert v-if="form.networkMode === 'host'" type="warning" :bordered="false" class="mb-3">
        {{ t('apps.dockerManage.hostNetworkWarning') }}
      </NAlert>

      <NDivider title-placement="left">
        {{ t('apps.dockerManage.ports') }}
      </NDivider>
      <div v-for="(item, index) in ports" :key="`port-${index}`" class="mb-2 flex flex-wrap items-center gap-2">
        <NInputNumber
          v-model:value="item.hostPort"
          :min="1"
          :max="65535"
          :show-button="false"
          :placeholder="t('apps.dockerManage.hostPort')"
          style="width: 150px;"
        />
        <NInputNumber
          v-model:value="item.containerPort"
          :min="1"
          :max="65535"
          :show-button="false"
          :placeholder="t('apps.dockerManage.containerPort')"
          style="width: 150px;"
        />
        <NSelect v-model:value="item.protocol" :options="protocolOptions" style="width: 100px;" />
        <NButton quaternary type="error" size="small" @click="ports.splice(index, 1)">
          {{ t('common.delete') }}
        </NButton>
      </div>
      <NButton size="small" @click="addPort">
        {{ t('dockerMarket.addPort') }}
      </NButton>

      <NDivider title-placement="left">
        {{ t('apps.dockerManage.volumes') }}
      </NDivider>
      <div v-for="(item, index) in volumes" :key="`volume-${index}`" class="mb-2 flex flex-wrap items-center gap-2">
        <NInput v-model:value="item.hostPath" :placeholder="t('dockerMarket.hostPath')" style="width: 240px;" />
        <NInput v-model:value="item.containerPath" :placeholder="t('dockerMarket.containerPath')" style="width: 240px;" />
        <NCheckbox v-model:checked="item.readOnly">
          {{ t('dockerMarket.readOnly') }}
        </NCheckbox>
        <NButton quaternary type="error" size="small" @click="volumes.splice(index, 1)">
          {{ t('common.delete') }}
        </NButton>
      </div>
      <NButton size="small" @click="addVolume">
        {{ t('dockerMarket.addVolume') }}
      </NButton>

      <NDivider title-placement="left">
        {{ t('apps.dockerManage.environment') }}
      </NDivider>
      <div v-for="(item, index) in env" :key="`env-${index}`" class="mb-2 flex flex-wrap items-center gap-2">
        <NInput v-model:value="item.key" :placeholder="t('dockerMarket.envKey')" style="width: 220px;" />
        <NInput v-model:value="item.value" :placeholder="t('dockerMarket.envValue')" style="width: 320px;" />
        <NButton quaternary type="error" size="small" @click="env.splice(index, 1)">
          {{ t('common.delete') }}
        </NButton>
      </div>
      <NButton size="small" @click="addEnv">
        {{ t('dockerMarket.addEnv') }}
      </NButton>
    </NForm>

    <template #footer>
      <NFlex justify="end">
        <NButton :disabled="loading" @click="close">
          {{ t('common.cancel') }}
        </NButton>
        <NButton type="primary" :loading="loading" @click="submit">
          {{ t('apps.dockerManage.createContainer') }}
        </NButton>
      </NFlex>
    </template>
  </NModal>
</template>
