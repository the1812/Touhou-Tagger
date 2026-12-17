import { defineStore } from 'pinia'
import { computed, shallowRef } from 'vue'

import {
  errorInfo,
  type WriteOperationFailure,
  type WriteOperationKind,
  type WriteOperationProgress,
  type WriteOperationResult,
} from '../../../shared/api'
import { notifications } from './notifications'

export interface WriteOperationRunConfig<Result extends WriteOperationResult> {
  kind: WriteOperationKind
  cancelErrorTitle: string
  execute(operationId: string): Promise<Result>
  cancel(operationId: string): Promise<void>
  initial(operationId: string): WriteOperationProgress
  complete(result: Result): void
  failure(failure: WriteOperationFailure): void
}

interface ActiveWriteOperation {
  kind: WriteOperationKind
  operationId: string
  progress: WriteOperationProgress
  cancelErrorTitle: string
  cancel(operationId: string): Promise<void>
}

type ActiveOperation = ActiveWriteOperation | { kind: 'dump' }

export const useWriteOperationsStore = defineStore('write-operations', () => {
  const active = shallowRef<ActiveOperation>()
  const writeOperation = computed(() => (active.value?.kind === 'dump' ? undefined : active.value))
  const operation = computed(() => writeOperation.value?.progress)
  const activeKind = computed(() => active.value?.kind)
  const isActive = computed(() => active.value !== undefined)
  const isWriting = computed(() => writeOperation.value !== undefined)

  const runExclusive = async <T>(kind: 'dump', task: () => Promise<T>): Promise<T | undefined> => {
    if (isActive.value) {
      return undefined
    }
    active.value = { kind }
    try {
      return await task()
    } finally {
      active.value = undefined
    }
  }

  const cancel = async () => {
    const current = writeOperation.value
    if (!current?.progress.cancellable) {
      return
    }
    try {
      await current.cancel(current.operationId)
    } catch (error) {
      notifications.error(current.cancelErrorTitle, error)
    }
  }

  const run = async <Result extends WriteOperationResult>(
    config: WriteOperationRunConfig<Result>,
  ) => {
    if (isActive.value) {
      return
    }
    const operationId = crypto.randomUUID()
    active.value = {
      kind: config.kind,
      operationId,
      progress: config.initial(operationId),
      cancelErrorTitle: config.cancelErrorTitle,
      cancel: config.cancel,
    }
    try {
      config.complete(await config.execute(operationId))
    } catch (error) {
      const info = errorInfo(error)
      config.failure({
        operationId,
        kind: config.kind,
        error: info,
        message: info.message,
        details: info.details,
        plan: info.plan,
      })
    } finally {
      active.value = undefined
    }
  }

  const receiveProgress = (progress: WriteOperationProgress) => {
    const current = writeOperation.value
    if (current?.operationId === progress.operationId) {
      active.value = { ...current, progress }
    }
  }

  return {
    operation,
    activeKind,
    isActive,
    isWriting,
    runExclusive,
    run,
    cancel,
    receiveProgress,
  }
})
