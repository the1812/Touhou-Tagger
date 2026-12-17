import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import { cloneSettings, notifications, useSettingsStore } from '../../../entities/session'
import { getApi, type StoredSettings } from '../../../shared/api'
import { t } from '../../../shared/i18n'
import { validateSettings } from './validation'

const settingsEqual = (left?: StoredSettings, right?: StoredSettings) =>
  Boolean(left && right && JSON.stringify(left) === JSON.stringify(right))

const autoSaveDelay = 400

export const useSettingsEditor = () => {
  const settings = useSettingsStore()
  const draft = ref<StoredSettings | undefined>(
    settings.saved ? cloneSettings(settings.saved) : undefined,
  )
  const saving = ref(false)
  let savePromise: Promise<boolean> | undefined
  let saveTimer: ReturnType<typeof setTimeout> | undefined

  const dirty = computed(() => !settingsEqual(settings.saved, draft.value))
  const errors = computed(() => validateSettings(draft.value, settings.capabilities))
  const valid = computed(() => Object.keys(errors.value).length === 0)

  const clearSaveTimer = () => {
    if (saveTimer) {
      clearTimeout(saveTimer)
      saveTimer = undefined
    }
  }

  function save(): Promise<boolean> {
    clearSaveTimer()
    if (!draft.value || !valid.value || !dirty.value) {
      return Promise.resolve(!dirty.value)
    }
    if (savePromise) {
      return savePromise
    }

    const snapshot = cloneSettings(draft.value)
    saving.value = true
    savePromise = (async () => {
      let succeeded = false
      try {
        const nextSettings = await getApi().saveSettings(snapshot)
        settings.applySaved(nextSettings)
        if (settingsEqual(draft.value, snapshot)) {
          draft.value = cloneSettings(nextSettings)
        }
        succeeded = true
        return true
      } catch (error) {
        notifications.error(t('notifications.autoSaveSettingsFailed'), error)
        return false
      } finally {
        saving.value = false
        savePromise = undefined
        if (succeeded && dirty.value && valid.value) {
          saveTimer = setTimeout(() => {
            saveTimer = undefined
            void save()
          }, autoSaveDelay)
        }
      }
    })()
    return savePromise
  }

  function scheduleSave() {
    clearSaveTimer()
    if (!draft.value || !dirty.value || !valid.value || saving.value) {
      return
    }
    saveTimer = setTimeout(() => {
      saveTimer = undefined
      void save()
    }, autoSaveDelay)
  }

  const flush = async () => {
    clearSaveTimer()
    if (!(await save())) {
      return false
    }
    if (dirty.value && valid.value) {
      return save()
    }
    return !dirty.value
  }

  const reset = async () => {
    clearSaveTimer()
    saving.value = true
    try {
      const nextSettings = await getApi().resetSettings()
      settings.applySaved(nextSettings)
      draft.value = cloneSettings(nextSettings)
      notifications.success(
        t('notifications.settingsReset'),
        t('notifications.settingsResetDetail'),
      )
    } catch (error) {
      notifications.error(t('notifications.resetSettingsFailed'), error)
    } finally {
      saving.value = false
    }
  }

  const discard = () => {
    clearSaveTimer()
    if (settings.saved) {
      draft.value = cloneSettings(settings.saved)
    }
  }

  watch(
    () => settings.saved,
    saved => {
      if (saved && !draft.value) {
        draft.value = cloneSettings(saved)
      }
    },
    { immediate: true },
  )
  watch(draft, scheduleSave, { deep: true })
  onMounted(() => void settings.load())
  onBeforeUnmount(clearSaveTimer)

  return {
    draft,
    saving,
    dirty,
    errors,
    valid,
    flush,
    reset,
    discard,
  }
}
