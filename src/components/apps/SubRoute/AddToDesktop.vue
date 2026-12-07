<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import {
  NAlert, NButton, NFlex, NForm, NFormItem, NInput, NModal, NSelect, NSpin, useMessage,
} from 'naive-ui'
import { getList as getGroupList } from '@/api/panel/itemIconGroup'
import { addMultiple, getListByGroupId } from '@/api/panel/itemIcon'
import { PanelCardType, PanelItemIconTypeEnum, PanelItemOpenMethodEnum } from '@/enums'
import { useTriggerUpdateItemData } from '@/hooks/useTriggerUpdateItemData'
import { defaultItemCardBackgroundColor } from '@/utils/defaultData'
import { buildSubRouteIconUrl, buildSubdomainUrl } from '@/utils/cmn/subRoute'
import { t } from '@/locales'

const props = withDefaults(defineProps<{
  visible: boolean
  route?: SubRoute.Info | null
}>(), {
  route: null,
})

const emit = defineEmits<Emit>()

interface Emit {
  (e: 'update:visible', visible: boolean): void
}

const message = useMessage()

const show = computed({
  get: () => props.visible,
  set: (value: boolean) => emit('update:visible', value),
})

const groups = ref<Panel.ItemGroupInfo[]>([])
const groupsLoading = ref(false)
const groupsError = ref('')
const selectedGroupId = ref<number | null>(null)
const groupItems = ref<Panel.ItemInfo[]>([])
const itemsLoading = ref(false)
const itemsError = ref('')
const title = ref('')
const saving = ref(false)

const groupOptions = computed(() => groups.value.map(group => ({
  label: group.title || group.onlyName || `#${group.id}`,
  value: group.id as number,
})))

const routeUrl = computed(() => {
  if (!props.route)
    return ''
  return props.route.mode === 'subdomain'
    ? buildSubdomainUrl(props.route.host)
    : `/app/${props.route.path}/`
})

const duplicate = computed(() =>
  !!routeUrl.value && groupItems.value.some(item => item.url === routeUrl.value),
)

const canAdd = computed(() =>
  !!props.route
  && !!selectedGroupId.value
  && !!title.value.trim()
  && !duplicate.value
  && !itemsLoading.value
  && !itemsError.value
  && !groupsLoading.value
  && !groupsError.value,
)

function errorText(fallback: string, error: unknown): string {
  const msg = (error as { msg?: string })?.msg
  return msg ? `${fallback}: ${msg}` : fallback
}

async function loadGroups() {
  groupsLoading.value = true
  groupsError.value = ''
  try {
    const { data } = await getGroupList<Common.ListResponse<Panel.ItemGroupInfo[]>>()
    groups.value = data.list || []
    if (groups.value.length === 0) {
      selectedGroupId.value = null
      groupItems.value = []
      return
    }
    if (!groups.value.some(group => group.id === selectedGroupId.value))
      selectedGroupId.value = groups.value[0].id as number
  }
  catch (error) {
    groups.value = []
    selectedGroupId.value = null
    groupItems.value = []
    groupsError.value = errorText(t('subRoute.desktopGroupLoadFail'), error)
  }
  finally {
    groupsLoading.value = false
  }
}

async function loadGroupItems(groupId: number) {
  itemsLoading.value = true
  itemsError.value = ''
  try {
    const { data } = await getListByGroupId<Common.ListResponse<Panel.ItemInfo[]>>(groupId)
    groupItems.value = data.list || []
  }
  catch (error) {
    groupItems.value = []
    itemsError.value = errorText(t('subRoute.desktopGroupLoadFail'), error)
    message.error(itemsError.value)
  }
  finally {
    itemsLoading.value = false
  }
}

function resetAndLoad() {
  title.value = props.route?.name || ''
  groups.value = []
  groupsError.value = ''
  groupItems.value = []
  itemsError.value = ''
  selectedGroupId.value = null
  loadGroups()
}

watch(() => props.visible, (visible) => {
  if (visible)
    resetAndLoad()
}, { immediate: true })

watch(selectedGroupId, (groupId) => {
  if (groupId)
    loadGroupItems(groupId)
  else
    groupItems.value = []
})

function nextUniqueName(base: string, used: Set<string>): string {
  let name = base
  let suffix = 2
  while (used.has(name)) {
    name = `${base}-${suffix}`
    suffix += 1
  }
  used.add(name)
  return name
}

async function handleAdd() {
  if (!props.route || !selectedGroupId.value || !canAdd.value)
    return

  const usedNames = new Set(
    groupItems.value
      .map(item => item.onlyName)
      .filter((name): name is string => !!name),
  )
  const maxSort = groupItems.value.reduce((max, item) => Math.max(max, item.sort ?? 0), -1)
  const card: Panel.ItemInfo = {
    icon: {
      itemType: PanelItemIconTypeEnum.url,
      src: buildSubRouteIconUrl(props.route.path),
    },
    title: title.value.trim().slice(0, 50),
    url: routeUrl.value,
    lanUrl: '',
    description: props.route.target,
    openMethod: PanelItemOpenMethodEnum.newTab,
    cardType: PanelCardType.Normal,
    itemIconGroupId: selectedGroupId.value,
    onlyName: nextUniqueName(props.route.path, usedNames),
    sort: maxSort + 1,
    backgroundColor: defaultItemCardBackgroundColor,
    expandParam: {},
  }

  saving.value = true
  try {
    await addMultiple([card])
    useTriggerUpdateItemData().triggerUpdate()
    message.success(t('subRoute.addToDesktopSuccess', { name: props.route.name }))
    show.value = false
  }
  catch (error) {
    message.error(errorText(t('subRoute.addToDesktopFail'), error))
  }
  finally {
    saving.value = false
  }
}
</script>

<template>
  <NModal
    v-model:show="show"
    preset="card"
    size="small"
    style="width: 520px; max-width: 95vw; border-radius: 1rem;"
    :title="$t('subRoute.addToDesktopTitle')"
  >
    <NAlert v-if="groupsError" type="error" :bordered="false">
      {{ groupsError }}
    </NAlert>
    <NAlert v-else-if="!groupsLoading && groups.length === 0" type="warning" :bordered="false">
      {{ $t('subRoute.desktopNoGroups') }}
    </NAlert>
    <NAlert v-else-if="duplicate" type="warning" :bordered="false">
      {{ $t('subRoute.desktopDuplicate') }}
    </NAlert>
    <NAlert v-else-if="itemsError" type="error" :bordered="false">
      {{ itemsError }}
    </NAlert>
    <NAlert v-else type="info" :bordered="false">
      {{ $t('subRoute.addToDesktopHint') }}
    </NAlert>

    <NForm class="mt-3" label-placement="left" label-width="auto" size="small">
      <NFormItem :label="$t('subRoute.name')">
        <NInput :value="route?.name" disabled />
      </NFormItem>
      <NFormItem :label="$t('subRoute.desktopTitle')">
        <NInput
          v-model:value="title"
          :maxlength="50"
          show-count
          :placeholder="$t('subRoute.desktopTitlePlaceholder')"
        />
      </NFormItem>
      <NFormItem :label="$t('subRoute.desktopGroup')">
        <NSelect
          v-model:value="selectedGroupId"
          :options="groupOptions"
          :loading="groupsLoading"
          :disabled="groups.length === 0"
          :placeholder="$t('subRoute.desktopGroupRequired')"
        />
      </NFormItem>
      <NFormItem :label="$t('subRoute.address')">
        <NInput :value="routeUrl" disabled />
      </NFormItem>
    </NForm>

    <NFlex v-if="itemsLoading" justify="center" class="py-2">
      <NSpin size="small" />
    </NFlex>

    <template #footer>
      <NFlex justify="end">
        <NButton size="small" @click="show = false">
          {{ $t('common.cancel') }}
        </NButton>
        <NButton type="success" size="small" :loading="saving" :disabled="!canAdd" @click="handleAdd">
          {{ $t('subRoute.addToDesktop') }}
        </NButton>
      </NFlex>
    </template>
  </NModal>
</template>
