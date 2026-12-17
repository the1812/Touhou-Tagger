import Button from 'primevue/button'
import Dialog from 'primevue/dialog'
import InputText from 'primevue/inputtext'
import { defineComponent, ref, watch, type PropType } from 'vue'

import type { AlbumMetadata } from '../../../shared/api'
import { t } from '../../../shared/i18n'
import { FieldLabel, FormField } from '../../../shared/ui'
import { MetadataTagsInput } from './MetadataTagsInput'

const cloneAlbum = (album: AlbumMetadata): AlbumMetadata => ({
  ...album,
  artists: [...album.artists],
  genres: [...album.genres],
})

export const AlbumMetadataDialog = defineComponent({
  name: 'AlbumMetadataDialog',
  props: {
    visible: Boolean,
    album: Object as PropType<AlbumMetadata>,
    busy: Boolean,
  },
  emits: {
    close: () => true,
    save: (value: AlbumMetadata) => Boolean(value),
  },
  setup(props, { emit }) {
    const draft = ref<AlbumMetadata>()

    watch(
      () => [props.visible, props.album] as const,
      ([visible, album]) => {
        if (visible && album) {
          draft.value = cloneAlbum(album)
        }
      },
      { immediate: true },
    )

    return () => {
      const current = draft.value
      return (
        <Dialog
          visible={props.visible}
          {...{ 'onUpdate:visible': (value: boolean) => !value && emit('close') }}
          modal
          header={t('tagging.albumDialog.header')}
          class="w-[min(560px,calc(100vw-2rem))]"
        >
          {{
            default: () =>
              current && (
                <div class="grid gap-3.5">
                  <FormField>
                    <FieldLabel for="tagging-albumDialog-title">
                      {t('tagging.albumDialog.title')}
                    </FieldLabel>
                    <InputText
                      id="tagging-albumDialog-title"
                      v-model={current.title}
                      autofocus
                      fluid
                      invalid={!current.title.trim()}
                      disabled={props.busy}
                    />
                  </FormField>
                  <div class="grid grid-cols-2 gap-3">
                    <FormField>
                      <FieldLabel for="tagging-albumDialog-catalogNumber">
                        {t('tagging.albumDialog.catalogNumber')}
                      </FieldLabel>
                      <InputText
                        id="tagging-albumDialog-catalogNumber"
                        v-model={current.albumOrder}
                        fluid
                        disabled={props.busy}
                      />
                    </FormField>
                    <FormField>
                      <FieldLabel for="tagging-albumDialog-year">
                        {t('tagging.albumDialog.year')}
                      </FieldLabel>
                      <InputText
                        id="tagging-albumDialog-year"
                        v-model={current.year}
                        fluid
                        disabled={props.busy}
                      />
                    </FormField>
                  </div>
                  <FormField>
                    <FieldLabel for="tagging-albumDialog-circles">
                      {t('tagging.albumDialog.circles')}
                    </FieldLabel>
                    <MetadataTagsInput
                      inputId="tagging-albumDialog-circles"
                      modelValue={current.artists}
                      disabled={props.busy}
                      {...{
                        'onUpdate:modelValue': (artists: string[]) => (current.artists = artists),
                      }}
                    />
                  </FormField>
                  <FormField>
                    <FieldLabel for="tagging-albumDialog-genres">
                      {t('tagging.albumDialog.genres')}
                    </FieldLabel>
                    <MetadataTagsInput
                      inputId="tagging-albumDialog-genres"
                      modelValue={current.genres}
                      disabled={props.busy}
                      {...{
                        'onUpdate:modelValue': (genres: string[]) => (current.genres = genres),
                      }}
                    />
                  </FormField>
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
                  onClick={() => current && emit('save', cloneAlbum(current))}
                />
              </>
            ),
          }}
        </Dialog>
      )
    }
  },
})
