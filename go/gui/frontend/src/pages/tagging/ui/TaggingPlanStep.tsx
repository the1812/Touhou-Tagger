import { Pencil } from '@lucide/vue'
import Button from 'primevue/button'
import ToggleSwitch from 'primevue/toggleswitch'
import { computed, defineComponent, ref, watch } from 'vue'

import { useSettingsStore } from '../../../entities/session'
import { useWorkspaceStore } from '../../../features/workspace'
import {
  issueText,
  type AlbumMetadata,
  type PlanItemPreview,
  type TrackMetadata,
} from '../../../shared/api'
import { sourceLabel, t } from '../../../shared/i18n'
import { Message, WorkspaceTitle } from '../../../shared/ui'
import { AlbumMetadataDialog } from './AlbumMetadataDialog'
import { CoverPreview } from './CoverPreview'
import { PlanTable } from './PlanTable'
import { TaggingPlanActionBar } from './TaggingPlanActionBar'
import { TrackMetadataDialog } from './TrackMetadataDialog'

export const TaggingPlanStep = defineComponent({
  name: 'TaggingPlanStep',
  setup() {
    const settings = useSettingsStore()
    const workspace = useWorkspaceStore()
    const editing = ref<{ kind: 'album' } | { kind: 'track'; trackId: string }>()
    const selectedTrack = computed(() => {
      const current = editing.value
      return current?.kind === 'track'
        ? workspace.plan.current?.items.find(item => item.id === current.trackId)
        : undefined
    })
    const closeEditor = () => {
      editing.value = undefined
    }
    const openTrack = (item: PlanItemPreview) => {
      if (!workspace.isBusy && !workspace.plan.stale) {
        editing.value = { kind: 'track', trackId: item.id }
      }
    }
    const saveAlbum = async (album: AlbumMetadata) => {
      if (await workspace.plan.updateAlbum(album)) {
        closeEditor()
      }
    }
    const saveTrack = async (track: TrackMetadata) => {
      if (
        editing.value?.kind === 'track' &&
        (await workspace.plan.updateTrack(editing.value.trackId, track))
      ) {
        closeEditor()
      }
    }

    watch(() => workspace.plan.current?.planId, closeEditor)

    return () => {
      const currentPlan = workspace.plan.current
      if (!currentPlan) {
        return null
      }

      const { stale } = workspace.plan
      const locked = workspace.isBusy || stale
      return (
        <>
          <div class="workspace-section grid w-full grid-cols-[var(--spacing-app-cover)_minmax(300px,1fr)_auto] items-start gap-5">
            <div class="flex w-app-cover flex-col gap-3">
              <CoverPreview cover={currentPlan.cover} />
              {currentPlan.options.canSaveCover && (
                <div class="flex items-center justify-center gap-3">
                  <ToggleSwitch
                    modelValue={currentPlan.options.saveCover}
                    {...{
                      'onUpdate:modelValue': (value: boolean) => workspace.plan.setSaveCover(value),
                    }}
                    disabled={locked}
                  />
                  <div class="text-base font-medium">
                    {workspace.summary?.localCover.exists
                      ? t('tagging.plan.overwriteCover')
                      : t('tagging.plan.saveOriginalCover')}
                  </div>
                </div>
              )}
            </div>
            <div class="flex min-w-0 flex-col gap-4 pt-2.5">
              <WorkspaceTitle class="text-xl">{currentPlan.album.title}</WorkspaceTitle>
              <div
                class={[
                  'flex flex-col gap-2 [&>.metadata-row]:grid [&>.metadata-row]:grid-cols-[4rem_minmax(0,1fr)]',
                  '[&>.metadata-row]:text-base [&>.metadata-row]:text-muted-color',
                ]}
              >
                <div class="metadata-row">
                  <div class="font-medium text-color">{t('tagging.plan.circles')}</div>
                  {currentPlan.album.artists.join(' / ') || '—'}
                </div>
                <div class="metadata-row">
                  <div class="font-medium text-color">{t('tagging.plan.year')}</div>
                  {currentPlan.album.year || '—'}
                </div>
                <div class="metadata-row">
                  <div class="font-medium text-color">{t('tagging.plan.catalogNumber')}</div>
                  {currentPlan.album.albumOrder || '—'}
                </div>
                <div class="metadata-row">
                  <div class="font-medium text-color">{t('tagging.plan.genres')}</div>
                  {currentPlan.album.genres.join(' / ') || '—'}
                </div>
                <div class="metadata-row">
                  <div class="font-medium text-color">{t('tagging.plan.source')}</div>
                  {sourceLabel(currentPlan.source, settings.capabilities?.sources)}
                </div>
              </div>
            </div>
            <Button
              label={t('tagging.plan.editAlbum')}
              severity="secondary"
              outlined
              disabled={locked}
              onClick={() => {
                editing.value = { kind: 'album' }
              }}
            >
              {{ icon: () => <Pencil /> }}
            </Button>
          </div>

          <div class="workspace-section flex w-full flex-col gap-4">
            {currentPlan.issues.map(issue => (
              <Message key={issue.code} severity={issue.severity === 'error' ? 'error' : 'warn'}>
                {issueText(issue)}
              </Message>
            ))}
            <PlanTable items={currentPlan.items} disabled={locked} onEdit={openTrack} />
          </div>

          <TaggingPlanActionBar />

          <TrackMetadataDialog
            visible={editing.value?.kind === 'track'}
            busy={workspace.isBusy}
            item={selectedTrack.value}
            onClose={closeEditor}
            onSave={track => void saveTrack(track)}
          />
          <AlbumMetadataDialog
            visible={editing.value?.kind === 'album'}
            busy={workspace.isBusy}
            album={currentPlan.album}
            onClose={closeEditor}
            onSave={album => void saveAlbum(album)}
          />
        </>
      )
    }
  },
})
