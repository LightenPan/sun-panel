import { post } from '@/utils/request'

export function getList<T>() {
  return post<T>({
    url: '/docker/compose/getList',
  })
}

export function action<T>(name: string, actionName: DockerResources.ComposeAction) {
  return post<T>({
    url: '/docker/compose/action',
    data: { name, action: actionName },
  })
}

export function logs<T>(name: string, tail = 200, since = '', timestamps = true) {
  return post<T>({
    url: '/docker/compose/logs',
    data: { name, tail, since, timestamps },
  })
}
