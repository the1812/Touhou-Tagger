import { errorInfo, errorMessage } from '../../../shared/api'

export interface ProcessNotification {
  severity: 'success' | 'info' | 'warn' | 'error'
  summary: string
  detail: string
  diagnostics?: string
  sticky: boolean
  directory?: string
  retry?: { disabled(): boolean; run(): void }
}

type NotificationListener = (notification: ProcessNotification) => void

const dedupWindowMs = 2500
const listeners = new Set<NotificationListener>()
const recent = new Map<string, number>()

const emit = (notification: ProcessNotification) => {
  listeners.forEach(listener => listener(notification))
}

const pruneRecent = (now: number) => {
  for (const [key, timestamp] of recent) {
    if (now - timestamp >= dedupWindowMs) {
      recent.delete(key)
    }
  }
}

export const notifications = {
  subscribe(listener: NotificationListener) {
    listeners.add(listener)
    return () => {
      listeners.delete(listener)
    }
  },

  notify(
    notification: Omit<ProcessNotification, 'sticky' | 'detail'> & {
      detail?: string
      sticky?: boolean
    },
  ) {
    emit({
      ...notification,
      detail: notification.detail ?? '',
      sticky: notification.sticky ?? false,
    })
  },

  error(
    summary: string,
    errorValue: unknown,
    options: Partial<
      Pick<ProcessNotification, 'sticky' | 'diagnostics' | 'directory' | 'retry'>
    > = {},
  ) {
    const failure = errorInfo(errorValue)
    const detail = errorMessage(failure)
    const key = `${summary}:${detail}`
    const now = Date.now()

    pruneRecent(now)
    if (!options.retry && now - (recent.get(key) ?? 0) < dedupWindowMs) {
      return
    }

    recent.set(key, now)
    emit({
      severity: 'error',
      summary,
      detail,
      diagnostics: options.diagnostics ?? failure.details,
      sticky: options.sticky ?? false,
      directory: options.directory,
      retry: options.retry,
    })
  },

  success(summary: string, detail = '', directory?: string) {
    emit({ severity: 'success', summary, detail, sticky: false, directory })
  },

  info(summary: string, detail = '') {
    emit({ severity: 'info', summary, detail, sticky: false })
  },
}
