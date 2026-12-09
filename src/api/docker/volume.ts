import { post } from '@/utils/request'

export function getList<T>() {
  return post<T>({
    url: '/docker/volume/getList',
  })
}

export function create<T>(param: DockerResources.VolumeCreateRequest) {
  return post<T>({
    url: '/docker/volume/create',
    data: param,
  })
}

export function remove<T>(name: string, force = false) {
  return post<T>({
    url: '/docker/volume/remove',
    data: { name, force },
  })
}

export function prune<T>() {
  return post<T>({
    url: '/docker/volume/prune',
  })
}
