import moment from 'moment'

export function formatBytes(value: number | undefined): string {
  if (!value || value <= 0)
    return '0 B'

  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let size = value
  let unitIndex = 0
  while (size >= 1024 && unitIndex < units.length - 1) {
    size /= 1024
    unitIndex++
  }
  return `${size.toFixed(unitIndex === 0 ? 0 : 1)} ${units[unitIndex]}`
}

export function formatUnixTime(value: number | undefined): string {
  if (!value)
    return '-'
  return moment.unix(value).format('YYYY-MM-DD HH:mm:ss')
}

export function formatDateTime(value: string | undefined): string {
  if (!value)
    return '-'
  const time = moment(value)
  return time.isValid() ? time.format('YYYY-MM-DD HH:mm:ss') : value
}

export function errorMessage(fallback: string, error: unknown): string {
  const message = (error as { msg?: string })?.msg
  return message ? `${fallback}: ${message}` : fallback
}
