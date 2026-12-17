import { ref, type Ref } from 'vue'

import { notifications } from '../../../entities/session'
import { getApi } from '../../../shared/api'
import { t } from '../../../shared/i18n'
import { useBatchSession } from './session'

export const useBatchDirectoryScan = (
  writeLocked: Readonly<Ref<boolean>>,
  defaultSource: () => string,
) => {
  const session = useBatchSession(writeLocked)
  const directory = ref('')
  const depth = ref(1)
  let depthTimer: ReturnType<typeof setTimeout> | undefined

  const clearDepthTimer = () => {
    if (depthTimer) {
      clearTimeout(depthTimer)
      depthTimer = undefined
    }
  }

  const scan = async () => {
    clearDepthTimer()
    if (!directory.value || session.isBusy.value) {
      return
    }
    session.activity.value = 'scanning'
    try {
      await session.discard()
      session.preview.value = await getApi().scanBatchDirectories(
        directory.value,
        depth.value,
        defaultSource(),
      )
      session.activity.value = undefined
      await session.loadPending()
    } catch (error) {
      notifications.error(t('notifications.scanBatchFailed'), error)
    } finally {
      session.activity.value = undefined
    }
  }

  const setDepth = (value: number | null) => {
    if (value === null || value === depth.value || session.isBusy.value) {
      return
    }
    depth.value = value
    clearDepthTimer()
    depthTimer = setTimeout(() => {
      depthTimer = undefined
      void scan()
    }, 500)
  }

  const selectDirectory = async (target?: string) => {
    clearDepthTimer()
    if (session.isBusy.value) {
      return
    }
    session.activity.value = 'selecting'
    try {
      const selected =
        target ?? (await getApi().selectBatchDirectory(t('batch.selectDirectoryDialog')))
      if (selected) {
        directory.value = selected
        session.activity.value = undefined
        await scan()
      }
    } catch (error) {
      notifications.error(t('notifications.selectBatchDirectoryFailed'), error)
    } finally {
      session.activity.value = undefined
    }
  }

  return {
    ...session,
    directory,
    depth,
    scan,
    setDepth,
    selectDirectory,
  }
}
