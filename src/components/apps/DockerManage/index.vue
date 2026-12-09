<script setup lang="ts">
import { nextTick, reactive, ref, watch } from 'vue'
import { NCard, NTab, NTabs } from 'naive-ui'
import Container from './components/Container/index.vue'
import Overview from './components/Overview/index.vue'
import ImageManage from './components/Image/index.vue'
import NetworkManage from './components/Network/index.vue'
import VolumeManage from './components/Volume/index.vue'
import ComposeManage from './components/Compose/index.vue'
import Events from './components/Events/index.vue'
import { t } from '@/locales'

type ManageTab = 'overview' | 'containers' | 'images' | 'networks' | 'volumes' | 'compose' | 'events'

const activeTab = ref<ManageTab>('overview')
const containerRef = ref<{ openDetailById?: (id: string) => void } | null>(null)
const visited = reactive<Record<ManageTab, boolean>>({
  overview: true,
  containers: false,
  images: false,
  networks: false,
  volumes: false,
  compose: false,
  events: false,
})

watch(activeTab, (tab) => {
  visited[tab] = true
}, { immediate: true })

function handleOpenContainerFromCompose(id: string) {
  visited.containers = true
  activeTab.value = 'containers'
  nextTick(() => {
    containerRef.value?.openDetailById?.(id)
  })
}
</script>

<template>
  <div class="h-full min-h-0 p-2">
    <NCard
      class="h-full"
      size="small"
      :content-style="{ minHeight: '0', display: 'flex', flexDirection: 'column' }"
    >
      <NTabs
        v-model:value="activeTab"
        type="line"
        size="small"
        class="shrink-0"
      >
        <NTab name="overview" :tab="t('docker.manageTabs.overview')" />
        <NTab name="containers" :tab="t('docker.manageTabs.containers')" />
        <NTab name="images" :tab="t('docker.manageTabs.images')" />
        <NTab name="networks" :tab="t('docker.manageTabs.networks')" />
        <NTab name="volumes" :tab="t('docker.manageTabs.volumes')" />
        <NTab name="compose" :tab="t('docker.manageTabs.compose')" />
        <NTab name="events" :tab="t('docker.manageTabs.events')" />
      </NTabs>

      <div class="min-h-0 flex-1 pt-2">
        <Overview
          v-if="visited.overview"
          v-show="activeTab === 'overview'"
          class="h-full"
        />
        <Container
          v-if="visited.containers"
          v-show="activeTab === 'containers'"
          ref="containerRef"
          class="h-full"
        />
        <ImageManage
          v-if="visited.images"
          v-show="activeTab === 'images'"
          class="h-full"
        />
        <NetworkManage
          v-if="visited.networks"
          v-show="activeTab === 'networks'"
          class="h-full"
        />
        <VolumeManage
          v-if="visited.volumes"
          v-show="activeTab === 'volumes'"
          class="h-full"
        />
        <ComposeManage
          v-if="visited.compose"
          v-show="activeTab === 'compose'"
          class="h-full"
          @open-container="handleOpenContainerFromCompose"
        />
        <Events
          v-if="visited.events"
          v-show="activeTab === 'events'"
          class="h-full"
          :active="activeTab === 'events'"
        />
      </div>
    </NCard>
  </div>
</template>
