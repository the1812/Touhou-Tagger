import { Ban, Play } from '@lucide/vue'
import Button from 'primevue/button'
import ProgressSpinner from 'primevue/progressspinner'
import { defineComponent } from 'vue'
import { Translation } from 'vue-i18n'

import { useBatchStore } from '../../../features/batch'
import { t } from '../../../shared/i18n'
import { useDelayedBusy, usePageCommands } from '../../../shared/lib'
import { PageActionBar } from '../../../shared/ui'
import { BatchDirectoryHeader } from './BatchDirectoryHeader'
import { BatchDirectoryPicker } from './BatchDirectoryPicker'
import { BatchEntriesSection } from './BatchEntriesSection'

export const BatchPage = defineComponent({
  name: 'BatchPage',
  setup() {
    const batch = useBatchStore()
    const showSpinner = useDelayedBusy(() => batch.isWriting)

    usePageCommands({
      canDrop: () => batch.active.canChangeDirectory,
      openDirectory: directories => batch.openDirectories(directories),
      refresh: () => {
        if (batch.choosingMode || !batch.active.preview) {
          return false
        }
        void batch.refresh()
        return true
      },
    })

    return () => {
      const session = batch.active
      const hasInput =
        batch.mode === 'directoryScan'
          ? Boolean(batch.directoryScan.directory)
          : Boolean(session.preview)
      const currentPreview = session.preview
      const currentOperation = batch.operation
      const compressing = currentOperation?.stage === 'compressing'

      return (
        <div class="workspace-sections round-icon-buttons grid min-h-full content-start gap-0">
          {batch.choosingMode || !hasInput ? (
            <BatchDirectoryPicker />
          ) : (
            <>
              {batch.mode === 'directoryScan' && <BatchDirectoryHeader />}

              <BatchEntriesSection />

              {!session.scanning && (
                <PageActionBar
                  v-slots={{
                    status: () => (
                      <div class="flex flex-wrap items-center gap-3">
                        <div>
                          {currentPreview && (
                            <Translation
                              keypath="batch.albumCount"
                              scope="global"
                              v-slots={{
                                count: () => (
                                  <div class="inline text-color">
                                    {currentPreview.entries.length}
                                  </div>
                                ),
                              }}
                            />
                          )}
                          {session.skippedCount > 0 && (
                            <div class="inline">
                              {t('batch.writeSelection', {
                                ready: session.readyCount,
                                skipped: session.skippedCount,
                              })}
                            </div>
                          )}
                        </div>
                        {batch.isWriting && (
                          <div class="flex items-center gap-2 text-sm text-muted-color">
                            <ProgressSpinner
                              class={['size-4! m-0!', { invisible: !showSpinner.value }]}
                              strokeWidth="4"
                            />
                            <div>
                              {compressing ? t('operation.compressing') : t('operation.writing')}
                              {currentOperation && !compressing && (
                                <div class="inline tabular-nums">
                                  {' '}
                                  {currentOperation.current} / {currentOperation.total}
                                </div>
                              )}
                            </div>
                          </div>
                        )}
                      </div>
                    ),
                    secondaryAction: () => (
                      <Button
                        label={t('common.previous')}
                        severity="secondary"
                        text
                        disabled={!batch.canSwitchMode}
                        onClick={batch.backToSelection}
                      />
                    ),
                    action: () =>
                      batch.isWriting ? (
                        <Button
                          label={t('operation.cancel')}
                          class="min-w-28"
                          severity="secondary"
                          text
                          disabled={!currentOperation?.cancellable}
                          onClick={() => void batch.cancel()}
                        >
                          {{ icon: () => <Ban /> }}
                        </Button>
                      ) : (
                        <Button
                          label={t('common.start')}
                          class="min-w-28"
                          disabled={!batch.canRun}
                          onClick={() => void batch.run(false)}
                        >
                          {{ icon: () => <Play /> }}
                        </Button>
                      ),
                  }}
                />
              )}
            </>
          )}
        </div>
      )
    }
  },
})
