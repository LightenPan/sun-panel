import { post } from '@/utils/request'

export function list<T>(since = 0, until = 0, limit = 200) {
  return post<T>({
    url: '/docker/events/list',
    data: { since, until, limit },
  })
}
