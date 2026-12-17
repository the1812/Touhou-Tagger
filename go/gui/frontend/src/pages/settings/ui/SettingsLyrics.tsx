import InputNumber from 'primevue/inputnumber'
import InputText from 'primevue/inputtext'
import Select from 'primevue/select'
import ToggleSwitch from 'primevue/toggleswitch'
import { computed, defineComponent, type PropType } from 'vue'

import { useSettingsStore } from '../../../entities/session'
import { LyricOutput, type StoredSettings } from '../../../shared/api'
import { t } from '../../../shared/i18n'
import { FieldLabel, FormField, FormSection } from '../../../shared/ui'

export const SettingsLyrics = defineComponent({
  name: 'SettingsLyrics',
  props: {
    draft: { type: Object as PropType<StoredSettings>, required: true },
    errors: { type: Object as PropType<Record<string, string>>, required: true },
  },
  setup(props) {
    const settings = useSettingsStore()
    const lyricDestinations = [
      { label: t('settings.lyricDestination.none'), value: 'none' },
      { label: t('settings.lyricDestination.metadata'), value: LyricOutput.LyricMetadata },
      { label: t('settings.lyricDestination.lrc'), value: LyricOutput.LyricLRC },
    ]
    const lyricDestination = computed({
      get: () => (props.draft.lyricEnabled ? props.draft.lyric.output : 'none'),
      set: (value: 'none' | LyricOutput) => {
        props.draft.lyricEnabled = value !== 'none'
        if (value !== 'none') {
          props.draft.lyric.output = value
        }
      },
    })

    return () => {
      const { draft, errors } = props
      return (
        <FormSection title={t('settings.lyrics')}>
          <div class="flex flex-col items-start gap-3.5">
            <FormField variant="settings">
              <FieldLabel
                for="settings-outputDestination"
                help={t('settings.outputDestinationHelp')}
              >
                {t('settings.outputDestination')}
              </FieldLabel>
              <Select
                labelId="settings-outputDestination"
                v-model={lyricDestination.value}
                options={lyricDestinations}
                optionLabel="label"
                optionValue="value"
                size="small"
                fluid
              />
            </FormField>
            <FormField variant="settings">
              <FieldLabel for="settings-lyricType" help={t('settings.lyricTypeHelp')}>
                {t('settings.lyricType')}
              </FieldLabel>
              <Select
                labelId="settings-lyricType"
                v-model={draft.lyric.type}
                options={settings.capabilities?.lyricTypes}
                optionLabel="label"
                optionValue="value"
                size="small"
                fluid
              />
            </FormField>
            <FormField variant="settings" error={errors['lyric.translationSeparator']}>
              <FieldLabel
                for="settings-mixedLyricSeparator"
                help={t('settings.mixedLyricSeparatorHelp')}
              >
                {t('settings.mixedLyricSeparator')}
              </FieldLabel>
              <InputText
                id="settings-mixedLyricSeparator"
                v-model={draft.lyric.translationSeparator}
                size="small"
                fluid
                invalid={Boolean(errors['lyric.translationSeparator'])}
              />
            </FormField>
            <FormField variant="settings">
              <FieldLabel for="settings-preserveTimeline" help={t('settings.preserveTimelineHelp')}>
                {t('settings.preserveTimeline')}
              </FieldLabel>
              <div class="flex h-[calc(1lh+var(--p-form-field-sm-padding-y)*2+2px)] items-center">
                <ToggleSwitch inputId="settings-preserveTimeline" v-model={draft.lyric.time} />
              </div>
            </FormField>
            <FormField variant="settings" error={errors['lyric.maxCacheSize']}>
              <FieldLabel for="settings-lyricCacheSize" help={t('settings.lyricCacheSizeHelp')}>
                {t('settings.lyricCacheSize')}
              </FieldLabel>
              <InputNumber
                inputId="settings-lyricCacheSize"
                useGrouping={false}
                v-model={draft.lyric.maxCacheSize}
                min={1}
                max={10000}
                showButtons
                size="small"
                fluid
                invalid={Boolean(errors['lyric.maxCacheSize'])}
              />
            </FormField>
          </div>
        </FormSection>
      )
    }
  },
})
