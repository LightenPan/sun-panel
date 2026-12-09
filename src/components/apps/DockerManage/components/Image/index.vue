<script setup lang="ts">
import type { DataTableColumns } from 'naive-ui'
import { computed, h, onMounted, ref } from 'vue'
import {
  NAlert, NButton, NDataTable, NFlex, NInput, NModal, NSpin, NTag,
  useDialog, useMessage,
} from 'naive-ui'
import { errorMessage, formatBytes, formatUnixTime } from '../resourceUtils'
import {
  checkUpdate as checkImageUpdate,
  getList as getImageList,
  prune as pruneImages,
  pull as pullImage,
  remove as removeImage,
} from '@/api/docker/image'
import { login as registryLogin } from '@/api/docker/registry'
import { t } from '@/locales'

const message = useMessage()
const dialog = useDialog()
const loading = ref(false)
const pulling = ref(false)
const pruning = ref(false)
const checkingId = ref('')
const error = ref('')
const images = ref<DockerResources.ImageInfo[]>([])
const pullReference = ref('')

const registryVisible = ref(false)
const registryLoading = ref(false)
const registryForm = ref<DockerResources.RegistryLoginRequest>({
  server: '',
  username: '',
  password: '',
})

function shortId(id: string): string {
  return id.replace(/^sha256:/, '').slice(0, 12)
}

function normalizeList(data: DockerResources.ImageListResponse | DockerResources.ImageInfo[] | undefined): DockerResources.ImageInfo[] {
  if (Array.isArray(data))
    return data
  return data?.list || []
}

async function loadImages() {
  loading.value = true
  error.value = ''
  try {
    const { data } = await getImageList<DockerResources.ImageListResponse | DockerResources.ImageInfo[]>()
    images.value = normalizeList(data)
  }
  catch (err) {
    images.value = []
    error.value = errorMessage(t('dockerImage.loadFail'), err)
  }
  finally {
    loading.value = false
  }
}

async function handlePull() {
  const reference = pullReference.value.trim()
  if (!reference) {
    message.warning(t('dockerImage.referenceRequired'))
    return
  }

  pulling.value = true
  try {
    await pullImage(reference)
    message.success(t('dockerImage.pullSuccess'))
    pullReference.value = ''
    await loadImages()
  }
  catch (err) {
    message.error(errorMessage(t('dockerImage.pullFail'), err))
  }
  finally {
    pulling.value = false
  }
}

async function handleCheckUpdate(row: DockerResources.ImageInfo) {
  const reference = row.repoTags?.[0] || row.repoDigests?.[0]
  if (!reference) {
    message.warning(t('dockerImage.referenceMissing'))
    return
  }

  checkingId.value = row.id
  try {
    const { data } = await checkImageUpdate<DockerResources.ImageUpdateCheck>(reference)
    if (data.updateAvailable)
      message.warning(`${t('dockerImage.updateAvailable')}${data.remoteDigest ? `: ${data.remoteDigest.slice(0, 20)}` : ''}`)
    else
      message.success(t('dockerImage.upToDate'))
  }
  catch (err) {
    message.error(errorMessage(t('dockerImage.checkFail'), err))
  }
  finally {
    checkingId.value = ''
  }
}

function handleRemove(row: DockerResources.ImageInfo) {
  const label = row.repoTags?.[0] || shortId(row.id)
  dialog.warning({
    title: t('common.warning'),
    content: t('dockerImage.removeConfirm', { name: label }),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      try {
        await removeImage(row.id)
        message.success(t('dockerImage.removeSuccess'))
        await loadImages()
      }
      catch (err) {
        message.error(errorMessage(t('dockerImage.removeFail'), err))
      }
    },
  })
}

function handlePrune() {
  dialog.warning({
    title: t('common.warning'),
    content: t('dockerImage.pruneConfirm'),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      pruning.value = true
      try {
        await pruneImages()
        message.success(t('dockerImage.pruneSuccess'))
        await loadImages()
      }
      catch (err) {
        message.error(errorMessage(t('dockerImage.pruneFail'), err))
      }
      finally {
        pruning.value = false
      }
    },
  })
}

async function handleRegistryLogin() {
  if (!registryForm.value.server.trim() || !registryForm.value.username.trim() || !registryForm.value.password) {
    message.warning(t('dockerImage.registryRequired'))
    return
  }

  registryLoading.value = true
  try {
    await registryLogin(
      registryForm.value.server.trim(),
      registryForm.value.username.trim(),
      registryForm.value.password,
    )
    message.success(t('dockerImage.loginSuccess'))
    registryVisible.value = false
    registryForm.value.password = ''
  }
  catch (err) {
    message.error(errorMessage(t('dockerImage.loginFail'), err))
  }
  finally {
    registryLoading.value = false
  }
}

const columns = computed<DataTableColumns<DockerResources.ImageInfo>>(() => [
  {
    title: t('dockerImage.tags'),
    key: 'tags',
    minWidth: 220,
    render(row) {
      const tags = row.repoTags || []
      if (!tags.length)
        return h(NTag, { size: 'small' }, { default: () => t('dockerImage.untagged') })
      return h(NFlex, { size: 4, wrap: true }, {
        default: () => tags.map(tag => h(NTag, { size: 'small', type: 'info' }, { default: () => tag })),
      })
    },
  },
  {
    title: t('dockerImage.id'),
    key: 'id',
    width: 140,
    render(row) {
      return h('span', { class: 'font-mono text-xs', title: row.id }, shortId(row.id))
    },
  },
  {
    title: t('dockerImage.size'),
    key: 'size',
    width: 100,
    sorter: 'default',
    render(row) {
      return formatBytes(row.size)
    },
  },
  {
    title: t('dockerImage.created'),
    key: 'created',
    width: 170,
    sorter: 'default',
    render(row) {
      return formatUnixTime(row.created)
    },
  },
  {
    title: t('dockerImage.usedBy'),
    key: 'containers',
    width: 100,
    align: 'center',
    sorter: 'default',
    render(row) {
      return String(row.containers || 0)
    },
  },
  {
    title: t('common.action'),
    key: 'actions',
    width: 180,
    fixed: 'right',
    render(row) {
      return h(NFlex, { size: 4, justify: 'end' }, {
        default: () => [
          h(NButton, {
            size: 'tiny',
            loading: checkingId.value === row.id,
            onClick: () => handleCheckUpdate(row),
          }, { default: () => t('dockerImage.checkUpdate') }),
          h(NButton, {
            size: 'tiny',
            quaternary: true,
            type: 'error',
            onClick: () => handleRemove(row),
          }, { default: () => t('common.delete') }),
        ],
      })
    },
  },
])

onMounted(loadImages)
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <NFlex justify="space-between" align="center" wrap class="mb-3">
      <NFlex align="center" :size="8">
        <NInput
          v-model:value="pullReference"
          size="small"
          clearable
          style="width: 280px; max-width: 100%;"
          :placeholder="t('dockerImage.pullPlaceholder')"
          @keyup.enter="handlePull"
        />
        <NButton size="small" type="primary" :loading="pulling" @click="handlePull">
          {{ t('dockerImage.pull') }}
        </NButton>
        <NButton size="small" :loading="loading" @click="loadImages">
          {{ t('common.refresh') }}
        </NButton>
      </NFlex>
      <NFlex :size="8">
        <NButton size="small" @click="registryVisible = true">
          {{ t('dockerImage.login') }}
        </NButton>
        <NButton size="small" type="warning" :loading="pruning" @click="handlePrune">
          {{ t('dockerImage.prune') }}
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
          :data="images"
          :scroll-x="1000"
          :pagination="false"
        />
      </div>
    </NSpin>

    <NModal
      v-model:show="registryVisible"
      preset="card"
      :title="t('dockerImage.loginTitle')"
      style="width: 460px; max-width: 92vw;"
    >
      <div class="space-y-3">
        <NAlert type="info" :bordered="false">
          {{ t('dockerImage.loginHint') }}
        </NAlert>
        <div>
          <div class="mb-1 text-xs text-gray-500">
            {{ t('dockerImage.server') }}
          </div>
          <NInput v-model:value="registryForm.server" placeholder="registry.example.com" />
        </div>
        <div>
          <div class="mb-1 text-xs text-gray-500">
            {{ t('common.username') }}
          </div>
          <NInput v-model:value="registryForm.username" />
        </div>
        <div>
          <div class="mb-1 text-xs text-gray-500">
            {{ t('common.password') }}
          </div>
          <NInput v-model:value="registryForm.password" type="password" show-password-on="click" />
        </div>
      </div>

      <template #footer>
        <NFlex justify="end">
          <NButton :disabled="registryLoading" @click="registryVisible = false">
            {{ t('common.cancel') }}
          </NButton>
          <NButton type="primary" :loading="registryLoading" @click="handleRegistryLogin">
            {{ t('dockerImage.login') }}
          </NButton>
        </NFlex>
      </template>
    </NModal>
  </div>
</template>
