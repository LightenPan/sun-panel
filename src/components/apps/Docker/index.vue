<script setup lang="ts">
import { ref } from 'vue'
import { NButton, NButtonGroup } from 'naive-ui'
import DockerManage from '../DockerManage/index.vue'
import DockerMarket from '../DockerMarket/index.vue'
import { t } from '@/locales'

const activeModule = ref<'manage' | 'market'>('manage')
</script>

<template>
  <div class="flex h-full min-h-0 flex-col bg-slate-200 dark:bg-zinc-900">
    <div class="shrink-0 px-2 pt-2">
      <div class="inline-flex rounded-xl border border-slate-200 bg-white p-1 dark:border-zinc-700 dark:bg-zinc-800">
        <NButtonGroup size="small">
          <NButton
            :type="activeModule === 'manage' ? 'primary' : 'default'"
            @click="activeModule = 'manage'"
          >
            {{ t('docker.manageTab') }}
          </NButton>
          <NButton
            :type="activeModule === 'market' ? 'primary' : 'default'"
            @click="activeModule = 'market'"
          >
            {{ t('docker.marketTab') }}
          </NButton>
        </NButtonGroup>
      </div>
    </div>

    <div class="min-h-0 flex-1">
      <KeepAlive>
        <DockerManage v-if="activeModule === 'manage'" />
        <DockerMarket v-else />
      </KeepAlive>
    </div>
  </div>
</template>
