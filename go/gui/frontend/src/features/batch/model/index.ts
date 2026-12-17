import { defineStore } from 'pinia'
import { computed, reactive, ref } from 'vue'

import { notifications, useSettingsStore, useWriteOperationsStore } from '../../../entities/session'
import { getApi, issueText, resultSeverity, resultTitle } from '../../../shared/api'
import { t } from '../../../shared/i18n'
import { useBatchDirectoryScan } from './directoryScan'
import { useBatchManualSelection } from './manualSelection'

export type BatchMode = 'directoryScan' | 'manualSelection'

export const useBatchStore = defineStore('batch', () => {
  const mode = ref<BatchMode>('directoryScan')
  const choosingMode = ref(true)
  const operations = useWriteOperationsStore()
  const settings = useSettingsStore()
  const writeLocked = computed(() => operations.isWriting)
  const defaultSource = () => settings.saved?.source ?? 'thb-wiki'

  const directoryScan = reactive(useBatchDirectoryScan(writeLocked, defaultSource))
  const manualSelection = reactive(useBatchManualSelection(writeLocked, defaultSource))
  const active = computed(() => (mode.value === 'directoryScan' ? directoryScan : manualSelection))

  const isWriting = computed(() => operations.activeKind === 'batch')
  const operation = computed(() => (isWriting.value ? operations.operation : undefined))
  const isBusy = computed(() => directoryScan.isBusy || manualSelection.isBusy)
  const canSwitchMode = computed(
    () => !writeLocked.value && !directoryScan.activity && !manualSelection.activity,
  )
  const canRun = computed(
    () => active.value.readyCount > 0 && !isBusy.value && !operations.isActive,
  )

  const selectDirectory = (target?: string) =>
    mode.value === 'directoryScan'
      ? directoryScan.selectDirectory(target)
      : manualSelection.addDirectories(target ? [target] : undefined)

  const chooseMode = async (value: BatchMode) => {
    if (!canSwitchMode.value) {
      return
    }
    mode.value = value
    choosingMode.value = false
    if (!active.value.preview) {
      await selectDirectory()
    }
  }

  const backToSelection = () => {
    if (canSwitchMode.value) {
      choosingMode.value = true
    }
  }

  const openDirectories = async (directories?: string[]) => {
    if (!directories) {
      if (choosingMode.value) {
        await chooseMode(mode.value)
      } else {
        await selectDirectory()
      }
      return
    }
    if (directories.length === 0 || !canSwitchMode.value) {
      return
    }
    const stayManual = !choosingMode.value && mode.value === 'manualSelection'
    const targetMode: BatchMode =
      !stayManual && directories.length === 1 ? 'directoryScan' : 'manualSelection'
    const session = targetMode === 'directoryScan' ? directoryScan : manualSelection
    if (session.isBusy) {
      return
    }
    mode.value = targetMode
    choosingMode.value = false
    if (targetMode === 'directoryScan') {
      await directoryScan.selectDirectory(directories[0])
    } else {
      await manualSelection.addDirectories(directories)
    }
  }

  const refresh = () =>
    mode.value === 'directoryScan' ? directoryScan.scan() : manualSelection.refresh()

  const run = async (failedOnly = false, session = active.value) => {
    const batch = session.preview
    const count = failedOnly ? session.retryableCount : session.readyCount
    if (!batch || isBusy.value || count === 0) {
      return
    }
    const directory = session === directoryScan ? directoryScan.directory : undefined
    const retry = {
      disabled: () =>
        session.preview?.batchId !== batch.batchId ||
        session.retryableCount === 0 ||
        isBusy.value ||
        operations.isActive,
      run: () => {
        void run(true, session)
      },
    }
    await operations.run({
      kind: 'batch',
      cancelErrorTitle: t('notifications.cancelBatchFailed'),
      execute: id => getApi().executeBatch(batch.batchId, failedOnly, id),
      cancel: id => getApi().cancelBatch(id),
      initial: operationId => ({
        operationId,
        kind: 'batch',
        stage: 'preparing',
        current: 0,
        total: count,
        cancellable: false,
      }),
      complete: result => {
        session.preview = { ...batch, entries: result.entries }
        const diagnostics = result.entries
          .filter(entry => entry.outcome === 'failed')
          .map(
            entry =>
              `${entry.relativePath || entry.directory}: ${entry.issues.map(issueText).join('；')}`,
          )
          .join('\n')
        notifications.notify({
          severity: resultSeverity(result),
          summary: resultTitle(result),
          detail:
            result.failed > 0
              ? t('notifications.batchCompletedWithFailuresDetail', { count: result.failed })
              : '',
          diagnostics: diagnostics || undefined,
          directory,
          retry: session.retryableCount > 0 ? retry : undefined,
        })
      },
      failure: failure => {
        notifications.error(t('notifications.batchWriteFailed'), failure.error ?? failure, {
          diagnostics: failure.details,
          directory,
          retry: session.retryableCount > 0 ? retry : undefined,
        })
      },
    })
  }

  return {
    mode,
    choosingMode,
    directoryScan,
    manualSelection,
    active,
    isWriting,
    operation,
    isBusy,
    canSwitchMode,
    canRun,
    chooseMode,
    backToSelection,
    openDirectories,
    refresh,
    run,
    cancel: operations.cancel,
  }
})
