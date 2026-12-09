<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useElementSize } from '@vueuse/core'
import { NLayout, NLayoutContent, NLayoutSider } from 'naive-ui'
import { getAppList } from '../common'
import { EditItem } from '@/views/home/components'
import { useAuthStore } from '@/store'
import { AppLoader, SModal, SvgIcon } from '@/components/common'
import { t } from '@/locales'
import { type SystemApp, systemApps } from '@/utils/cmn/builtInApps'
import { PanelCardType, PanelItemIconTypeEnum, PanelItemOpenMethodEnum } from '@/enums'
import { useTriggerUpdateItemData } from '@/hooks/useTriggerUpdateItemData'

const props = defineProps<{
  visible: boolean
}>()

const emit = defineEmits<{
  (e: 'update:visible', visible: boolean): void
}>()

const componentName = ref('UserInfo')
const collapsed = ref(false)
const isSmallScreen = ref(false)
const contentRef = ref<HTMLElement | null>(null)
const { width: contentWidth } = useElementSize(contentRef)
const defaultTitle = t('appLauncher.title')
const title = ref('')
const height = ref('100%')

const editItemInfoShow = ref(false)
const editItemInfo = ref<Panel.Info | null>({
  icon: {
    itemType: PanelItemIconTypeEnum.url,
    src: '',
  },
  title: '',
  cardType: PanelCardType.BuiltInApp,
  openMethod: PanelItemOpenMethodEnum.currentTab,
  url: '',
})

const apps = ref<SystemApp[]>(systemApps)

const authStore = useAuthStore()

const show = computed({
  get: () => props.visible,
  set: (visible: boolean) => {
    emit('update:visible', visible)
  },
})

function handleClickApp(item: SystemApp) {
  componentName.value = item.componentName
  if (isSmallScreen.value)
    collapsed.value = true
}

function handleClickAppAdd(app: SystemApp) {
  editItemInfo.value = {
    icon: {
      itemType: PanelItemIconTypeEnum.online,
      text: app.icon,
    },
    title: app.name,
    cardType: PanelCardType.BuiltInApp,
    openMethod: PanelItemOpenMethodEnum.currentTab,
    url: '',
    description: t('iconItem.builtinApp'),
    expandParam: {
      systemAppName: app.componentName,
    },
  }
  editItemInfoShow.value = true
}
function handleEditSuccess() {
  useTriggerUpdateItemData().triggerUpdate()
  editItemInfoShow.value = false
}

// function handleMaxMinButton() {
//   height.value = 'calc(100vh - 70px)'
//   maxWidth.value = '100vw'
// }

// 触发更新菜单
watch(() => props.visible, (newValue) => {
  if (newValue) {
    apps.value = getAppList(apps.value, authStore.userInfo?.role || 0)
  }
}, { immediate: true })

watch(contentWidth, (width) => {
  if (width <= 0)
    return

  const nextSmallScreen = width < 600
  if (nextSmallScreen !== isSmallScreen.value) {
    isSmallScreen.value = nextSmallScreen
    collapsed.value = nextSmallScreen
  }
})
</script>

<template>
  <div>
    <SModal
      v-model:show="show"
      style="width: 1000px;height: 600px;max-width: 95vw;max-height: 90vh;border-radius: 1rem;"
      content-style="min-height: 0;overflow: hidden;"
      size="small"
      move
      resizable
    >
      <!-- <template #header-extra>
        <NButton size="small" @click="handleMaxMinButton">
          最大化
        </NButton>
      </template> -->
      <template #header>
        <div class="flex items-center select-none">
          <div
            class="text-3xl cursor-pointer"
            style="color:var(--n-color-target)"
            @click="collapsed = !collapsed"
          >
            <SvgIcon class=" transition-all duration-500" :icon="collapsed ? 'tabler-layout-sidebar-right-collapse-filled' : 'tabler-layout-sidebar-left-collapse-filled'" />
          </div>
          <div class="ml-1" @click="collapsed = !collapsed">
            {{ title === '' ? defaultTitle : title }}
          </div>
        </div>
      </template>
      <div ref="contentRef" class="w-full h-full min-h-0 app-starter-modal-content">
        <NLayout has-sider style="width:100%;height:100%;border-radius:0.75rem;">
          <NLayoutSider
            v-model:collapsed="collapsed"
            collapse-mode="width"
            :collapsed-width="0"
            :width="isSmallScreen ? '100%' : 240"
            style="height: 100%;"
            content-style="overflow: hidden"
          >
            <div class="w-full h-full dark:bg-[#2c2c32]">
              <div
                class="p-[5px] rounded-xl overflow-auto border dark:border-zinc-700 bg-slate-200 dark:bg-zinc-900 "
                :style="{
                  width: isSmallScreen ? '100%' : '220px',
                  minWidth: '200px',
                  height,
                }"
              >
                <div
                  v-for=" (item, index) in apps"
                  :key="index"
                  @click="handleClickApp(item)"
                >
                  <div
                    class="bg-white dark:bg-zinc-800 p-[10px] rounded-lg mb-[5px] font-bold cursor-pointer flex items-center hover:bg-slate-50 focus:bg-slate-50"
                  >
                    <div
                      class="flex items-center justify-center"
                      :style="{ color: componentName === item.componentName ? 'var(--n-color-target)' : '' }"
                    >
                      <div class="text-lg">
                        <SvgIcon :icon="item.icon" />
                      </div>
                      <span class="ml-2">{{ item.name }}</span>
                    </div>
                    <!-- 更多按钮 -->
                    <div
                      v-if="componentName === item.componentName"
                      class="ml-auto flex hover:text-[var(--n-color-target)]"
                      @click="handleClickAppAdd(item)"
                    >
                      <SvgIcon icon="fluent--square-add-16-regular" style="width: 16px;height: 16px;" />
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </NLayoutSider>
          <NLayoutContent :content-style="{ height }">
            <div class="rounded-2xl overflow-auto transition-all duration-500 h-full border dark:border-zinc-700 bg-slate-200 dark:bg-zinc-900 " :class="(isSmallScreen && !collapsed) ? 'opacity-0' : 'opacity-100'">
              <AppLoader :component-name="componentName" class="h-full" />
            </div>
          </NLayoutContent>
        </NLayout>
      </div>
    </SModal>

    <EditItem v-model:visible="editItemInfoShow" :item-info="editItemInfo" is-out-add @done="handleEditSuccess" />
  </div>
</template>

<style scoped>
.text-shadow {
  text-shadow: 0px 0px 5px gray;
}
</style>

<style>
.dark .app-starter-modal-content .n-layout{
    background-color: #2c2c32;
}
</style>
