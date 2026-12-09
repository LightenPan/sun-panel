import { post } from '@/utils/request'

export function getList<T>() {
  return post<T>({
    url: '/docker/container/getList',
  })
}

export function execSwitchAction<T>(param: Docker.Container.ExecSwitchActionReq) {
  return post<T>({
    url: '/docker/container/execSwitchActionByContainerID',
    data: param,
  })
}

export function getContainerStatus<T>(containerId: string) {
  return post<T>({
    url: '/docker/container/getContainerStatus',
    data: { id: containerId },
  })
}

export function getContainersStats<T>(containerIds: string[]) {
  return post<T>({
    url: '/docker/container/getContainersStats',
    data: containerIds,
  })
}
export function getContainerIDByName(name: string) {
  return post<Docker.Container.Info>({
    url: '/docker/container/getContainerIDByName',
    data: { name },
  })
}

export function getContainerDetail<T>(id: string) {
  return post<T>({
    url: '/docker/container/getDetail',
    data: { id },
  })
}

export function execContainerAction<T>(param: Docker.Container.ActionRequest) {
  return post<T>({
    url: '/docker/container/action',
    data: param,
  })
}

export function getContainerLogs<T>(param: Docker.Container.LogsRequest) {
  return post<T>({
    url: '/docker/container/logs',
    data: param,
  })
}

export function createContainer<T>(param: Docker.Container.CreateRequest) {
  return post<T>({
    url: '/docker/container/create',
    data: param,
  })
}

export function recreateContainer<T>(param: Docker.Container.RecreateRequest) {
  return post<T>({
    url: '/docker/container/recreate',
    data: param,
  })
}

export function renameContainer<T>(param: Docker.Container.RenameRequest) {
  return post<T>({
    url: '/docker/container/rename',
    data: param,
  })
}

export function getContainerExecWebSocketURL(
  token: string,
  id: string,
  shell = '/bin/sh',
  cols = 120,
  rows = 30,
) {
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const params = new URLSearchParams({
    token,
    id,
    shell,
    cols: String(cols),
    rows: String(rows),
  })
  return `${protocol}//${window.location.host}/api/docker/container/exec?${params.toString()}`
}

export function getContainerFiles<T>(id: string, path: string) {
  return post<T>({
    url: '/docker/container/files/list',
    data: { id, path },
  })
}

export function mkdirContainerDirectory<T>(id: string, path: string) {
  return post<T>({
    url: '/docker/container/files/mkdir',
    data: { id, path },
  })
}

export function renameContainerFile<T>(id: string, path: string, newName: string) {
  return post<T>({
    url: '/docker/container/files/rename',
    data: { id, path, newName },
  })
}

export function deleteContainerFile<T>(id: string, path: string, recursive = false) {
  return post<T>({
    url: '/docker/container/files/delete',
    data: { id, path, recursive },
  })
}

export function readContainerFile<T>(id: string, path: string) {
  return post<T>({
    url: '/docker/container/files/read',
    data: { id, path },
  })
}

export function writeContainerFile<T>(param: Docker.Container.FileWriteRequest) {
  return post<T>({
    url: '/docker/container/files/write',
    data: param,
  })
}
