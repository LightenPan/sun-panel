<script setup lang="ts">
import type { DataTableColumns } from 'naive-ui'
import { computed, h, onMounted, ref } from 'vue'
import {
  NAlert, NButton, NDataTable, NFlex, NInput, NModal, NSpin, NTag, useDialog, useMessage,
} from 'naive-ui'
import { errorMessage } from '../resourceUtils'
import {
  create as createNetwork,
  getList as getNetworkList,
  remove as removeNetwork,
} from '@/api/docker/network'
import { t } from '@/locales'

const message = useMessage()
const dialog = useDialog()
const loading = ref(false)
const creating = ref(false)
const error = ref('')
const networks = ref<DockerResources.NetworkInfo[]>([])
const createVisible = ref(false)
const createForm = ref<DockerResources.NetworkCreateRequest>({
  name: '',
  driver: 'bridge',
  subnet: '',
  gateway: '',
})

function normalizeList(data: DockerResources.NetworkListResponse | DockerResources.NetworkInfo[] | undefined): DockerResources.NetworkInfo[] {
  if (Array.isArray(data))
    return data
  return data?.list || []
}

function connectedCount(network: DockerResources.NetworkInfo): number {
  if (Array.isArray(network.containers))
    return network.containers.length
  if (network.containers && typeof network.containers === 'object')
    return Object.keys(network.containers).length
  return 0
}

function subnetText(network: DockerResources.NetworkInfo): string {
  const items = (network.ipam || []).filter(item => item.subnet || item.gateway)
  if (!items.length)
    return '-'
  return items
    .map(item => [item.subnet, item.gateway ? `GW ${item.gateway}` : ''].filter(Boolean).join(' / '))
    .join(', ')
}

async function loadNetworks() {
  loading.value = true
  error.value = ''
  try {
    const { data } = await getNetworkList<DockerResources.NetworkListResponse | DockerResources.NetworkInfo[]>()
    networks.value = normalizeList(data)
  }
  catch (err) {
    networks.value = []
    error.value = errorMessage(t('dockerNetwork.loadFail'), err)
  }
  finally {
    loading.value = false
  }
}

async function handleCreate() {
  if (!createForm.value.name.trim()) {
    message.warning(t('dockerNetwork.nameRequired'))
    return
  }

  creating.value = true
  try {
    await createNetwork({
      name: createForm.value.name.trim(),
      driver: createForm.value.driver?.trim() || 'bridge',
      subnet: createForm.value.subnet?.trim() || undefined,
      gateway: createForm.value.gateway?.trim() || undefined,
    })
    message.success(t('dockerNetwork.createSuccess'))
    createVisible.value = false
    createForm.value = { name: '', driver: 'bridge', subnet: '', gateway: '' }
    await loadNetworks()
  }
  catch (err) {
    message.error(errorMessage(t('dockerNetwork.createFail'), err))
  }
  finally {
    creating.value = false
  }
}

function handleRemove(row: DockerResources.NetworkInfo) {
  dialog.warning({
    title: t('common.warning'),
    content: t('dockerNetwork.removeConfirm', { name: row.name }),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      try {
        await removeNetwork(row.id)
        message.success(t('dockerNetwork.removeSuccess'))
        await loadNetworks()
      }
      catch (err) {
        message.error(errorMessage(t('dockerNetwork.removeFail'), err))
      }
    },
  })
}

const columns = computed<DataTableColumns<DockerResources.NetworkInfo>>(() => [
  {
    title: t('dockerNetwork.name'),
    key: 'name',
    minWidth: 180,
    render(row) {
      return h('div', [
        h('div', { class: 'font-medium' }, row.name),
        h('div', { class: 'font-mono text-xs text-gray-500' }, row.id.slice(0, 12)),
      ])
    },
  },
  {
    title: t('dockerNetwork.driver'),
    key: 'driver',
    width: 110,
    render(row) {
      return h(NTag, { size: 'small', type: 'info' }, { default: () => row.driver || '-' })
    },
  },
  {
    title: t('dockerNetwork.scope'),
    key: 'scope',
    width: 100,
  },
  {
    title: t('dockerNetwork.subnet'),
    key: 'subnet',
    minWidth: 180,
    render(row) {
      return subnetText(row)
    },
  },
  {
    title: t('dockerNetwork.connectedContainers'),
    key: 'containers',
    width: 130,
    align: 'center',
    render(row) {
      return String(connectedCount(row))
    },
  },
  {
    title: t('dockerNetwork.internal'),
    key: 'internal',
    width: 90,
    align: 'center',
    render(row) {
      return h(NTag, {
        size: 'small',
        type: row.internal ? 'warning' : 'default',
      }, { default: () => row.internal ? t('common.yes') : t('common.no') })
    },
  },
  {
    title: t('common.action'),
    key: 'actions',
    width: 100,
    fixed: 'right',
    align: 'center',
    render(row) {
      return h(NButton, {
        size: 'tiny',
        quaternary: true,
        type: 'error',
        onClick: () => handleRemove(row),
      }, { default: () => t('common.delete') })
    },
  },
])

onMounted(loadNetworks)
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <NFlex justify="space-between" align="center" class="mb-3">
      <div>
        <div class="text-base font-bold">
          {{ t('dockerNetwork.title') }}
        </div>
        <div class="text-xs text-gray-500">
          {{ t('dockerNetwork.subtitle') }}
        </div>
      </div>
      <NFlex :size="8">
        <NButton size="small" :loading="loading" @click="loadNetworks">
          {{ t('common.refresh') }}
        </NButton>
        <NButton size="small" type="primary" @click="createVisible = true">
          {{ t('dockerNetwork.create') }}
        </NButton>
      </NFlex>
    </NFlex>

    <NAlert v-if="error" type="error" :bordered="false" class="mb-3">
      {{ error }}
    </NAlert>

    <NSpin :show="loading" class="min-h-0 flex-1" content-style="height: 100%; min-height: 0;">
      <div class="h-full min-h-[320px]">
        <NDataTable
          class="h-full"
          flex-height
          :bordered="false"
          size="small"
          :columns="columns"
          :data="networks"
          :scroll-x="1000"
          :pagination="false"
        />
      </div>
    </NSpin>

    <NModal
      v-model:show="createVisible"
      preset="card"
      :title="t('dockerNetwork.create')"
      style="width: 480px; max-width: 92vw;"
    >
      <div class="space-y-3">
        <div>
          <div class="mb-1 text-xs text-gray-500">
            {{ t('dockerNetwork.name') }}
          </div>
          <NInput v-model:value="createForm.name" :placeholder="t('dockerNetwork.namePlaceholder')" />
        </div>
        <div>
          <div class="mb-1 text-xs text-gray-500">
            {{ t('dockerNetwork.driver') }}
          </div>
          <NInput v-model:value="createForm.driver" placeholder="bridge" />
        </div>
        <div>
          <div class="mb-1 text-xs text-gray-500">
            {{ t('dockerNetwork.subnet') }}
          </div>
          <NInput v-model:value="createForm.subnet" placeholder="172.20.0.0/16" />
        </div>
        <div>
          <div class="mb-1 text-xs text-gray-500">
            {{ t('dockerNetwork.gateway') }}
          </div>
          <NInput v-model:value="createForm.gateway" placeholder="172.20.0.1" />
        </div>
      </div>

      <template #footer>
        <NFlex justify="end">
          <NButton :disabled="creating" @click="createVisible = false">
            {{ t('common.cancel') }}
          </NButton>
          <NButton type="primary" :loading="creating" @click="handleCreate">
            {{ t('common.save') }}
          </NButton>
        </NFlex>
      </template>
    </NModal>
  </div>
</template>
