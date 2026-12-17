import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

import { notifications, useSettingsStore, useWriteOperationsStore } from '../../../entities/session'
import { getApi, type WorkspaceSummary } from '../../../shared/api'
import { t } from '../../../shared/i18n'
import { useWorkspacePlan } from './plan'
import { useWorkspaceSearch, type WorkspaceActivity } from './search'

export const useWorkspaceStore = defineStore('workspace', () => {
  const directory = ref('')
  const summary = ref<WorkspaceSummary>()
  const activity = ref<WorkspaceActivity>()
  const operations = useWriteOperationsStore()
  const settings = useSettingsStore()

  const isWriting = computed(() => operations.activeKind === 'workspace')
  const isBusy = computed(() => activity.value !== undefined || operations.isWriting)
  const canChangeDirectory = computed(() => !isBusy.value)
  const defaultSource = () => settings.saved?.source ?? 'thb-wiki'

  const plan = useWorkspacePlan({ directory, summary, activity, isBusy })
  const search = useWorkspaceSearch({
    directory,
    summary,
    plan: plan.current,
    stalePlan: plan.stale,
    activity,
    isBusy,
    preparePlan: plan.prepare,
  })

  const scan = async (targetDirectory: string) => {
    if (!targetDirectory || !canChangeDirectory.value) {
      return
    }
    activity.value = 'opening'
    try {
      await plan.discard()
      directory.value = targetDirectory
      summary.value = undefined
      search.query.value = ''
      search.source.value = defaultSource()
      search.clear()
      const next = await getApi().scanWorkspace(targetDirectory)
      directory.value = next.directory
      summary.value = next
      search.source.value =
        next.effectiveSource === 'local-json'
          ? defaultSource()
          : next.effectiveSource || defaultSource()
      search.query.value = next.inferredAlbumName
      if (next.audioCount === 0) {
        return
      }
      if (next.hasMetadataJson) {
        search.selectedCandidateId.value = 'local-json'
        await plan.prepare('local-json', 'local-json', true)
      } else {
        await search.searchFor(true)
      }
    } catch (error) {
      notifications.error(t('notifications.scanAlbumFailed'), error)
    } finally {
      activity.value = undefined
    }
  }

  const selectDirectory = async (target?: string) => {
    if (!canChangeDirectory.value) {
      return
    }
    activity.value = 'selecting'
    try {
      const selected =
        target ?? (await getApi().selectAlbumDirectory(t('tagging.selectDirectoryDialog')))
      activity.value = undefined
      if (selected) {
        await scan(selected)
      }
    } catch (error) {
      activity.value = undefined
      notifications.error(t('notifications.selectAlbumDirectoryFailed'), error)
    }
  }

  const backToSearch = async () => {
    if (!plan.current.value || isBusy.value) {
      return
    }
    activity.value = 'editing'
    try {
      await plan.discard()
    } finally {
      activity.value = undefined
    }
  }

  return {
    directory,
    summary,
    activity,
    isBusy,
    isWriting,
    canChangeDirectory,
    search,
    plan,
    scan,
    selectDirectory,
    backToSearch,
  }
})
