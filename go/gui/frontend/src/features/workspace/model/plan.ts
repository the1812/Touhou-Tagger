import { computed, ref, type Ref } from 'vue'

import { notifications, useWriteOperationsStore } from '../../../entities/session'
import {
  errorInfo,
  getApi,
  resultSeverity,
  resultTitle,
  type AlbumMetadata,
  type ErrorInfo,
  type PlanPreview,
  type TrackMetadata,
  type WorkspaceSummary,
} from '../../../shared/api'
import { t } from '../../../shared/i18n'
import type { WorkspaceActivity } from './search'

export const useWorkspacePlan = (state: {
  directory: Ref<string>
  summary: Ref<WorkspaceSummary | undefined>
  activity: Ref<WorkspaceActivity | undefined>
  isBusy: Readonly<Ref<boolean>>
}) => {
  const current = ref<PlanPreview>()
  const stale = ref(false)
  const prepareError = ref<ErrorInfo>()
  const operations = useWriteOperationsStore()

  const blockingIssues = computed(() => {
    const plan = current.value
    const hasTrackMismatch = Boolean(
      plan?.issues.some(issue => issue.code === 'track-count-mismatch'),
    )
    const trackIssues = (plan?.items.flatMap(item => item.issues) ?? []).filter(
      issue => !(hasTrackMismatch && issue.code === 'track-count-mismatch'),
    )
    const issues = [
      ...(state.summary.value?.issues ?? []),
      ...(plan?.issues ?? []),
      ...(plan?.cover.issue ? [plan.cover.issue] : []),
      ...trackIssues,
    ].filter(issue => issue.severity === 'error')
    const seen = new Set<string>()
    return issues.filter(issue => {
      if (issue.code !== 'output-target-conflict') {
        return true
      }
      const key = `${issue.code}\0${issue.message}`
      if (seen.has(key)) {
        return false
      }
      seen.add(key)
      return true
    })
  })

  const canExecute = computed(
    () =>
      Boolean(current.value?.canExecute) &&
      !stale.value &&
      !state.isBusy.value &&
      !operations.isActive,
  )

  const discard = async () => {
    const plan = current.value
    current.value = undefined
    prepareError.value = undefined
    stale.value = false
    if (plan) {
      try {
        await getApi().discardPlan(plan.planId)
      } catch (error) {
        notifications.error(t('notifications.discardPlanFailed'), error)
      }
    }
  }

  const prepare = async (candidateId: string, sourceOverride: string, opening: boolean) => {
    state.activity.value = opening ? 'opening' : 'preparing'
    prepareError.value = undefined
    try {
      current.value = await getApi().preparePlan(state.directory.value, candidateId, sourceOverride)
      stale.value = false
    } catch (error) {
      prepareError.value = errorInfo(error)
      notifications.error(t('notifications.preparePlanFailed'), error)
    }
  }

  const update = async (
    request: (planId: string) => Promise<PlanPreview>,
    failureTitle: string,
  ) => {
    const plan = current.value
    if (!plan || state.isBusy.value || stale.value) {
      return false
    }
    state.activity.value = 'editing'
    try {
      current.value = await request(plan.planId)
      stale.value = false
      return true
    } catch (error) {
      notifications.error(failureTitle, error)
      return false
    } finally {
      state.activity.value = undefined
    }
  }

  const execute = async () => {
    const plan = current.value
    if (!canExecute.value || !plan) {
      return
    }
    await operations.run({
      kind: 'workspace',
      cancelErrorTitle: t('notifications.cancelWriteFailed'),
      execute: id => getApi().executePlan(plan.planId, id),
      cancel: id => getApi().cancelWriteOperation(id),
      initial: operationId => ({
        operationId,
        kind: 'workspace',
        stage: 'preparing',
        current: 0,
        total: plan.items.length,
        cancellable: false,
      }),
      complete: result => {
        if (result.plan) {
          current.value = result.plan
          stale.value = false
        }
        notifications.notify({
          severity: resultSeverity(result),
          summary: resultTitle(result),
          directory: state.directory.value,
        })
      },
      failure: failure => {
        if (failure.plan) {
          current.value = failure.plan
        }
        stale.value = !failure.plan
        notifications.error(t('notifications.writeFailed'), failure.error ?? failure, {
          diagnostics: failure.details,
          directory: state.directory.value,
        })
      },
    })
  }

  return {
    current,
    stale,
    prepareError,
    blockingIssues,
    canExecute,
    discard,
    prepare,
    updateAlbum: (album: AlbumMetadata) =>
      update(id => getApi().updateAlbum(id, album), t('notifications.updateAlbumFailed')),
    updateTrack: (trackId: string, track: TrackMetadata) =>
      update(id => getApi().updateTrack(id, trackId, track), t('notifications.updateTrackFailed')),
    setSaveCover: (enabled: boolean) =>
      update(id => getApi().setSaveCover(id, enabled), t('notifications.updateCoverOptionFailed')),
    execute,
    cancel: operations.cancel,
  }
}
