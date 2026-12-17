import type { Ref } from 'vue'

import { notifications } from '../../../entities/session'
import { getApi } from '../../../shared/api'
import { t } from '../../../shared/i18n'
import { useBatchSession } from './session'

export const useBatchManualSelection = (
  writeLocked: Readonly<Ref<boolean>>,
  defaultSource: () => string,
) => {
  const session = useBatchSession(writeLocked)

  const addDirectories = async (targets?: string[]) => {
    if (session.isBusy.value) {
      return
    }
    session.activity.value = 'selecting'
    try {
      const api = getApi()
      const directories =
        targets ?? (await api.selectMultipleDirectories(t('batch.selectDirectoriesDialog')))
      if (directories.length === 0) {
        return
      }
      session.activity.value = 'scanning'
      const current = session.preview.value
      session.preview.value = current
        ? await api.addBatchDirectories(current.batchId, directories)
        : await api.createBatchFromDirectories(directories, defaultSource())
      session.activity.value = undefined
      await session.loadPending()
    } catch (error) {
      notifications.error(t('notifications.addBatchDirectoriesFailed'), error)
    } finally {
      session.activity.value = undefined
    }
  }

  const removeEntry = async (entryId: string) => {
    const current = session.preview.value
    if (!current || session.isBusy.value) {
      return
    }
    session.activity.value = 'updating'
    try {
      session.preview.value = await getApi().removeBatchEntry(current.batchId, entryId)
    } catch (error) {
      notifications.error(t('notifications.removeBatchEntryFailed'), error)
    } finally {
      session.activity.value = undefined
    }
  }

  const refresh = async () => {
    if (session.isBusy.value) {
      return
    }
    await session.loadEntries(session.preview.value?.entries.map(entry => entry.id) ?? [])
  }

  return {
    ...session,
    addDirectories,
    removeEntry,
    refresh,
  }
}
