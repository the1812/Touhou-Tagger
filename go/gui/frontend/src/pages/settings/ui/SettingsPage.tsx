import { RotateCcw } from '@lucide/vue'
import Button from 'primevue/button'
import ConfirmDialog from 'primevue/confirmdialog'
import { useConfirm } from 'primevue/useconfirm'
import { defineComponent } from 'vue'
import { onBeforeRouteLeave } from 'vue-router'

import { useSettingsStore } from '../../../entities/session'
import { t } from '../../../shared/i18n'
import { PageActionBar } from '../../../shared/ui'
import { useSettingsEditor } from '../model/useSettingsEditor'
import { SettingsCover } from './SettingsCover'
import { SettingsGeneral } from './SettingsGeneral'
import { SettingsLyrics } from './SettingsLyrics'
import { SettingsPageSkeleton } from './SettingsPageSkeleton'

export const SettingsPage = defineComponent({
  name: 'SettingsPage',
  setup() {
    const settings = useSettingsStore()
    const editor = useSettingsEditor()
    const confirm = useConfirm()

    onBeforeRouteLeave(async () => {
      if (!editor.dirty.value) {
        return true
      }

      if (editor.valid.value && (await editor.flush())) {
        return true
      }

      return new Promise<boolean>(resolve => {
        confirm.require({
          group: 'settings-leave',
          header: t('settings.discardChanges.header'),
          message: t('settings.discardChanges.message'),
          acceptLabel: t('settings.discardChanges.accept'),
          rejectLabel: t('settings.discardChanges.reject'),
          rejectProps: { severity: 'secondary', text: true },
          accept: () => {
            editor.discard()
            resolve(true)
          },
          reject: () => resolve(false),
        })
      })
    })

    const confirmReset = () => {
      confirm.require({
        group: 'settings-reset',
        header: t('settings.reset.header'),
        message: t('settings.reset.message'),
        acceptLabel: t('settings.reset.accept'),
        rejectLabel: t('common.cancel'),
        rejectProps: { severity: 'secondary', text: true },
        accept: () => void editor.reset(),
      })
    }

    return () => {
      const currentDraft = editor.draft.value
      const currentErrors = editor.errors.value
      return (
        <div class="h-full min-h-0">
          {settings.loading || !currentDraft ? (
            <SettingsPageSkeleton />
          ) : (
            <div class="h-full min-h-0 overflow-auto">
              <div class="settings-sections">
                <SettingsGeneral draft={currentDraft} errors={currentErrors} />
                <SettingsCover draft={currentDraft} errors={currentErrors} />
                <SettingsLyrics draft={currentDraft} errors={currentErrors} />
              </div>
            </div>
          )}

          <PageActionBar
            v-slots={{
              leftAction: () => (
                <Button
                  label={t('settings.reset.trigger')}
                  type="button"
                  severity="secondary"
                  outlined
                  disabled={settings.loading || !currentDraft || editor.saving.value}
                  onClick={confirmReset}
                >
                  {{ icon: () => <RotateCcw /> }}
                </Button>
              ),
            }}
          />

          <ConfirmDialog group="settings-leave" />
          <ConfirmDialog group="settings-reset" />
        </div>
      )
    }
  },
})
