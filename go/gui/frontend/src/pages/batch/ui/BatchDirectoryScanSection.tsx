import { RefreshCw } from '@lucide/vue'
import Button from 'primevue/button'
import InputNumber from 'primevue/inputnumber'
import { defineComponent } from 'vue'

import { useBatchStore } from '../../../features/batch'
import { t } from '../../../shared/i18n'

export const BatchDirectoryScanSection = defineComponent({
  name: 'BatchDirectoryScanSection',
  setup() {
    const batch = useBatchStore()
    return () => {
      const scan = batch.directoryScan
      return (
        <div class="flex items-center gap-3">
          <div class="flex items-center gap-2">
            <div class="whitespace-nowrap text-sm font-semibold">{t('batch.depth')}</div>
            <InputNumber
              useGrouping={false}
              class="w-28"
              modelValue={scan.depth}
              {...{
                'onUpdate:modelValue': (value: number | null) => scan.setDepth(value),
              }}
              min={1}
              max={8}
              showButtons
              fluid
              disabled={!scan.canChangeDirectory}
            />
          </div>
          <Button
            class="shrink-0 whitespace-nowrap"
            label={t('batch.rescan')}
            severity="secondary"
            outlined
            disabled={!scan.canChangeDirectory}
            onClick={() => void scan.scan()}
          >
            {{
              icon: () => <RefreshCw class={{ 'animate-spin': scan.scanning }} />,
            }}
          </Button>
        </div>
      )
    }
  },
})
