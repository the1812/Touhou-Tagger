import InputNumber from 'primevue/inputnumber'
import { defineComponent, type PropType } from 'vue'

import type { StoredSettings } from '../../../shared/api'
import { t } from '../../../shared/i18n'
import { FieldLabel, FormField, FormSection } from '../../../shared/ui'

export const SettingsCover = defineComponent({
  name: 'SettingsCover',
  props: {
    draft: { type: Object as PropType<StoredSettings>, required: true },
    errors: { type: Object as PropType<Record<string, string>>, required: true },
  },
  setup(props) {
    return () => {
      const { draft, errors } = props
      return (
        <FormSection title={t('settings.cover')}>
          <div class="flex flex-col items-start gap-3.5">
            <FormField variant="settings" error={errors.coverCompressSize}>
              <FieldLabel for="settings-coverThreshold" help={t('settings.coverThresholdHelp')}>
                {t('settings.coverThreshold')}
              </FieldLabel>
              <InputNumber
                inputId="settings-coverThreshold"
                useGrouping={false}
                modelValue={draft.coverCompressSize * 1024}
                {...{
                  'onUpdate:modelValue': (value: number | null) => {
                    draft.coverCompressSize = (value ?? 0) / 1024
                  },
                }}
                min={0}
                showButtons
                size="small"
                fluid
                invalid={Boolean(errors.coverCompressSize)}
              />
            </FormField>
            <FormField variant="settings" error={errors.coverCompressResolution}>
              <FieldLabel for="settings-coverMaxEdge" help={t('settings.coverMaxEdgeHelp')}>
                {t('settings.coverMaxEdge')}
              </FieldLabel>
              <InputNumber
                inputId="settings-coverMaxEdge"
                useGrouping={false}
                v-model={draft.coverCompressResolution}
                min={0}
                showButtons
                size="small"
                fluid
                invalid={Boolean(errors.coverCompressResolution)}
              />
            </FormField>
          </div>
        </FormSection>
      )
    }
  },
})
