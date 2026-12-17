import InputNumber from 'primevue/inputnumber'
import InputText from 'primevue/inputtext'
import Select from 'primevue/select'
import { defineComponent, type PropType } from 'vue'

import { useSettingsStore } from '../../../entities/session'
import type { StoredSettings } from '../../../shared/api'
import { t } from '../../../shared/i18n'
import { FieldLabel, FormField, FormSection, SourceSelect, SourceWarning } from '../../../shared/ui'

export const SettingsGeneral = defineComponent({
  name: 'SettingsGeneral',
  props: {
    draft: { type: Object as PropType<StoredSettings>, required: true },
    errors: { type: Object as PropType<Record<string, string>>, required: true },
  },
  setup(props) {
    const settings = useSettingsStore()
    return () => {
      const { draft, errors } = props
      return (
        <FormSection title={t('settings.general')}>
          <div class="flex flex-col items-start gap-3.5">
            <FormField variant="settings" error={errors.source}>
              <FieldLabel for="settings-defaultSource" help={t('settings.defaultSourceHelp')}>
                {t('settings.defaultSource')}
              </FieldLabel>
              <SourceSelect
                labelId="settings-defaultSource"
                modelValue={draft.source}
                {...{
                  'onUpdate:modelValue': (value: string) => (draft.source = value),
                }}
                options={settings.searchableSources}
                size="small"
                fluid
              />
              <SourceWarning source={draft.source} />
            </FormField>
            <FormField variant="settings">
              <FieldLabel for="settings-commentLanguage" help={t('settings.commentLanguageHelp')}>
                {t('settings.commentLanguage')}
              </FieldLabel>
              <Select
                labelId="settings-commentLanguage"
                v-model={draft.commentLanguage}
                options={settings.capabilities?.commentLanguages}
                optionLabel="label"
                optionValue="value"
                size="small"
                fluid
              />
            </FormField>
            <FormField variant="settings" error={errors.separator}>
              <FieldLabel for="settings-mp3Separator" help={t('settings.mp3SeparatorHelp')}>
                {t('settings.mp3Separator')}
              </FieldLabel>
              <InputText
                id="settings-mp3Separator"
                v-model={draft.separator}
                invalid={Boolean(errors.separator)}
                size="small"
                fluid
              />
            </FormField>
            <FormField variant="settings" error={errors.timeout}>
              <FieldLabel for="settings-requestTimeout" help={t('settings.requestTimeoutHelp')}>
                {t('settings.requestTimeout')}
              </FieldLabel>
              <InputNumber
                inputId="settings-requestTimeout"
                useGrouping={false}
                v-model={draft.timeout}
                min={1}
                max={300}
                showButtons
                size="small"
                fluid
                invalid={Boolean(errors.timeout)}
              />
            </FormField>
            <FormField variant="settings" error={errors.retry}>
              <FieldLabel for="settings-retryCount" help={t('settings.retryCountHelp')}>
                {t('settings.retryCount')}
              </FieldLabel>
              <InputNumber
                inputId="settings-retryCount"
                useGrouping={false}
                v-model={draft.retry}
                min={0}
                max={10}
                showButtons
                size="small"
                fluid
                invalid={Boolean(errors.retry)}
              />
            </FormField>
          </div>
        </FormSection>
      )
    }
  },
})
