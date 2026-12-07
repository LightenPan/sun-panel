declare namespace SubRoute {
  type Mode = 'path' | 'subdomain'

  interface SubFilter {
    from: string
    to: string
    caseSensitive?: boolean
  }

  interface Info {
    id: string
    name: string
    mode: Mode
    path: string
    host: string
    target: string
    stripPrefix: boolean
    subFilters: SubFilter[]
    subFilterTypes: string[]
    subFilterOnce: boolean
    subFilterLastModified: boolean
    enabled: boolean
    sort: number
  }
}
