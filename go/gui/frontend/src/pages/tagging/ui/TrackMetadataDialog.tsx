import Button from 'primevue/button'
import Dialog from 'primevue/dialog'
import InputText from 'primevue/inputtext'
import Textarea from 'primevue/textarea'
import { defineComponent, ref, watch, type PropType } from 'vue'

import { issueText, type PlanItemPreview, type TrackMetadata } from '../../../shared/api'
import { t } from '../../../shared/i18n'
import { FieldLabel, FormField, Message, TruncatedText } from '../../../shared/ui'
import { MetadataTagsInput } from './MetadataTagsInput'

const cloneTrack = (track: TrackMetadata): TrackMetadata => ({
  discNumber: track.discNumber,
  trackNumber: track.trackNumber,
  title: track.title,
  artists: [...track.artists],
  comments: track.comments,
})

export const TrackMetadataDialog = defineComponent({
  name: 'TrackMetadataDialog',
  props: {
    visible: { type: Boolean, required: true },
    item: Object as PropType<PlanItemPreview>,
    busy: Boolean,
  },
  emits: {
    close: () => true,
    save: (value: TrackMetadata) => Boolean(value),
  },
  setup(props, { emit }) {
    const draft = ref<TrackMetadata>()

    watch(
      () => [props.visible, props.item] as const,
      ([visible, item]) => {
        if (visible && item) {
          draft.value = cloneTrack(item)
        }
      },
      { immediate: true },
    )

    return () => {
      const current = draft.value
      const otherIssues =
        props.item?.issues.filter(
          issue => issue.code !== 'empty-title' && issue.code !== 'empty-artists',
        ) ?? []

      return (
        <Dialog
          visible={props.visible}
          {...{ 'onUpdate:visible': (value: boolean) => !value && emit('close') }}
          modal
          header={t('tagging.trackDialog.header')}
          class="w-[min(560px,calc(100vw-2rem))]"
        >
          {{
            default: () =>
              props.item &&
              current && (
                <div class="grid gap-3.5">
                  <div class="grid min-w-0 gap-1.5 text-base">
                    <div class="font-semibold text-color">{t('tagging.trackDialog.localFile')}</div>
                    <TruncatedText class="font-normal text-color" tooltip={props.item.sourceName}>
                      {props.item.sourceName}
                    </TruncatedText>
                  </div>
                  <FormField
                    error={!current.title.trim() ? t('validation.trackTitleRequired') : undefined}
                  >
                    <FieldLabel for="tagging-trackDialog-title">
                      {t('tagging.trackDialog.title')}
                    </FieldLabel>
                    <InputText
                      id="tagging-trackDialog-title"
                      v-model={current.title}
                      autofocus
                      fluid
                      invalid={!current.title.trim()}
                      disabled={props.busy}
                    />
                  </FormField>
                  <FormField>
                    <FieldLabel for="tagging-trackDialog-artists">
                      {t('tagging.trackDialog.artists')}
                    </FieldLabel>
                    <MetadataTagsInput
                      inputId="tagging-trackDialog-artists"
                      modelValue={current.artists}
                      disabled={props.busy}
                      {...{
                        'onUpdate:modelValue': (artists: string[]) => (current.artists = artists),
                      }}
                    />
                    {current.artists.length === 0 && (
                      <div class="text-sm font-normal text-amber-700 dark:text-amber-300">
                        {t('tagging.trackDialog.missingArtists')}
                      </div>
                    )}
                  </FormField>
                  <div class="grid grid-cols-2 gap-3">
                    <FormField>
                      <FieldLabel for="tagging-trackDialog-trackNumber">
                        {t('tagging.trackDialog.trackNumber')}
                      </FieldLabel>
                      <InputText
                        id="tagging-trackDialog-trackNumber"
                        v-model={current.trackNumber}
                        fluid
                        disabled={props.busy}
                      />
                    </FormField>
                    <FormField>
                      <FieldLabel for="tagging-trackDialog-discNumber">
                        {t('tagging.trackDialog.discNumber')}
                      </FieldLabel>
                      <InputText
                        id="tagging-trackDialog-discNumber"
                        v-model={current.discNumber}
                        fluid
                        disabled={props.busy}
                      />
                    </FormField>
                  </div>
                  <FormField>
                    <FieldLabel for="tagging-trackDialog-comments">
                      {t('tagging.trackDialog.comments')}
                    </FieldLabel>
                    <Textarea
                      id="tagging-trackDialog-comments"
                      v-model={current.comments}
                      rows={6}
                      fluid
                      disabled={props.busy}
                    />
                  </FormField>
                  {otherIssues.length > 0 && (
                    <Message
                      severity={
                        otherIssues.some(issue => issue.severity === 'error') ? 'error' : 'warn'
                      }
                    >
                      <div class="grid gap-1">
                        {otherIssues.map(issue => (
                          <div key={`${issue.code}-${issue.message}`}>{issueText(issue)}</div>
                        ))}
                      </div>
                    </Message>
                  )}
                </div>
              ),
            footer: () => (
              <>
                <Button
                  label={t('common.cancel')}
                  severity="secondary"
                  text
                  onClick={() => emit('close')}
                />
                <Button
                  label={t('common.save')}
                  disabled={props.busy || !current?.title.trim()}
                  onClick={() => current && emit('save', cloneTrack(current))}
                />
              </>
            ),
          }}
        </Dialog>
      )
    }
  },
})
