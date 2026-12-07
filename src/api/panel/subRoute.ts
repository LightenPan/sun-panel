import { post } from '@/utils/request'

export function getList<T>() {
  return post<T>({
    url: '/panel/subRoute/getList',
  })
}

export function saveList<T>(list: SubRoute.Info[]) {
  return post<T>({
    url: '/panel/subRoute/saveList',
    data: { list },
  })
}

export function syncIcons<T>() {
  return post<T>({
    url: '/panel/subRoute/syncIcons',
  })
}
