import { post } from '@/utils/request'

export function getList<T>() {
  return post<T>({
    url: '/docker/network/getList',
  })
}

export function create<T>(param: DockerResources.NetworkCreateRequest) {
  return post<T>({
    url: '/docker/network/create',
    data: param,
  })
}

export function remove<T>(id: string) {
  return post<T>({
    url: '/docker/network/remove',
    data: { id },
  })
}

export function connect<T>(param: DockerResources.NetworkConnectRequest) {
  return post<T>({
    url: '/docker/network/connect',
    data: param,
  })
}

export function disconnect<T>(param: DockerResources.NetworkDisconnectRequest) {
  return post<T>({
    url: '/docker/network/disconnect',
    data: param,
  })
}
