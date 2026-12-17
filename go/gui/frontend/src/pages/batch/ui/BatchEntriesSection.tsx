import { defineComponent } from 'vue'

import { revealDirectory } from '../../../entities/session'
import { useBatchStore } from '../../../features/batch'
import { t } from '../../../shared/i18n'
import { WorkspaceTitle } from '../../../shared/ui'
import { BatchDirectoryScanSection } from './BatchDirectoryScanSection'
import { BatchEntryTable } from './BatchEntryTable'
import { BatchManualSelectionSection } from './BatchManualSelectionSection'

export const BatchEntriesSection = defineComponent({
  name: 'BatchEntriesSection',
  setup() {
    const batch = useBatchStore()

    return () => {
      const session = batch.active
      const currentPreview = session.preview
      return (
        <div class="workspace-section grid content-start gap-3">
          <div class="workspace-heading">
            <WorkspaceTitle class="mt-1">{t('batch.scanHeading')}</WorkspaceTitle>
            {batch.mode === 'directoryScan' ? (
              <BatchDirectoryScanSection />
            ) : (
              <BatchManualSelectionSection />
            )}
          </div>

          {session.scanning && !currentPreview ? (
            <div class="grid min-h-64 place-items-center content-center gap-4 text-center">
              <div
                class={[
                  'size-[46px] animate-spin rounded-full border-[3px]',
                  'border-primary-200 border-t-primary dark:border-primary-800 dark:border-t-primary',
                ]}
              />
              <div class="text-base font-medium">{t('batch.scanning')}</div>
            </div>
          ) : (
            <BatchEntryTable
              entries={currentPreview?.entries ?? []}
              editable
              removable={batch.mode === 'manualSelection'}
              removeDisabled={!session.canRemoveEntries}
              onRemove={entryId => batch.manualSelection.removeEntry(entryId)}
              onReveal={directory => revealDirectory(directory)}
              disabled={!session.canEditEntries}
              resolving={session.isResolving}
              onResolve={(entryId, candidateId) => session.resolveCandidate(entryId, candidateId)}
              onRetry={entryId => session.loadEntry(entryId)}
            />
          )}
        </div>
      )
    }
  },
})
