import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { getContainersStats as getContainersStatsApi, getList } from '@/api/docker/container'
import { DockerContainerInfoState } from '@/enums/docker'
import { t } from '@/locales'

export const useDockerStore = defineStore('docker-store', () => {
  const containerList = ref<Docker.Container.Info[]>([])
  const actionMenuBar = ref('container')
  const isLoading = ref(false)
  const statsLoading = ref(false)
  const lastRefreshAt = ref<number | null>(null)

  const containerRuningIds = ref<string[]>([])
  const containerRuningStats = ref<Record<string, Docker.Container.Stats>>({})

  const refreshContainerListErrorMsg = ref('')
  const refreshContainerStatsErrorMsg = ref('')

  const composeProjects = computed(() => {
    return [...new Set(
      containerList.value
        .map(item => item.composeProject)
        .filter((item): item is string => !!item),
    )].sort((a, b) => a.localeCompare(b))
  })

  let refreshSeq = 0
  let statsSeq = 0
  let refreshInFlight: Promise<void> | null = null

  async function refreshContainerList(silent = false, force = false) {
    if (refreshInFlight) {
      if (!force)
        return refreshInFlight
      await refreshInFlight
    }

    const task = (async () => {
      if (!silent)
        isLoading.value = true

      const seq = ++refreshSeq
      try {
        const res = await getList<Common.ListResponse<Docker.Container.Info[]>>()
        if (seq !== refreshSeq)
          return

        containerList.value = res.data.list || []
        containerRuningIds.value = containerList.value
          .filter(item => item.state === DockerContainerInfoState.running)
          .map(item => item.id)
        refreshContainerListErrorMsg.value = ''
        lastRefreshAt.value = Date.now()
        await refreshContainerListStats()
      }
      catch (error) {
        if (seq !== refreshSeq)
          return
        refreshContainerListErrorMsg.value = `${t('apps.dockerManage.dockerError')}: ${(error as { msg?: string })?.msg || t('common.failed')}`
      }
      finally {
        if (seq === refreshSeq)
          isLoading.value = false
      }
    })()

    refreshInFlight = task
    try {
      await task
    }
    finally {
      if (refreshInFlight === task)
        refreshInFlight = null
    }
  }

  async function refreshContainerListStats() {
    const ids = containerRuningIds.value
    if (ids.length === 0) {
      containerRuningStats.value = {}
      refreshContainerStatsErrorMsg.value = ''
      return
    }

    const seq = ++statsSeq
    statsLoading.value = true
    try {
      const res = await getContainersStatsApi<Record<string, Docker.Container.Stats>>(ids)
      if (seq !== statsSeq)
        return

      const nextStats: Record<string, Docker.Container.Stats> = {}
      for (const id of ids) {
        if (res.data[id])
          nextStats[id] = res.data[id]
      }
      containerRuningStats.value = nextStats
      refreshContainerStatsErrorMsg.value = ''
    }
    catch (error) {
      if (seq !== statsSeq)
        return
      refreshContainerStatsErrorMsg.value = `${t('apps.dockerManage.dockerError')}: ${(error as { msg?: string })?.msg || t('common.failed')}`
    }
    finally {
      if (seq === statsSeq)
        statsLoading.value = false
    }
  }

  return {
    actionMenuBar,
    containerList,
    containerRuningIds,
    containerRuningStats,
    composeProjects,
    isLoading,
    statsLoading,
    lastRefreshAt,
    refreshContainerListErrorMsg,
    refreshContainerStatsErrorMsg,
    refreshContainerList,
    refreshContainerListStats,
  }
})
