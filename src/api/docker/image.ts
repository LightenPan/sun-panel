import { post } from '@/utils/request'

export function getList<T>() {
  return post<T>({
    url: '/docker/image/getList',
  })
}

export function pull<T>(reference: string) {
  return post<T>({
    url: '/docker/image/pull',
    data: { reference },
  })
}

export function remove<T>(id: string, force = false) {
  return post<T>({
    url: '/docker/image/remove',
    data: { id, force },
  })
}

export function prune<T>(danglingOnly = true) {
  return post<T>({
    url: '/docker/image/prune',
    data: { danglingOnly },
  })
}

export function checkUpdate<T>(reference: string) {
  return post<T>({
    url: '/docker/image/checkUpdate',
    data: { reference },
  })
}
