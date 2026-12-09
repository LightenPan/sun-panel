import { post } from '@/utils/request'

export function getInfo<T>() {
  return post<T>({
    url: '/docker/system/info',
  })
}

export function prune<T>(param: DockerResources.PruneRequest) {
  return post<T>({
    url: '/docker/system/prune',
    data: param,
  })
}
