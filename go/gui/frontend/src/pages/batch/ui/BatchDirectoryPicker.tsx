import { FolderOpen, Folders } from '@lucide/vue'
import Button from 'primevue/button'
import { defineComponent } from 'vue'

import { useBatchStore } from '../../../features/batch'
import { t } from '../../../shared/i18n'
import { DirectoryPickerEmptyState } from '../../../shared/ui'

export const BatchDirectoryPicker = defineComponent({
  name: 'BatchDirectoryPicker',
  setup() {
    const batch = useBatchStore()
    return () => {
      const scanLoading = batch.directoryScan.selecting || batch.directoryScan.scanning
      const manualLoading = batch.manualSelection.selecting || batch.manualSelection.scanning
      return (
        <DirectoryPickerEmptyState>
          {{
            actions: () => (
              <div class="flex flex-wrap justify-center gap-3">
                <Button
                  class="w-48"
                  label={t('batch.directoryScan')}
                  size="large"
                  loading={scanLoading}
                  disabled={!batch.canSwitchMode}
                  onClick={() => void batch.chooseMode('directoryScan')}
                >
                  {{ icon: () => <FolderOpen /> }}
                </Button>
                <Button
                  class="w-48"
                  label={t('batch.manualSelection')}
                  size="large"
                  loading={manualLoading}
                  disabled={!batch.canSwitchMode}
                  onClick={() => void batch.chooseMode('manualSelection')}
                >
                  {{ icon: () => <Folders /> }}
                </Button>
              </div>
            ),
          }}
        </DirectoryPickerEmptyState>
      )
    }
  },
})
