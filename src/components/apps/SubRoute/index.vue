<script setup lang="ts">
import { computed, h, onMounted, ref } from 'vue'
import type { DataTableColumns, FormInst, FormRules } from 'naive-ui'
import {
  NAlert, NButton, NCard, NDataTable, NDivider, NFlex, NForm, NFormItem,
  NInput, NInputNumber, NModal, NSelect, NSwitch, NTag, useDialog, useMessage,
} from 'naive-ui'
import DockerImport from './DockerImport.vue'
import AddToDesktop from './AddToDesktop.vue'
import { getList as getSubRouteList, saveList as saveSubRouteList, syncIcons as syncSubRouteIcons } from '@/api/panel/subRoute'
import { addMultiple } from '@/api/panel/itemIcon'
import { useTriggerUpdateItemData } from '@/hooks/useTriggerUpdateItemData'
import { buildGenericSubFilters, buildSubdomainUrl } from '@/utils/cmn/subRoute'
import { t } from '@/locales'

const message = useMessage()
const dialog = useDialog()

const list = ref<SubRoute.Info[]>([])
const loading = ref(false)
const saving = ref(false)
const modalShow = ref(false)
const dockerImportShow = ref(false)
const desktopModalShow = ref(false)
const desktopRoute = ref<SubRoute.Info | null>(null)
const syncing = ref(false)
const formRef = ref<FormInst | null>(null)
const formModel = ref<SubRoute.Info>(createEmptyInfo())

const isEdit = computed(() => formModel.value.id !== '')

const modeOptions = [
  { label: t('subRoute.modePath'), value: 'path' },
  { label: t('subRoute.modeSubdomain'), value: 'subdomain' },
]

const subFilterTypeOptions = [
  { label: 'text/html', value: 'text/html' },
  { label: 'text/css', value: 'text/css' },
  { label: 'application/javascript', value: 'application/javascript' },
  { label: 'text/javascript', value: 'text/javascript' },
  { label: 'application/json', value: 'application/json' },
  { label: 'application/manifest+json', value: 'application/manifest+json' },
  { label: 'image/svg+xml', value: 'image/svg+xml' },
  { label: 'application/xml', value: 'application/xml' },
  { label: 'text/xml', value: 'text/xml' },
  { label: '*', value: '*' },
]

function createEmptyInfo(): SubRoute.Info {
  return {
    id: '',
    name: '',
    mode: 'path',
    path: '',
    host: '',
    target: '',
    stripPrefix: false,
    subFilters: [],
    subFilterTypes: ['text/html'],
    subFilterOnce: false,
    subFilterLastModified: false,
    enabled: true,
    sort: 0,
  }
}

function errorText(fallback: string, error: unknown): string {
  const msg = (error as { msg?: string })?.msg
  return msg ? `${fallback}: ${msg}` : fallback
}

async function refreshList() {
  loading.value = true
  try {
    const { data } = await getSubRouteList<Common.ListResponse<SubRoute.Info[]>>()
    list.value = data.list || []
  }
  catch (error) {
    message.error(errorText(t('subRoute.loadFail'), error))
  }
  finally {
    loading.value = false
  }
}

async function saveWholeList(nextList: SubRoute.Info[], successText: string, failText: string): Promise<boolean> {
  try {
    await saveSubRouteList(nextList)
    message.success(successText)
    await refreshList()
    return true
  }
  catch (error) {
    message.error(errorText(failText, error))
    await refreshList()
    return false
  }
}

async function submitForm() {
  const mode = formModel.value.mode || 'path'
  const subFilters = (formModel.value.subFilters || [])
    .map(filter => ({
      from: filter.from.trim(),
      to: filter.to.trim(),
      ...(filter.caseSensitive ? { caseSensitive: true } : {}),
    }))
    .filter(filter => filter.from !== '')
  const model: SubRoute.Info = {
    ...formModel.value,
    name: formModel.value.name.trim(),
    mode,
    path: formModel.value.path.trim().toLowerCase(),
    host: mode === 'subdomain' ? formModel.value.host.trim().toLowerCase() : '',
    target: formModel.value.target.trim(),
    subFilters,
    subFilterTypes: [...(formModel.value.subFilterTypes || [])],
  }

  const nextList = [...list.value]
  if (model.id) {
    const index = nextList.findIndex(item => item.id === model.id)
    if (index >= 0)
      nextList[index] = model
    else
      nextList.push(model)
  }
  else {
    nextList.push(model)
  }

  saving.value = true
  try {
    const success = await saveWholeList(nextList, t('subRoute.saveSuccess'), t('subRoute.saveFail'))
    if (success)
      modalShow.value = false
  }
  finally {
    saving.value = false
  }
}

function handleSubmit() {
  formRef.value?.validate((errors) => {
    if (!errors)
      submitForm()
  })
}

function handleAdd() {
  const maxSort = list.value.reduce((max, item) => Math.max(max, item.sort), -1)
  formModel.value = { ...createEmptyInfo(), sort: maxSort + 1 }
  modalShow.value = true
}

async function handleDockerImported(payload: { routes: SubRoute.Info[]; cards: Panel.ItemInfo[] }) {
  dockerImportShow.value = false
  if (payload.routes.length === 0)
    return

  saving.value = true
  try {
    await saveSubRouteList([...list.value, ...payload.routes])

    let desktopAdded = false
    if (payload.cards.length > 0) {
      try {
        await addMultiple(payload.cards)
        useTriggerUpdateItemData().triggerUpdate()
        desktopAdded = true
      }
      catch (error) {
        message.error(errorText(t('subRoute.dockerDesktopAddFail'), error))
      }
    }

    message.success(desktopAdded
      ? t('subRoute.dockerImportSuccessDesktop', { count: payload.routes.length })
      : t('subRoute.dockerImportSuccess', { count: payload.routes.length }))
    await refreshList()
  }
  catch (error) {
    message.error(errorText(t('subRoute.saveFail'), error))
    await refreshList()
  }
  finally {
    saving.value = false
  }
}

async function handleSyncIcons() {
  syncing.value = true
  try {
    const { data } = await syncSubRouteIcons<{ count: number }>()
    useTriggerUpdateItemData().triggerUpdate()
    message.success(t('subRoute.syncIconsSuccess', { count: data.count }))
  }
  catch (error) {
    message.error(errorText(t('subRoute.syncIconsFail'), error))
  }
  finally {
    syncing.value = false
  }
}

function handleEdit(row: SubRoute.Info) {
  formModel.value = {
    ...createEmptyInfo(),
    ...row,
    mode: row.mode || 'path',
    host: row.host || '',
    subFilters: (row.subFilters || []).map(filter => ({ ...filter })),
    subFilterTypes: row.subFilterTypes?.length ? [...row.subFilterTypes] : ['text/html'],
  }
  modalShow.value = true
}

function addSubFilter() {
  formModel.value.subFilters.push({ from: '', to: '' })
}

function removeSubFilter(index: number) {
  formModel.value.subFilters.splice(index, 1)
}

function fillGenericSubFilters(includeJs: boolean) {
  const path = formModel.value.path.trim().toLowerCase()
  if (!path) {
    message.warning(t('subRoute.pathRequired'))
    return
  }
  formModel.value.subFilters = buildGenericSubFilters(
    `/app/${path}/`,
    formModel.value.target.trim(),
    includeJs,
  )
  const requiredTypes = includeJs
    ? [
        'text/html',
        'text/css',
        'application/javascript',
        'text/javascript',
        'application/json',
        'application/manifest+json',
        'image/svg+xml',
      ]
    : ['text/html']
  formModel.value.subFilterTypes = Array.from(new Set([
    ...formModel.value.subFilterTypes,
    ...requiredTypes,
  ]))
}

function handleDelete(row: SubRoute.Info) {
  dialog.warning({
    title: t('common.warning'),
    content: t('subRoute.deleteConfirm', { name: row.name }),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      const nextList = list.value.filter(item => item.id !== row.id)
      await saveWholeList(nextList, t('subRoute.deleteSuccess'), t('subRoute.deleteFail'))
    },
  })
}

function subRouteUrl(row: SubRoute.Info) {
  return row.mode === 'subdomain' ? buildSubdomainUrl(row.host) : `/app/${row.path}/`
}

function handleOpen(row: SubRoute.Info) {
  window.open(subRouteUrl(row), '_blank')
}

function handleAddToDesktop(row: SubRoute.Info) {
  desktopRoute.value = row
  desktopModalShow.value = true
}

function rowKey(row: SubRoute.Info) {
  return row.id || row.path
}

const rules: FormRules = {
  name: {
    trigger: ['blur', 'input'],
    validator: (_rule, value: string) => {
      const name = (value || '').trim()
      if (!name)
        return new Error(t('subRoute.nameRequired'))
      if (name.length > 50)
        return new Error(t('subRoute.nameLength'))
      return true
    },
  },
  path: {
    trigger: ['blur', 'input'],
    validator: (_rule, value: string) => {
      const path = (value || '').trim()
      if (!path)
        return new Error(t('subRoute.pathRequired'))
      if (path.length > 32)
        return new Error(t('subRoute.pathLength'))
      if (!/^[a-z0-9][a-z0-9_-]*$/.test(path))
        return new Error(t('subRoute.pathInvalid'))
      if (list.value.some(item => item.path === path && item.id !== formModel.value.id))
        return new Error(t('subRoute.pathExisted'))
      return true
    },
  },
  target: {
    trigger: ['blur', 'input'],
    validator: (_rule, value: string) => {
      const target = (value || '').trim()
      if (!target)
        return new Error(t('subRoute.targetRequired'))
      try {
        const url = new URL(target)
        if (!['http:', 'https:'].includes(url.protocol) || !url.hostname || url.search || url.hash)
          return new Error(t('subRoute.targetInvalid'))
      }
      catch {
        return new Error(t('subRoute.targetInvalid'))
      }
      return true
    },
  },
  host: {
    trigger: ['blur', 'input'],
    validator: (_rule, value: string) => {
      if (formModel.value.mode !== 'subdomain')
        return true
      const host = (value || '').trim().toLowerCase()
      if (!host)
        return new Error(t('subRoute.hostRequired'))
      if (host.includes('://') || host.includes('/') || host.includes(':') || host.includes(' '))
        return new Error(t('subRoute.hostInvalid'))
      if (host === 'localhost' || /^\d+\.\d+\.\d+\.\d+$/.test(host))
        return new Error(t('subRoute.hostInvalid'))
      if (!/^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)*$/.test(host))
        return new Error(t('subRoute.hostInvalid'))
      if (list.value.some(item => item.mode === 'subdomain' && item.host === host && item.id !== formModel.value.id))
        return new Error(t('subRoute.hostExisted'))
      return true
    },
  },
  subFilters: {
    trigger: ['blur', 'input'],
    validator: (_rule, value: SubRoute.SubFilter[]) => {
      if (!value || value.length === 0)
        return true
      if (value.length > 300)
        return new Error(t('subRoute.subFilterRuleLimit'))
      for (const filter of value) {
        if (!filter.from.trim())
          return new Error(t('subRoute.subFilterFromRequired'))
        if (filter.from.length > 2000)
          return new Error(t('subRoute.subFilterFromTooLong'))
      }
      return true
    },
  },
}

const columns: DataTableColumns<SubRoute.Info> = [
  {
    title: t('subRoute.name'),
    key: 'name',
    minWidth: 120,
    ellipsis: { tooltip: true },
  },
  {
    title: t('subRoute.mode'),
    key: 'mode',
    width: 110,
    render(row) {
      const isSubdomain = row.mode === 'subdomain'
      return h(NTag, { type: isSubdomain ? 'info' : 'default', size: 'small', bordered: false }, {
        default: () => isSubdomain ? t('subRoute.modeSubdomain') : t('subRoute.modePath'),
      })
    },
  },
  {
    title: t('subRoute.address'),
    key: 'address',
    minWidth: 200,
    ellipsis: { tooltip: true },
    render(row) {
      return h('span', { class: 'font-mono' }, subRouteUrl(row))
    },
  },
  {
    title: t('subRoute.target'),
    key: 'target',
    minWidth: 240,
    ellipsis: { tooltip: true },
  },
  {
    title: t('subRoute.stripPrefix'),
    key: 'stripPrefix',
    width: 90,
    render(row) {
      if (row.mode === 'subdomain')
        return '-'
      return h(NTag, { type: row.stripPrefix ? 'success' : 'default', size: 'small', bordered: false }, {
        default: () => row.stripPrefix ? t('common.yes') : t('common.no'),
      })
    },
  },
  {
    title: t('subRoute.enabled'),
    key: 'enabled',
    width: 80,
    render(row) {
      return h(NTag, { type: row.enabled ? 'success' : 'error', size: 'small', bordered: false }, {
        default: () => row.enabled ? t('subRoute.enabled') : t('subRoute.disabled'),
      })
    },
  },
  {
    title: t('subRoute.sort'),
    key: 'sort',
    width: 80,
  },
  {
    title: t('common.action'),
    key: 'action',
    width: 320,
    render(row) {
      return h(NFlex, { size: 'small' }, {
        default: () => [
          h(NButton, {
            size: 'tiny',
            tertiary: true,
            type: 'primary',
            onClick: () => handleEdit(row),
          }, { default: () => t('common.edit') }),
          h(NButton, {
            size: 'tiny',
            tertiary: true,
            type: 'error',
            onClick: () => handleDelete(row),
          }, { default: () => t('common.delete') }),
          h(NButton, {
            size: 'tiny',
            tertiary: true,
            type: 'success',
            disabled: !row.enabled,
            onClick: () => handleOpen(row),
          }, { default: () => t('subRoute.open') }),
          h(NButton, {
            size: 'tiny',
            tertiary: true,
            type: 'info',
            disabled: !row.enabled,
            onClick: () => handleAddToDesktop(row),
          }, { default: () => t('subRoute.addToDesktop') }),
        ],
      })
    },
  },
]

onMounted(() => {
  refreshList()
})
</script>

<template>
  <div class="h-full overflow-auto p-2">
    <NCard :title="$t('subRoute.title')" style="border-radius:10px" size="small">
      <NAlert type="warning" :bordered="false">
        <div>{{ $t('subRoute.alertPublic') }}</div>
        <div>{{ $t('subRoute.alertBasePath') }}</div>
        <div>{{ $t('subRoute.alertSubdomain') }}</div>
        <div>{{ $t('subRoute.alertTarget') }}</div>
      </NAlert>

      <div class="my-[10px] flex items-center">
        <NButton type="primary" size="small" @click="handleAdd">
          {{ $t('common.add') }}
        </NButton>
        <NButton class="ml-2" size="small" @click="dockerImportShow = true">
          {{ $t('subRoute.dockerImport') }}
        </NButton>
        <NButton class="ml-2" size="small" :loading="syncing" @click="handleSyncIcons">
          {{ $t('subRoute.syncIcons') }}
        </NButton>
      </div>

      <NDataTable
        :columns="columns"
        :data="list"
        :bordered="false"
        :loading="loading"
        :row-key="rowKey"
        :scroll-x="1250"
      />
    </NCard>

    <NModal
      v-model:show="modalShow"
      preset="card"
      size="small"
      style="width: 760px;max-width: 95vw;border-radius: 1rem;"
      :title="isEdit ? $t('subRoute.editTitle') : $t('subRoute.addTitle')"
    >
      <NForm
        ref="formRef"
        :model="formModel"
        :rules="rules"
        label-placement="left"
        label-width="auto"
        size="small"
        require-mark-placement="right-hanging"
      >
        <NFormItem path="name" :label="$t('subRoute.name')">
          <NInput
            v-model:value="formModel.name"
            type="text"
            :maxlength="50"
            show-count
            :placeholder="$t('subRoute.namePlaceholder')"
          />
        </NFormItem>

        <NFormItem path="mode" :label="$t('subRoute.mode')">
          <NSelect v-model:value="formModel.mode" :options="modeOptions" />
        </NFormItem>

        <NFormItem v-if="formModel.mode === 'subdomain'" path="host" :label="$t('subRoute.host')">
          <NInput
            v-model:value="formModel.host"
            type="text"
            :placeholder="$t('subRoute.hostPlaceholder')"
          />
        </NFormItem>
        <div v-if="formModel.mode === 'subdomain'" class="text-xs text-gray-500 mb-2">
          {{ $t('subRoute.hostHint') }}
        </div>

        <NFormItem path="path" :label="$t('subRoute.path')">
          <NInput
            v-model:value="formModel.path"
            type="text"
            :maxlength="32"
            show-count
            :placeholder="$t('subRoute.pathPlaceholder')"
          >
            <template v-if="formModel.mode === 'path'" #prefix>
              /app/
            </template>
            <template v-if="formModel.mode === 'path'" #suffix>
              /
            </template>
          </NInput>
        </NFormItem>
        <div v-if="formModel.mode === 'subdomain'" class="text-xs text-gray-500 mb-2">
          {{ $t('subRoute.pathIdentifierHint') }}
        </div>

        <NFormItem path="target" :label="$t('subRoute.target')">
          <NInput
            v-model:value="formModel.target"
            type="text"
            :placeholder="$t('subRoute.targetPlaceholder')"
          />
        </NFormItem>

        <NFormItem v-if="formModel.mode === 'path'" path="stripPrefix" :label="$t('subRoute.stripPrefix')">
          <NSwitch v-model:value="formModel.stripPrefix" />
        </NFormItem>

        <NFormItem path="enabled" :label="$t('subRoute.enabled')">
          <NSwitch v-model:value="formModel.enabled" />
        </NFormItem>

        <NFormItem path="sort" :label="$t('subRoute.sort')">
          <NInputNumber v-model:value="formModel.sort" :min="0" :precision="0" style="width: 160px;" />
        </NFormItem>

        <template v-if="formModel.mode === 'path'">
          <NDivider title-placement="left">
            {{ $t('subRoute.subFilter') }}
          </NDivider>

          <NFormItem path="subFilters" :label="$t('subRoute.subFilterRules')">
            <div class="w-full">
              <div v-for="(filter, index) in formModel.subFilters" :key="index" class="flex items-start gap-2 mb-2">
                <NInput
                  v-model:value="filter.from"
                  class="flex-1"
                  size="small"
                  :placeholder="$t('subRoute.subFilterFromPlaceholder')"
                />
                <NInput
                  v-model:value="filter.to"
                  class="flex-1"
                  size="small"
                  :placeholder="$t('subRoute.subFilterToPlaceholder')"
                />
                <NButton quaternary type="error" size="small" @click="removeSubFilter(index)">
                  {{ $t('common.delete') }}
                </NButton>
              </div>
              <NFlex>
                <NButton size="small" @click="addSubFilter">
                  {{ $t('subRoute.subFilterAddRule') }}
                </NButton>
                <NButton size="small" @click="fillGenericSubFilters(true)">
                  {{ $t('subRoute.subFilterFillGeneric') }}
                </NButton>
                <NButton size="small" @click="fillGenericSubFilters(false)">
                  {{ $t('subRoute.subFilterFillSafe') }}
                </NButton>
              </NFlex>
              <div class="text-xs text-gray-500 mt-1">
                {{ $t('subRoute.subFilterHint') }}
              </div>
            </div>
          </NFormItem>

          <NFormItem path="subFilterTypes" :label="$t('subRoute.subFilterTypes')">
            <div class="w-full">
              <NSelect
                v-model:value="formModel.subFilterTypes"
                multiple
                size="small"
                :options="subFilterTypeOptions"
              />
              <div class="text-xs text-gray-500 mt-1">
                {{ $t('subRoute.subFilterTypesHint') }}
              </div>
            </div>
          </NFormItem>

          <NFormItem path="subFilterOnce" :label="$t('subRoute.subFilterOnce')">
            <NSwitch v-model:value="formModel.subFilterOnce" />
          </NFormItem>

          <NFormItem path="subFilterLastModified" :label="$t('subRoute.subFilterLastModified')">
            <NSwitch v-model:value="formModel.subFilterLastModified" />
          </NFormItem>
        </template>
      </NForm>

      <template #footer>
        <NFlex justify="end">
          <NButton size="small" @click="modalShow = false">
            {{ $t('common.cancel') }}
          </NButton>
          <NButton type="success" size="small" :loading="saving" @click="handleSubmit">
            {{ $t('common.save') }}
          </NButton>
        </NFlex>
      </template>
    </NModal>

    <DockerImport
      v-model:visible="dockerImportShow"
      :routes="list"
      @imported="handleDockerImported"
    />

    <AddToDesktop
      v-model:visible="desktopModalShow"
      :route="desktopRoute"
    />
  </div>
</template>
