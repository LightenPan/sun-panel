// 只改写资源/API/WS 等直接请求的路径；路由路径（/login、/search 等）
// 交给应用的 router base 和 HTML 属性改写，避免双重前缀。
const GENERIC_PATH_PREFIXES = [
  '/assets/',
  '/static/',
  '/api/',
  '/api',
  '/ws',
  '/socket',
  '/netplay',
  '/manifest',
  '/icons/',
  '/images/',
  '/fonts/',
  '/favicon',
]

const NON_SLASH_PREFIXES = ['assets/', 'static/']

export function buildSubdomainUrl(host: string): string {
  if (!host)
    return ''
  const port = window.location.port ? `:${window.location.port}` : ''
  return `${window.location.protocol}//${host}${port}/`
}

export function buildSubRouteIconUrl(path: string): string {
  return `/api/openness/subRoute/icon?path=${encodeURIComponent(path)}`
}

// 生成通用的根路径改写规则；规则本身是数据，不包含任何应用名硬编码。
export function buildGenericSubFilters(prefix: string, target: string, includeJs = true): SubRoute.SubFilter[] {
  if (!prefix)
    return []
  const normalizedPrefix = prefix.endsWith('/') ? prefix : `${prefix}/`
  const rules: SubRoute.SubFilter[] = []
  const seen = new Set<string>()

  function add(from: string, to: string, caseSensitive = false) {
    if (!from || seen.has(from))
      return
    seen.add(from)
    rules.push({ from, to, ...(caseSensitive ? { caseSensitive: true } : {}) })
  }

  add('href="/', `href="${normalizedPrefix}`)
  add('src="/', `src="${normalizedPrefix}`)
  add('action="/', `action="${normalizedPrefix}`)
  add('poster="/', `poster="${normalizedPrefix}`)
  add('url(/', `url(${normalizedPrefix}`, true)
  add('url("/', `url("${normalizedPrefix}`, true)
  add('url(\'/', `url('${normalizedPrefix}`, true)
  add('@import "/', `@import "${normalizedPrefix}`, true)
  add('@import \'/', `@import '${normalizedPrefix}`, true)

  if (includeJs) {
    const relativePrefix = normalizedPrefix.replace(/^\//, '')
    for (const path of GENERIC_PATH_PREFIXES) {
      const tail = path.startsWith('/') ? path.slice(1) : path
      add(`"${path}`, `"${normalizedPrefix}${tail}`)
      add(`'${path}`, `'${normalizedPrefix}${tail}`)
      add(`\`${path}`, `\`${normalizedPrefix}${tail}`)
    }
    for (const path of NON_SLASH_PREFIXES) {
      add(`"${path}`, `"${relativePrefix}${path}`)
      add(`'${path}`, `'${relativePrefix}${path}`)
      add(`\`${path}`, `\`${relativePrefix}${path}`)
      add(`url(${path}`, `url(${normalizedPrefix}${path}`, true)
      add(`url("${path}`, `url("${normalizedPrefix}${path}`, true)
      add(`url('${path}`, `url('${normalizedPrefix}${path}`, true)
    }
  }

  if (target) {
    try {
      const targetURL = new URL(target)
      const origin = `${targetURL.protocol}//${targetURL.host}${targetURL.pathname.replace(/\/+$/, '')}`
      if (origin)
        add(`${origin}/`, normalizedPrefix)
    }
    catch {
      // target 已由表单校验，忽略解析失败
    }
  }

  // 目标应用可能把自身 base path 写死在 HTML/JS 中（例如
  // location.origin + "/deepseek-chat"），需要同步改写为子路由前缀。
  try {
    const targetURL = new URL(target)
    const targetPath = targetURL.pathname.replace(/\/+$/, '')
    if (targetPath && targetPath !== '/') {
      const prefixNoSlash = normalizedPrefix.replace(/\/$/, '')
      add(`"${targetPath}"`, `"${prefixNoSlash}"`)
      add(`'${targetPath}'`, `'${prefixNoSlash}'`)
      add(`\`${targetPath}\``, `\`${prefixNoSlash}\``)
      add(`"${targetPath}/`, `"${normalizedPrefix}`)
      add(`'${targetPath}/`, `'${normalizedPrefix}`)
      add(`\`${targetPath}/`, `\`${normalizedPrefix}`)
      add(`Path=${targetPath}`, `Path=${prefixNoSlash}`)
      add(`path=${targetPath}`, `path=${prefixNoSlash}`)
    }
  }
  catch {
    // target 已由表单校验，忽略解析失败
  }

  return rules
}
