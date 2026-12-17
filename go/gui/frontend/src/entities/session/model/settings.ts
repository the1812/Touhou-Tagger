import { defineStore } from 'pinia'
import { computed, ref, toRaw } from 'vue'

import { getApi, type Capabilities, type StoredSettings } from '../../../shared/api'
import { t } from '../../../shared/i18n'
import { notifications } from './notifications'

export const cloneSettings = (settings: StoredSettings) => structuredClone(toRaw(settings))

export const useSettingsStore = defineStore('settings', () => {
  const saved = ref<StoredSettings>()
  const capabilities = ref<Capabilities>()
  const loading = ref(false)
  let loadPromise: Promise<void> | undefined

  const searchableSources = computed(
    () => capabilities.value?.sources.filter(option => option.supportsSearch) ?? [],
  )

  const applySaved = (next: StoredSettings) => {
    saved.value = cloneSettings(next)
  }

  const load = () => {
    if (saved.value) {
      return Promise.resolve()
    }
    loadPromise ??= (async () => {
      loading.value = true
      try {
        const api = getApi()
        const [nextSettings, nextCapabilities] = await Promise.all([
          api.loadSettings(),
          api.getCapabilities(),
        ])
        applySaved(nextSettings)
        capabilities.value = nextCapabilities
      } catch (error) {
        notifications.error(t('notifications.loadSettingsFailed'), error)
      } finally {
        loading.value = false
        loadPromise = undefined
      }
    })()
    return loadPromise
  }

  return {
    saved,
    capabilities,
    searchableSources,
    loading,
    load,
    applySaved,
  }
})
