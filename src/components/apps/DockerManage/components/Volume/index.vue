<script setup lang="ts">
import type { DataTableColumns } from 'naive-ui'
import { computed, h, onMounted, ref } from 'vue'
import {
  NAlert, NButton, NDataTable, NFlex, NInput, NModal, NSpin, NTag, useDialog, useMessage,
} from 'naive-ui'
import { errorMessage, formatBytes, formatDateTime } from '../resourceUtils'
import {
  create as createVolume,
  getList as getVolumeList,
  prune as pruneVolumes,
  remove as removeVolume,
} from '@/api/docker/volume'
import { t } from '@/locales'

const message = useMessage()
const dialog = useDialog()
const loading = ref(false)
const creating = ref(false)
const pruning = ref(false)
const error = ref('')
const volumes = ref<DockerResources.VolumeInfo[]>([])
const createVisible = ref(false)
const createForm = ref<DockerResources.VolumeCreateRequest>({
  name: '',
  driver: 'local',
})

function normalizeList(data: DockerResources.VolumeListResponse | DockerResources.VolumeInfo[] | undefined): DockerResources.VolumeInfo[] {
  if (Array.isArray(data))
    return data
  return data?.list || []
}

async function loadVolumes() {
  loading.value = true
  error.value = ''
  try {
    const { data } = await getVolumeList<DockerResources.VolumeListResponse | DockerResources.VolumeInfo[]>()
    volumes.value = normalizeList(data)
  }
  catch (err) {
    volumes.value = []
    error.value = errorMessage(t('dockerVolume.loadFail'), err)
  }
  finally {
    loading.value = false
  }
}

async function handleCreate() {
  if (!createForm.value.name.trim()) {
    message.warning(t('dockerVolume.nameRequired'))
    return
  }

  creating.value = true
  try {
    await createVolume({
      name: createForm.value.name.trim(),
      driver: createForm.value.driver?.trim() || 'local',
    })
    message.success(t('dockerVolume.createSuccess'))
    createVisible.value = false
    createForm.value = { name: '', driver: 'local' }
    await loadVolumes()
  }
  catch (err) {
    message.error(errorMessage(t('dockerVolume.createFail'), err))
  }
  finally {
    creating.value = false
  }
}

function handleRemove(row: DockerResources.VolumeInfo) {
  dialog.warning({
    title: t('common.warning'),
    content: t('dockerVolume.removeConfirm', { name: row.name }),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      try {
        await removeVolume(row.name)
        message.success(t('dockerVolume.removeSuccess'))
        await loadVolumes()
      }
      catch (err) {
        message.error(errorMessage(t('dockerVolume.removeFail'), err))
      }
    },
  })
}

function handlePrune() {
  dialog.warning({
    title: t('common.warning'),
    content: t('dockerVolume.pruneConfirm'),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      pruning.value = true
      try {
        await pruneVolumes()
        message.success(t('dockerVolume.pruneSuccess'))
        await loadVolumes()
      }
      catch (err) {
        message.error(errorMessage(t('dockerVolume.pruneFail'), err))
      }
      finally {
        pruning.value = false
      }
    },
  })
}

const columns = computed<DataTableColumns<DockerResources.VolumeInfo>>(() => [
  {
    title: t('dockerVolume.name'),
    key: 'name',
    minWidth: 200,
    render(row) {
      return h('div', [
        h('div', { class: 'font-medium' }, row.name),
        (row.labels && Object.keys(row.labels).length)
          ? h(NTag, { size: 'tiny', class: 'mt-1' }, { default: () => t('dockerVolume.hasLabels') })
          : null,
      ])
    },
  },
  {
    title: t('dockerVolume.driver'),
    key: 'driver',
    width: 110,
    render(row) {
      return h(NTag, { size: 'small', type: 'info' }, { default: () => row.driver || '-' })
    },
  },
  {
    title: t('dockerVolume.mountpoint'),
    key: 'mountpoint',
    minWidth: 260,
    ellipsis: { tooltip: true },
  },
  {
    title: t('dockerVolume.usage'),
    key: 'usage',
    width: 130,
    render(row) {
      if (!row.usageData)
        return '-'
      return `${formatBytes(row.usageData.size)} / ${row.usageData.refCount}`
    },
  },
  {
    title: t('dockerVolume.createdAt'),
    key: 'createdAt',
    width: 170,
    render(row) {
      return formatDateTime(row.createdAt)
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

onMounted(loadVolumes)
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <NFlex justify="space-between" align="center" class="mb-3">
      <div>
        <div class="text-base font-bold">
          {{ t('dockerVolume.title') }}
        </div>
        <div class="text-xs text-gray-500">
          {{ t('dockerVolume.subtitle') }}
        </div>
      </div>
      <NFlex :size="8">
        <NButton size="small" :loading="loading" @click="loadVolumes">
          {{ t('common.refresh') }}
        </NButton>
        <NButton size="small" type="primary" @click="createVisible = true">
          {{ t('dockerVolume.create') }}
        </NButton>
        <NButton size="small" type="warning" :loading="pruning" @click="handlePrune">
          {{ t('dockerVolume.prune') }}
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
          :data="volumes"
          :scroll-x="1000"
          :pagination="false"
        />
      </div>
    </NSpin>

    <NModal
      v-model:show="createVisible"
      preset="card"
      :title="t('dockerVolume.create')"
      style="width: 460px; max-width: 92vw;"
    >
      <div class="space-y-3">
        <div>
          <div class="mb-1 text-xs text-gray-500">
            {{ t('dockerVolume.name') }}
          </div>
          <NInput v-model:value="createForm.name" :placeholder="t('dockerVolume.namePlaceholder')" />
        </div>
        <div>
          <div class="mb-1 text-xs text-gray-500">
            {{ t('dockerVolume.driver') }}
          </div>
          <NInput v-model:value="createForm.driver" placeholder="local" />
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
