import { Search } from '@lucide/vue'
import Button from 'primevue/button'
import InputText from 'primevue/inputtext'
import RadioButton from 'primevue/radiobutton'
import { defineComponent } from 'vue'

import { useSettingsStore } from '../../../entities/session'
import { useWorkspaceStore } from '../../../features/workspace'
import { showSearchCover } from '../../../shared/config'
import { t } from '../../../shared/i18n'
import {
  CandidateCover,
  PageActionBar,
  SourceSelect,
  SourceWarning,
  TruncatedText,
  WorkspaceTitle,
} from '../../../shared/ui'
import { TaggingSearchSkeleton } from './TaggingSearchSkeleton'

export const TaggingSearchStep = defineComponent({
  name: 'TaggingSearchStep',
  setup() {
    const workspace = useWorkspaceStore()
    const settings = useSettingsStore()

    return () => {
      const currentSummary = workspace.summary
      if (
        !currentSummary ||
        currentSummary.audioCount === 0 ||
        currentSummary.hasMetadataJson ||
        workspace.plan.current
      ) {
        return null
      }

      const { search } = workspace
      const showCover = showSearchCover(search.source)
      const isSearching = workspace.activity === 'searching'

      return (
        <>
          <div class="workspace-section flex flex-1 flex-col">
            <div class="workspace-heading">
              <WorkspaceTitle>{t('tagging.searchAlbum')}</WorkspaceTitle>
            </div>
            <div
              class="mt-4 grid grid-cols-[12rem_minmax(12rem,1fr)_auto] gap-3"
              onKeydown={(event: KeyboardEvent) => {
                if (event.key === 'Enter' && !event.isComposing) {
                  event.preventDefault()
                  void search.run()
                }
              }}
            >
              <SourceSelect
                modelValue={search.source}
                {...{ 'onUpdate:modelValue': search.changeSource }}
                options={settings.searchableSources}
                disabled={workspace.isBusy}
              />
              <InputText
                id="album-search"
                v-model={search.query}
                placeholder={t('tagging.albumQueryPlaceholder')}
                autocomplete="off"
                fluid
                disabled={workspace.isBusy}
              />
              <Button
                label={t('common.search')}
                type="button"
                loading={isSearching}
                disabled={!search.canSearch}
                onClick={() => void search.run()}
              >
                {{ icon: () => <Search /> }}
              </Button>
            </div>
            <SourceWarning source={search.source} class="mt-1.5" />

            {isSearching && <TaggingSearchSkeleton showCover={showCover} />}
            {!isSearching && (search.candidates?.length ?? 0) > 0 && (
              <div class="mt-4 grid gap-0 border-t border-surface-200 dark:border-surface-700">
                {search.candidates?.map(candidate => (
                  <div
                    key={candidate.id}
                    class="candidate-option"
                    data-selected={search.selectedCandidateId === candidate.id}
                    data-cover={showCover}
                    onClick={() => search.selectCandidate(candidate.id)}
                  >
                    <RadioButton
                      name="album-candidate"
                      value={candidate.id}
                      modelValue={search.selectedCandidateId}
                      {...{
                        'onUpdate:modelValue': (value: string) => search.selectCandidate(value),
                        onClick: (event: MouseEvent) => event.stopPropagation(),
                      }}
                      disabled={workspace.isBusy}
                    />
                    {showCover && (
                      <CandidateCover
                        url={candidate.thumbnailUrl}
                        title={candidate.title}
                        class="size-16"
                      />
                    )}
                    <div class="min-w-0 flex-1">
                      <TruncatedText class="text-base font-medium">{candidate.title}</TruncatedText>
                      {candidate.artists.length > 0 && (
                        <TruncatedText class="text-sm text-muted-color">
                          {candidate.artists.join(' / ')}
                        </TruncatedText>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            )}
            {!isSearching && search.candidates?.length === 0 && (
              <div
                class={[
                  'mt-4 flex flex-1 flex-col items-center justify-center gap-3 border-t py-app-section-y text-center',
                  'border-surface-200 text-muted-color dark:border-surface-700',
                ]}
              >
                <Search class="size-[30px]" />
                <div class="font-medium">{t('tagging.noSearchResults')}</div>
              </div>
            )}
          </div>

          <PageActionBar
            v-slots={{
              action: () => (
                <Button
                  label={t('common.next')}
                  disabled={!search.canPrepare}
                  loading={workspace.activity === 'preparing'}
                  onClick={() => void search.prepare()}
                />
              ),
            }}
          />
        </>
      )
    }
  },
})
