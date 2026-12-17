import { onBeforeUnmount, onMounted } from 'vue'

import { useSettingsStore, useWriteOperationsStore } from '../../entities/session'
import { getApi, isFixtureMode } from '../../shared/api'

export const useAppRuntime = () => {
  const operations = useWriteOperationsStore()
  const settings = useSettingsStore()
  let disposeProgress: (() => void) | undefined

  onMounted(async () => {
    disposeProgress = getApi().onProgress(operations.receiveProgress)
    await settings.load()
    if (
      import.meta.env.DEV &&
      isFixtureMode &&
      ['workspace', 'batch'].includes(
        new URLSearchParams(window.location.search).get('progress') ?? '',
      )
    ) {
      const { initializeProgressMock } = await import('../layout/ProgressPanel')
      await initializeProgressMock()
    }
  })

  onBeforeUnmount(() => disposeProgress?.())
}
