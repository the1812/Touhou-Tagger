import type { GUIApi } from './types'

export * from './types'
export { batchMatchText, batchStatusInfo, issueText, resultSeverity, resultTitle } from './display'
export { errorInfo, errorMessage } from './errorMessage'

const fixtureRequested =
  import.meta.env.VITE_GUI_FIXTURE_MODE === '1' ||
  new URLSearchParams(window.location.search).get('fixture') === '1'

let currentApi: GUIApi | undefined

export const isFixtureMode = import.meta.env.DEV && fixtureRequested

export const initApi = async (): Promise<GUIApi> => {
  currentApi ??=
    import.meta.env.DEV && isFixtureMode
      ? (await import('../fixture-api')).fixtureApi
      : (await import('./native')).nativeApi
  return currentApi
}

export const getApi = (): GUIApi => {
  if (!currentApi) {
    throw new Error('GUI API accessed before initialization')
  }
  return currentApi
}
