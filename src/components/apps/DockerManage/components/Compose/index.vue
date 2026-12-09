<script setup lang="ts">
import { onMounted, ref } from 'vue'
import {
  NAlert, NButton, NEmpty, NFlex, NSpin, NTag, useMessage,
} from 'naive-ui'
import { errorMessage } from '../resourceUtils'
import ComposeLogs from './ComposeLogs.vue'
import { action as composeAction, getList as getComposeList } from '@/api/docker/compose'
import { t } from '@/locales'

const emit = defineEmits<{
  (e: 'open-container', id: string): void
}>()

const message = useMessage()
const loading = ref(false)
const error = ref('')
const projects = ref<DockerResources.ComposeProject[]>([])
const actionLoading = ref('')
const logsVisible = ref(false)
const logsProjectName = ref('')

function stateType(state: string): 'default' | 'success' | 'warning' | 'error' | 'info' {
  switch (state) {
    case 'running':
      return 'success'
    case 'paused':
    case 'restarting':
      return 'warning'
    case 'dead':
      return 'error'
    case 'created':
      return 'info'
    default:
      return 'default'
  }
}

async function loadProjects() {
  loading.value = true
  error.value = ''
  try {
    const { data } = await getComposeList<DockerResources.ComposeListResponse>()
    projects.value = data?.list || []
  }
  catch (err) {
    projects.value = []
    error.value = errorMessage(t('dockerCompose.loadFail'), err)
  }
  finally {
    loading.value = false
  }
}

async function handleAction(project: DockerResources.ComposeProject, action: DockerResources.ComposeAction) {
  actionLoading.value = `${project.name}:${action}`
  try {
    const { data } = await composeAction<DockerResources.ComposeActionResponse>(project.name, action)
    const failed = (data?.results || []).filter(item => !item.success)
    if (failed.length) {
      message.warning(t('dockerCompose.actionPartialFail', {
        count: failed.length,
        total: data?.results?.length || 0,
      }))
    }
    else {
      message.success(t('dockerCompose.actionSuccess'))
    }
    await loadProjects()
  }
  catch (err) {
    message.error(errorMessage(t('dockerCompose.actionFail'), err))
  }
  finally {
    actionLoading.value = ''
  }
}

function openLogs(project: DockerResources.ComposeProject) {
  logsProjectName.value = project.name
  logsVisible.value = true
}

onMounted(loadProjects)
</script>

<template>
  <div class="h-full min-h-0 overflow-auto">
    <NFlex justify="space-between" align="center" class="mb-3">
      <div>
        <div class="text-base font-bold">
          {{ t('dockerCompose.title') }}
        </div>
        <div class="text-xs text-gray-500">
          {{ t('dockerCompose.subtitle') }}
        </div>
      </div>
      <NButton size="small" :loading="loading" @click="loadProjects">
        {{ t('common.refresh') }}
      </NButton>
    </NFlex>

    <NAlert v-if="error" type="error" :bordered="false" class="mb-3">
      {{ error }}
    </NAlert>

    <NSpin :show="loading">
      <NEmpty v-if="!projects.length" :description="t('dockerCompose.empty')" class="py-12" />

      <div v-else class="space-y-3">
        <div
          v-for="project in projects"
          :key="project.name"
          class="rounded-xl border border-slate-200 p-4 dark:border-zinc-700"
        >
          <NFlex justify="space-between" align="start" wrap>
            <div class="min-w-0">
              <div class="flex items-center gap-2">
                <span class="text-base font-bold">{{ project.name }}</span>
                <NTag size="small" type="info">
                  {{ project.services.length }} {{ t('dockerCompose.services') }}
                </NTag>
              </div>
              <div class="mt-1 break-all text-xs text-gray-500">
                {{ project.workingDir || '-' }}
              </div>
              <div
                v-if="project.configFiles?.length"
                class="mt-1 break-all text-xs text-gray-400"
              >
                {{ project.configFiles.join(', ') }}
              </div>
            </div>
            <NFlex :size="6">
              <NButton
                size="tiny"
                type="success"
                :loading="actionLoading === `${project.name}:start`"
                @click="handleAction(project, 'start')"
              >
                {{ t('dockerCompose.start') }}
              </NButton>
              <NButton
                size="tiny"
                :loading="actionLoading === `${project.name}:stop`"
                @click="handleAction(project, 'stop')"
              >
                {{ t('dockerCompose.stop') }}
              </NButton>
              <NButton
                size="tiny"
                :loading="actionLoading === `${project.name}:restart`"
                @click="handleAction(project, 'restart')"
              >
                {{ t('dockerCompose.restart') }}
              </NButton>
              <NButton
                size="tiny"
                quaternary
                @click="openLogs(project)"
              >
                {{ t('dockerCompose.logs') }}
              </NButton>
            </NFlex>
          </NFlex>

          <div class="mt-3 overflow-hidden rounded-lg border border-slate-100 dark:border-zinc-800">
            <div
              v-for="service in project.services"
              :key="service.containerId"
              class="flex flex-wrap items-center gap-2 border-b border-slate-100 px-3 py-2 text-sm last:border-b-0 dark:border-zinc-800"
            >
              <span class="min-w-[120px] font-medium">{{ service.name }}</span>
              <NTag size="small" :type="stateType(service.state)">
                {{ service.state || '-' }}
              </NTag>
              <span class="min-w-0 flex-1 truncate text-xs text-gray-500" :title="service.image">
                {{ service.image }}
              </span>
              <NButton
                size="tiny"
                quaternary
                @click="emit('open-container', service.containerId)"
              >
                {{ t('dockerCompose.viewContainer') }}
              </NButton>
            </div>
          </div>
        </div>
      </div>
    </NSpin>

    <ComposeLogs
      v-model:show="logsVisible"
      :project-name="logsProjectName"
    />
  </div>
</template>
