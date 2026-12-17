import { RefreshCw } from '@lucide/vue'
import Button from 'primevue/button'
import { defineComponent } from 'vue'

import { useWorkspaceStore } from '../../../features/workspace'
import { t } from '../../../shared/i18n'
import { usePageCommands } from '../../../shared/lib'
import { DirectoryPickerEmptyState, PageActionBar } from '../../../shared/ui'
import { TaggingPlanSkeleton } from './TaggingPlanSkeleton'
import { TaggingPlanStep } from './TaggingPlanStep'
import { TaggingSearchStep } from './TaggingSearchStep'
import { TaggingSummary } from './TaggingSummary'

export const TaggingPage = defineComponent({
  name: 'TaggingPage',
  setup() {
    const workspace = useWorkspaceStore()

    usePageCommands({
      canDrop: () => workspace.canChangeDirectory,
      openDirectory: directories => {
        if (directories && directories.length !== 1) {
          return false
        }
        return workspace.selectDirectory(directories?.[0])
      },
      refresh: () => {
        if (!workspace.directory) {
          return false
        }
        void workspace.scan(workspace.directory)
        return true
      },
      focusSearch: () => {
        const input = document.querySelector<HTMLInputElement>('#album-search')
        if (!input) {
          return false
        }
        input.focus()
        return true
      },
    })

    return () => {
      const loadingAlbum = workspace.activity === 'opening'
      const currentSummary = workspace.summary

      return (
        <div class="round-icon-buttons flex min-h-full flex-col">
          {!currentSummary ? (
            <DirectoryPickerEmptyState
              loading={workspace.activity === 'selecting' || loadingAlbum}
              disabled={!workspace.canChangeDirectory}
              onSelect={() => workspace.selectDirectory()}
            />
          ) : (
            <div class="workspace-sections flex min-w-0 flex-1 flex-col">
              <TaggingSummary />

              {loadingAlbum ? (
                <TaggingPlanSkeleton />
              ) : (
                <>
                  <TaggingSearchStep />
                  <TaggingPlanStep />
                  {currentSummary.hasMetadataJson &&
                    currentSummary.audioCount > 0 &&
                    !workspace.plan.current &&
                    workspace.plan.prepareError && (
                      <PageActionBar
                        v-slots={{
                          action: () => (
                            <Button
                              class="min-w-28"
                              label={t('tagging.rescan')}
                              disabled={workspace.isBusy}
                              onClick={() => void workspace.scan(workspace.directory)}
                            >
                              {{ icon: () => <RefreshCw /> }}
                            </Button>
                          ),
                        }}
                      />
                    )}
                </>
              )}
            </div>
          )}
        </div>
      )
    }
  },
})
