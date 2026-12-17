import { ExternalLink, FolderOpen } from '@lucide/vue'
import Button from 'primevue/button'
import { computed, defineComponent } from 'vue'

import { revealDirectory } from '../../../entities/session'
import { useBatchStore } from '../../../features/batch'
import { t } from '../../../shared/i18n'
import { TruncatedText, WorkspaceTitle } from '../../../shared/ui'

export const BatchDirectoryHeader = defineComponent({
  name: 'BatchDirectoryHeader',
  setup() {
    const batch = useBatchStore()
    const directoryLabel = computed(() => {
      const parts = batch.directoryScan.directory.split(/[\\/]/).filter(Boolean)
      return parts[parts.length - 1] || t('batch.directoryFallback')
    })

    return () => {
      const scan = batch.directoryScan
      return (
        <div class="workspace-section">
          <div class="workspace-heading">
            <div class="min-w-0">
              <WorkspaceTitle>{directoryLabel.value}</WorkspaceTitle>
              <TruncatedText
                tooltip={scan.directory}
                class={['mt-1.5 max-w-[min(760px,65vw)]', 'text-base text-muted-color']}
              >
                {scan.directory}
              </TruncatedText>
            </div>
            <div class="flex items-center gap-4.5">
              <div class="flex items-center gap-1">
                <Button
                  v-tooltip={t('common.revealDirectory')}
                  severity="secondary"
                  text
                  rounded
                  onClick={() => void revealDirectory(scan.directory)}
                >
                  {{ icon: () => <ExternalLink /> }}
                </Button>
              </div>
              <Button
                label={t('common.changeDirectory')}
                severity="secondary"
                outlined
                loading={scan.selecting}
                disabled={!scan.canChangeDirectory}
                onClick={() => void scan.selectDirectory()}
              >
                {{ icon: () => <FolderOpen /> }}
              </Button>
            </div>
          </div>
        </div>
      )
    }
  },
})
