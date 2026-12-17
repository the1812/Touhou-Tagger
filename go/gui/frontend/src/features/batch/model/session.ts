import { computed, ref, shallowRef, type Ref } from 'vue'

import { getApi, type BatchPreview } from '../../../shared/api'
import { useBatchEntries } from './entries'

export type BatchActivity = 'selecting' | 'scanning' | 'updating'

export const useBatchSession = (writeLocked: Readonly<Ref<boolean>>) => {
  const preview = shallowRef<BatchPreview>()
  const activity = ref<BatchActivity>()
  const entries = useBatchEntries({ preview, activity, writeLocked })

  const selecting = computed(() => activity.value === 'selecting')
  const scanning = computed(() => activity.value === 'scanning')
  const isBusy = computed(
    () => Boolean(activity.value) || writeLocked.value || entries.resolvingCount.value > 0,
  )
  const canChangeDirectory = computed(() => !isBusy.value)
  const canEditEntries = computed(
    () => !scanning.value && activity.value !== 'updating' && !writeLocked.value,
  )
  const canRemoveEntries = computed(
    () => canEditEntries.value && entries.resolvingCount.value === 0,
  )
  const readyCount = computed(
    () => preview.value?.entries.filter(entry => entry.readiness === 'ready').length ?? 0,
  )
  const skippedCount = computed(() => (preview.value?.entries.length ?? 0) - readyCount.value)
  const retryableCount = computed(
    () =>
      preview.value?.entries.filter(
        entry => entry.readiness === 'ready' && entry.outcome === 'failed',
      ).length ?? 0,
  )

  const loadPending = () =>
    entries.loadEntries(
      preview.value?.entries
        .filter(entry => entry.readiness === 'pending')
        .map(entry => entry.id) ?? [],
    )

  const discard = async () => {
    if (preview.value) {
      await getApi().discardBatch(preview.value.batchId)
    }
    preview.value = undefined
    entries.clear()
  }

  return {
    preview,
    activity,
    selecting,
    scanning,
    isBusy,
    canChangeDirectory,
    canEditEntries,
    canRemoveEntries,
    readyCount,
    skippedCount,
    retryableCount,
    isResolving: entries.isResolving,
    loadEntry: entries.loadEntry,
    loadEntries: entries.loadEntries,
    resolveCandidate: entries.resolveCandidate,
    loadPending,
    discard,
  }
}

export type BatchSession = ReturnType<typeof useBatchSession>
