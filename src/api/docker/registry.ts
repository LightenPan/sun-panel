import { post } from '@/utils/request'

export function login<T>(server: string, username: string, password: string) {
  return post<T>({
    url: '/docker/registry/login',
    data: { server, username, password },
  })
}
