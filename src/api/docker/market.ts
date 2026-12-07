import { post } from '@/utils/request'

export function getCategories<T>() {
  return post<T>({
    url: '/docker/market/categories',
  })
}

export function search<T>(param: DockerMarket.SearchRequest) {
  return post<T>({
    url: '/docker/market/search',
    data: param,
  })
}

export function getDetail<T>(repo: string) {
  return post<T>({
    url: '/docker/market/detail',
    data: { repo },
  })
}

export function prepare<T>(repo: string, tag: string) {
  return post<T>({
    url: '/docker/market/prepare',
    data: { repo, tag },
  })
}

export function install<T>(param: DockerMarket.InstallRequest) {
  return post<T>({
    url: '/docker/market/install',
    data: param,
  })
}

export function getJobStatus<T>(jobId: string) {
  return post<T>({
    url: '/docker/market/jobStatus',
    data: { jobId },
  })
}

export function getInstalled<T>() {
  return post<T>({
    url: '/docker/market/installed',
  })
}

export function startContainer<T>(id: string) {
  return post<T>({
    url: '/docker/market/start',
    data: { id },
  })
}

export function stopContainer<T>(id: string) {
  return post<T>({
    url: '/docker/market/stop',
    data: { id },
  })
}

export function removeContainer<T>(id: string, force = true) {
  return post<T>({
    url: '/docker/market/remove',
    data: { id, force },
  })
}
